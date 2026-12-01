// Package closing decide si un agente puede terminar: corre los chequeos por
// código de su rol y compara su self_check con el checklist del rol.
package closing

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"aquas-tools/tools/internal/contract"
)

// Call es una llamada a herramienta que el agente hizo en su transcript.
type Call struct {
	Tool    string
	Path    string
	Command string
}

// Input es lo que el adaptador de un arnés entrega, ya en formato neutral.
type Input struct {
	Role string
	// Agent es el agente que disparó el hook; vacío si el arnés no lo informa.
	Agent   string
	Message string
	Calls   []Call
	Retry   bool
}

// Problem es un motivo para no dejar terminar; Fixable dice si el agente aún puede corregirlo.
type Problem struct {
	Text    string
	Fixable bool
}

// Verdict es el resultado del chequeo; sin problemas el agente puede terminar.
type Verdict struct {
	Problems []Problem
	// Dir es la carpeta del need revisado, solo si no hubo ningún problema, ni siquiera de
	// los que Retry deja pasar; con ella aquas hook sella el chequeo. Vacío en cualquier otro caso.
	Dir string
}

// Question es una pregunta del checklist de un rol.
type Question struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}

// Config reúne lo que el chequeo necesita de las capas: los schemas y los checklists por rol.
type Config struct {
	Schemas   map[string][]byte
	Checklist map[string][]Question
}

// checklistKey y contractsPrefix ubican la config en el canon ya unido (canon.Merged).
const (
	checklistKey    = "config/closing-check.json"
	contractsPrefix = "config/contracts/"
)

// NewConfig arma la Config desde el canon ya unido (canon.Merged).
func NewConfig(merged map[string][]byte) (Config, error) {
	cfg := Config{Schemas: map[string][]byte{}, Checklist: map[string][]Question{}}
	for k, v := range merged {
		if name, ok := strings.CutPrefix(k, contractsPrefix); ok {
			cfg.Schemas[name] = v
		}
	}
	if data, ok := merged[checklistKey]; ok {
		if err := json.Unmarshal(data, &cfg.Checklist); err != nil {
			return Config{}, fmt.Errorf("%s: %w", checklistKey, err)
		}
	}
	return cfg, nil
}

// turn es lo que un chequeo de rol sabe del turno que revisa.
type turn struct {
	files   map[string][]byte // contratos del turno ya leídos, por ruta relativa a la raíz
	cfg     Config
	in      Input
	dir     string // carpeta del need, relativa a la raíz; vacía si el mensaje no nombra el result
	rootDir string // raíz tal como llegó, para resolver rutas absolutas del transcript
}

// roleChecks es la capa de código de cada rol; un rol sin entrada no tiene chequeo de cierre.
var roleChecks = map[string]func(ctx context.Context, t *turn) []Problem{
	"orchestrator": orchestratorChecks,
}

// resultRef encuentra las rutas del result del orchestrator que puede nombrar el mensaje final:
// cada need tiene su carpeta dentro del turno, así un turno con varios needs no mezcla results.
var resultRef = regexp.MustCompile(`product/work/turns/[0-9]{8}-[0-9]{6}/need[0-9]+/result\.json`)

// Check corre el chequeo de cierre del rol de in; root es la raíz del repositorio.
// Devuelve error solo si no puede ejecutarse: rol sin chequeo, sin checklist o raíz ilegible.
func Check(ctx context.Context, root string, in Input, cfg Config) (Verdict, error) {
	if in.Agent != "" && in.Agent != in.Role {
		// El hook de un rol también se dispara con las llamadas de otros agentes: no son suyas.
		return Verdict{}, nil
	}
	layer, ok := roleChecks[in.Role]
	if !ok {
		return Verdict{}, fmt.Errorf("el rol %q no tiene chequeo de cierre", in.Role)
	}
	questions := cfg.Checklist[in.Role]
	if len(questions) == 0 {
		return Verdict{}, fmt.Errorf("el rol %q no tiene checklist en %s", in.Role, checklistKey)
	}
	t := &turn{cfg: cfg, in: in, rootDir: root}
	var problems []Problem
	if refs := resultRef.FindAllString(strings.ReplaceAll(in.Message, `\`, "/"), -1); len(refs) > 0 {
		last := refs[len(refs)-1]
		t.dir = last[:strings.LastIndex(last, "/")]
		files, err := readTurn(ctx, root, t.dir)
		if err != nil {
			return Verdict{}, err
		}
		t.files = files
	} else {
		problems = append(problems, Problem{Text: "nombra la ruta de tu result en el mensaje final", Fixable: true})
	}
	problems = append(problems, layer(ctx, t)...)
	if t.dir != "" {
		problems = append(problems, selfCheckProblems(t.read(t.dir+"/result.json"), questions)...)
	}

	var v Verdict
	if len(problems) == 0 {
		v.Dir = t.dir
	}
	failed := t.dir != "" && resultFailed(t.read(t.dir+"/result.json"))
	for _, p := range problems {
		// Con stop_hook_active el agente ya fue bloqueado: lo no corregible (D6) solo se
		// deja pasar si ya devolvió status failed; lo corregible siempre se insiste.
		if p.Fixable || !in.Retry || !failed {
			v.Problems = append(v.Problems, p)
		}
	}
	return v, nil
}

// resultFailed dice si el result.json dado está en status failed; ilegible o ausente da false.
func resultFailed(result []byte) bool {
	var r struct {
		Status string `json:"status"`
	}
	return json.Unmarshal(result, &r) == nil && r.Status == "failed"
}

// read devuelve un archivo del turno ya leído; nil si no existe o no se pudo leer.
func (t *turn) read(name string) []byte {
	return t.files[name]
}

// validate valida un archivo del turno contra el schema typ y devuelve el problema, si lo hay.
func (t *turn) validate(name, typ string) ([]byte, *Problem) {
	data := t.read(name)
	label := strings.TrimPrefix(name, t.dir+"/")
	if data == nil {
		return nil, &Problem{Text: fmt.Sprintf("D1 %s: no existe o no se puede leer", label), Fixable: true}
	}
	if err := contract.Validate(t.cfg.Schemas, typ, data); err != nil {
		return data, &Problem{Text: fmt.Sprintf("D1 %s: %v", label, err), Fixable: true}
	}
	return data, nil
}

// selfCheckEntry es una respuesta del self_check de un result.
type selfCheckEntry struct {
	ID     string `json:"id"`
	Holds  bool   `json:"holds"`
	Answer string `json:"answer"`
}

// selfCheckProblems compara el self_check del result con el checklist del rol:
// una entrada por id, ninguna de más, answer no vacío y, con done, holds true.
func selfCheckProblems(result []byte, questions []Question) []Problem {
	var r struct {
		Status    string           `json:"status"`
		SelfCheck []selfCheckEntry `json:"self_check"`
	}
	if result == nil || json.Unmarshal(result, &r) != nil || r.Status == "blocked" {
		return nil // un result ilegible lo reporta D1; blocked no lleva self_check
	}
	known := map[string]bool{}
	for _, q := range questions {
		known[q.ID] = true
	}
	seen := map[string]bool{}
	var dup, extra, empty, notHeld []string
	for _, e := range r.SelfCheck {
		if seen[e.ID] {
			dup = append(dup, e.ID)
		}
		seen[e.ID] = true
		switch {
		case !known[e.ID]:
			extra = append(extra, e.ID)
		case strings.TrimSpace(e.Answer) == "":
			empty = append(empty, e.ID)
		case r.Status == "done" && !e.Holds:
			notHeld = append(notHeld, e.ID)
		}
	}
	var missing []string
	for _, q := range questions {
		if !seen[q.ID] {
			missing = append(missing, fmt.Sprintf("%s «%s»", q.ID, q.Question))
		}
	}
	var out []Problem
	add := func(format string, list []string) {
		if len(list) > 0 {
			out = append(out, Problem{Text: fmt.Sprintf(format, strings.Join(list, "; ")), Fixable: true})
		}
	}
	add("self_check: faltan estas preguntas del checklist: %s", missing)
	add("self_check: ids que no están en el checklist: %s", extra)
	add("self_check: ids repetidos: %s", dup)
	add("self_check: answer vacío en: %s", empty)
	add("self_check: holds es false en: %s; con status done cada pregunta debe cumplirse (si no, devuelve failed)", notHeld)
	return out
}
