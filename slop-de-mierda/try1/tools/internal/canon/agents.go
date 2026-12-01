package canon

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

// atlasKey es el atlas ya unido: la única fuente de modelo, esfuerzo y
// alcance de cada rol. Los <rol>.md solo traen las directrices.
const atlasKey = string(kindAgents) + "/atlas.json"

// contractsDir es la carpeta, dentro de config, de los JSON Schema de contrato.
const contractsDir = string(kindConfig) + "/contracts/"

// atlas es la configuración del roster de agentes.
type atlas struct {
	DefaultAgent string `json:"default_agent"`
	// OutsideRootEvents asocia un evento neutral (prompt) con el chequeo que corre en una sesión
	// abierta en la carpeta de una capa.
	OutsideRootEvents map[string]string `json:"outside_root_events"`
	Roles             map[string]role   `json:"roles"`
	// SessionEvents asocia un evento neutral (tool) con el chequeo central que corre en toda la sesión y sus subagentes.
	SessionEvents map[string]string `json:"session_events"`
	// AquasOnly son los globs que ningún agente escribe: solo los escribe aquas.
	AquasOnly []string `json:"aquas_only"`
	// Secrets son los globs de rutas que ningún agente lee con Read ni Grep; aceptan archivos y carpetas.
	Secrets []string `json:"secrets"`
}

// role es un agente del roster tal como lo declara el atlas.
type role struct {
	Description string   `json:"description"`
	Model       string   `json:"model"`
	Effort      string   `json:"effort"`
	Harness     []string `json:"harness"`
	Skills      []string `json:"skills"`
	Tools       []string `json:"tools"`
	Contracts   []string `json:"contracts"`
	// Bash y Write son las listas de comandos y de rutas que el guardián revisa; Agents, los subagentes que puede lanzar.
	Bash   []string `json:"bash"`
	Write  []string `json:"write"`
	Agents []string `json:"agents"`
	// Events asocia un evento neutral (finish) con el chequeo central que corre.
	Events map[string]string `json:"events"`
}

// sessionRootCheck es el único chequeo que el atlas puede declarar para una sesión abierta
// en la carpeta de una capa.
const sessionRootCheck = "session-root"

// guardCheck es el único chequeo que el atlas puede declarar en session_events.
const guardCheck = "guard"

// closingCheck es el único chequeo central que el atlas puede declarar.
const closingCheck = "closing-check"

// checklistKey es la configuración, ya unida, con las preguntas de cierre por rol.
const checklistKey = string(kindConfig) + "/closing-check.json"

// checklistID es el formato del id de una pregunta del checklist.
var checklistID = regexp.MustCompile(`^P[0-9]+$`)

// question es una pregunta del checklist de cierre de un rol.
type question struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}

// parseChecklists lee el checklist por rol de la config unida; sin archivo no hay checklists.
func parseChecklists(built map[string][]byte) (map[string][]question, error) {
	data, ok := built[checklistKey]
	if !ok {
		return nil, nil
	}
	var lists map[string][]question
	if err := json.Unmarshal(data, &lists, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", checklistKey, err)
	}
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(lists)) {
		for _, q := range lists[id] {
			if !checklistID.MatchString(q.ID) || strings.TrimSpace(q.Question) == "" {
				errs = append(errs, fmt.Errorf("%s: rol %q: pregunta %q inválida (id P<n> y texto no vacío)", checklistKey, id, q.ID))
			}
		}
	}
	return lists, errors.Join(errs...)
}

// modelID exige el ID exacto del modelo («claude-opus-5-5»). Un alias como
// «opus» se rechaza para que el modelo quede fijo y nadie tenga que adivinarlo.
var modelID = regexp.MustCompile(`^claude-[a-z]+-[0-9]+(-[0-9]+)*$`)

// roleID es el formato de un nombre de rol: inglés en minúsculas con guiones.
var roleID = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// efforts son los niveles de esfuerzo que acepta un agente.
var efforts = []string{"low", "medium", "high", "xhigh", "max"}

// agentTargets arma, para un arnés, un archivo por rol que aplica a ese arnés
// y su archivo de configuración con el agente por defecto. Sin atlas no hay roster.
func agentTargets(name string, h harness, outs map[string]*output, built map[string][]byte) (map[string]file, error) {
	data, ok := built[atlasKey]
	if !ok {
		if stray := agentSources(outs); len(stray) > 0 {
			return nil, fmt.Errorf("hay archivos en agents/ sin %s: %s", atlasKey, strings.Join(stray, ", "))
		}
		return nil, nil
	}
	var a atlas
	if err := json.Unmarshal(data, &a, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", atlasKey, err)
	}
	if err := checkAtlas(a, outs, built); err != nil {
		return nil, fmt.Errorf("%s: %w", atlasKey, err)
	}

	hookRoot, err := settingsRoot(a, name, built)
	if err != nil {
		return nil, err
	}
	atlasFrom := "atlas: " + outs[atlasKey].layerNames()
	files := map[string]file{}
	for _, id := range slices.Sorted(maps.Keys(a.Roles)) {
		r := a.Roles[id]
		if !slices.Contains(r.Harness, name) {
			continue
		}
		body := outs[mdKey(id)]
		files[path.Join(h.agents, id+".md")] = file{
			data: renderAgent(id, name, hookRoot, h, r, built[mdKey(id)], built),
			from: atlasFrom + " · directrices: " + body.layerNames(),
		}
	}
	if !slices.Contains(a.Roles[a.DefaultAgent].Harness, name) {
		return nil, fmt.Errorf("%s: el agente por defecto %q no declara el arnés %q", atlasKey, a.DefaultAgent, name)
	}
	cfg := map[string]any{"agent": a.DefaultAgent}
	if hooks := sessionHooks(name, h, a, hookRoot); len(hooks) > 0 {
		cfg["hooks"] = hooks
	}
	style, err := outputStyleTarget(h, outs, built)
	if err != nil {
		return nil, err
	}
	if style != nil {
		files[path.Join(h.outputStyles, outputStyleName+".md")] = *style
		cfg["outputStyle"] = outputStyleName
	}
	settings, err := encodeObject(cfg)
	if err != nil {
		return nil, err
	}
	files[h.settings] = file{data: settings, from: atlasFrom}
	layerFiles, err := layerSettingsTargets(name, h, a, hookRoot, outs)
	if err != nil {
		return nil, err
	}
	maps.Copy(files, layerFiles)
	return files, nil
}

// settingsRoot devuelve el campo root de la configuración unida, que usan los comandos de
// hook; solo es obligatorio si algún rol del arnés declara eventos.
func settingsRoot(a atlas, harnessName string, built map[string][]byte) (string, error) {
	root, err := decodeRoot(built[settingsKey])
	if err != nil {
		return "", fmt.Errorf("%s: %w", settingsKey, err)
	}
	if root != "" {
		return root, nil
	}
	if len(a.OutsideRootEvents) > 0 {
		return "", fmt.Errorf("falta «root» en %s: la guarda de la carpeta de arranque lo necesita para fijar la raíz", settingsKey)
	}
	if len(a.SessionEvents) > 0 {
		return "", fmt.Errorf("falta «root» en %s: session_events lo necesita para ubicar el binario", settingsKey)
	}
	for _, id := range slices.Sorted(maps.Keys(a.Roles)) {
		if r := a.Roles[id]; slices.Contains(r.Harness, harnessName) && len(r.Events) > 0 {
			return "", fmt.Errorf("falta «root» en %s: el hook del rol %q lo necesita para ubicar el repositorio", settingsKey, id)
		}
	}
	return "", nil
}

// mdKey es la clave de las directrices de un rol: «agents/<rol>.md».
func mdKey(id string) string { return path.Join(string(kindAgents), id+".md") }

// agentSources lista los archivos de la sección agents, sin el atlas.
func agentSources(outs map[string]*output) []string {
	var keys []string
	for k, o := range outs {
		if o.kind == kindAgents && k != atlasKey {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

// checkAtlas rechaza un atlas incompleto o que nombra cosas que no existen.
// Reúne todos los problemas para mostrarlos juntos.
func checkAtlas(a atlas, outs map[string]*output, built map[string][]byte) error {
	var errs []error
	lists, err := parseChecklists(built)
	if err != nil {
		errs = append(errs, err)
	}
	if len(a.Roles) == 0 {
		errs = append(errs, errors.New("no declara ningún rol en «roles»"))
	}
	if _, ok := a.Roles[a.DefaultAgent]; !ok {
		errs = append(errs, fmt.Errorf("default_agent %q no es un rol del atlas", a.DefaultAgent))
	}
	errs = append(errs, checkOutsideRoot(a)...)
	errs = append(errs, checkSessionEvents(a)...)
	for _, id := range slices.Sorted(maps.Keys(a.Roles)) {
		r := a.Roles[id]
		bad := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("rol %q: "+format, append([]any{id}, args...)...))
		}
		if !roleID.MatchString(id) {
			bad("el nombre debe ir en inglés, en minúsculas y con guiones")
		}
		if strings.TrimSpace(r.Description) == "" {
			bad("falta description")
		}
		if !modelID.MatchString(r.Model) {
			bad("model %q no es un ID exacto de modelo (ej.: claude-opus-5-5)", r.Model)
		}
		if !slices.Contains(efforts, r.Effort) {
			bad("effort %q no es válido (válidos: %s)", r.Effort, strings.Join(efforts, ", "))
		}
		if len(r.Harness) == 0 {
			bad("falta harness")
		}
		for _, h := range r.Harness {
			if _, ok := harnesses[h]; !ok {
				bad("el arnés %q no está soportado", h)
			}
		}
		for _, ev := range slices.Sorted(maps.Keys(r.Events)) {
			for _, h := range r.Harness {
				if hr, known := harnesses[h]; known && len(hr.events[ev]) == 0 {
					bad("el arnés %q no traduce el evento %q", h, ev)
				}
			}
			switch check := r.Events[ev]; {
			case check != closingCheck:
				bad("el chequeo %q no existe (único: %s)", check, closingCheck)
			case len(lists[id]) == 0:
				bad("%s sin checklist en %s", closingCheck, checklistKey)
			}
		}
		if id != a.DefaultAgent {
			// SendMessage y Monitor reanudan o esperan en segundo plano: un trabajador que los tenga puede dejar al orquestador esperando.
			if len(r.Tools) == 0 {
				bad("falta tools: un rol que no es default_agent debe declararlas")
			}
			for _, t := range []string{"SendMessage", "Monitor"} {
				if slices.Contains(r.Tools, t) {
					bad("tools no puede traer %s: reanuda o espera en segundo plano", t)
				}
			}
		}
		for _, entry := range r.Bash {
			if first := strings.ToLower(firstWord(entry)); slices.Contains(pythonCommands, first) {
				bad("bash %q empieza con %s: Python está prohibido para todos los agentes", entry, first)
			}
		}
		if _, ok := outs[mdKey(id)]; !ok {
			bad("falta %s con sus directrices", mdKey(id))
		}
		for _, s := range r.Skills {
			if _, ok := outs[path.Join(string(kindSkills), s, "SKILL.md")]; !ok {
				bad("la skill %q no existe en ninguna capa", s)
			}
		}
		for _, c := range r.Contracts {
			if _, ok := built[contractsDir+c+".schema.json"]; !ok {
				bad("el contrato %q no tiene schema en %s", c, contractsDir)
			}
		}
	}
	for _, k := range agentSources(outs) {
		id, ok := strings.CutSuffix(strings.TrimPrefix(k, string(kindAgents)+"/"), ".md")
		if _, known := a.Roles[id]; !ok || !known {
			errs = append(errs, fmt.Errorf("%s no corresponde a ningún rol del atlas", k))
		}
	}
	return errors.Join(errs...)
}

// renderAgent escribe el agente en el formato de Claude Code: cabecera YAML
// desde el atlas, las directrices del rol y el schema de cada contrato que
// produce, para que el agente siempre vea la forma exacta que debe entregar.
func renderAgent(id, harnessName, hookRoot string, h harness, r role, body []byte, built map[string][]byte) []byte {
	var b bytes.Buffer
	b.WriteString("---\n")
	fmt.Fprintf(&b, "name: %s\n", id)
	fmt.Fprintf(&b, "description: %s\n", yamlString(r.Description))
	fmt.Fprintf(&b, "model: %s\n", r.Model)
	fmt.Fprintf(&b, "effort: %s\n", r.Effort)
	if len(r.Tools) > 0 {
		fmt.Fprintf(&b, "tools: %s\n", strings.Join(r.Tools, ", "))
	}
	if len(r.Skills) > 0 {
		b.WriteString("skills:\n")
		for _, s := range r.Skills {
			fmt.Fprintf(&b, "  - %s\n", s)
		}
	}
	if len(r.Events) > 0 {
		b.WriteString("hooks:\n")
	}
	for _, ev := range slices.Sorted(maps.Keys(r.Events)) {
		cmd := strings.NewReplacer("{root}", hookRoot, "{harness}", harnessName, "{args}", "-role "+id+" "+r.Events[ev]).Replace(h.hookCommand)
		for _, he := range h.events[ev] {
			fmt.Fprintf(&b, "  %s:\n", he.name)
			lead := "    - "
			if he.matcher != "" {
				fmt.Fprintf(&b, "    - matcher: %s\n", he.matcher)
				lead = "      "
			}
			fmt.Fprintf(&b, "%shooks:\n        - type: command\n          command: %s\n", lead, yamlString(cmd))
		}
	}
	b.WriteString("---\n\n")
	b.Write(body)
	b.WriteString(renderChecklist(id, r, built))

	if len(r.Contracts) > 0 {
		b.WriteString("\n## Contratos que produces\n\n")
		b.WriteString("Cada uno se valida con `go run ./tools/cmd/aquas validate <tipo> <archivo>` antes de entregarlo. Si falla, corrígelo con el error exacto.\n")
		for _, c := range r.Contracts {
			fmt.Fprintf(&b, "\n### `%s`\n\n```json\n", c)
			b.Write(bytes.TrimRight(built[contractsDir+c+".schema.json"], "\n"))
			b.WriteString("\n```\n")
		}
	}
	return b.Bytes()
}

// renderChecklist escribe la sección con las preguntas de cierre del rol, para
// que el agente las vea antes de terminar; sin chequeo de cierre no escribe nada.
func renderChecklist(id string, r role, built map[string][]byte) string {
	if !slices.Contains(slices.Collect(maps.Values(r.Events)), closingCheck) {
		return ""
	}
	lists, err := parseChecklists(built)
	if err != nil || len(lists[id]) == 0 { // checkAtlas ya rechazó estos casos
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## Checklist de cierre\n\n")
	b.WriteString("Al terminar, el chequeo de cierre exige `self_check` en tu result: una entrada por pregunta, con `id`, `holds` (true si lo cumpliste) y `answer` (cómo lo sabes). Preguntas:\n\n")
	for _, q := range lists[id] {
		fmt.Fprintf(&b, "- **%s** %s\n", q.ID, q.Question)
	}
	return b.String()
}

// yamlString cita un texto como cadena YAML de comillas dobles; el escape de
// JSON es válido en YAML, así que dos puntos o comillas no rompen la cabecera.
func yamlString(s string) string {
	out, err := json.Marshal(s)
	if err != nil { // un string siempre se puede codificar
		panic(err)
	}
	return string(out)
}

// outputStyleName es la skill cuyo contenido se carga como estilo de salida de la sesión
// principal, y el nombre de ese estilo. Los agentes trabajadores no lo heredan.
const outputStyleName = "human-communication"

// outputStyleTarget arma el estilo de salida desde la skill outputStyleName: cabecera con
// name, description (del atlas de skills) y keep-coding-instructions, y el mismo cuerpo
// que la skill. Sin skill o sin soporte del arnés devuelve nil.
func outputStyleTarget(h harness, outs map[string]*output, built map[string][]byte) (*file, error) {
	o, ok := outs[path.Join(string(kindSkills), outputStyleName, skillFile)]
	if !ok || h.outputStyles == "" {
		return nil, nil
	}
	body, err := o.build()
	if err != nil {
		return nil, err
	}
	var sa skillsAtlas
	if err := json.Unmarshal(built[skillsAtlasKey], &sa, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", skillsAtlasKey, err)
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "---\nname: %s\ndescription: %s\nkeep-coding-instructions: true\n---\n\n", outputStyleName, yamlString(sa.Skills[outputStyleName].Description))
	b.Write(body)
	return &file{data: b.Bytes(), from: "skill: " + o.layerNames()}, nil
}

// checkOutsideRoot rechaza un outside_root_events con un evento que un arnés declarado en el
// atlas no traduce o con un chequeo distinto de session-root.
func checkOutsideRoot(a atlas) []error {
	var errs []error
	declared := map[string]bool{}
	for _, r := range a.Roles {
		for _, h := range r.Harness {
			declared[h] = true
		}
	}
	for _, ev := range slices.Sorted(maps.Keys(a.OutsideRootEvents)) {
		for _, h := range slices.Sorted(maps.Keys(declared)) {
			if hr, known := harnesses[h]; known && len(hr.events[ev]) == 0 {
				errs = append(errs, fmt.Errorf("outside_root_events: el arnés %q no traduce el evento %q", h, ev))
			}
		}
		if check := a.OutsideRootEvents[ev]; check != sessionRootCheck {
			errs = append(errs, fmt.Errorf("outside_root_events: el chequeo %q no existe (único: %s)", check, sessionRootCheck))
		}
	}
	return errs
}

// declaredHarnesses devuelve los arneses que declara algún rol del atlas.
func declaredHarnesses(a atlas) map[string]bool {
	declared := map[string]bool{}
	for _, r := range a.Roles {
		for _, h := range r.Harness {
			declared[h] = true
		}
	}
	return declared
}

// checkSessionEvents rechaza un session_events con un evento que un arnés declarado no traduce
// o con un chequeo distinto de guard.
func checkSessionEvents(a atlas) []error {
	var errs []error
	declared := declaredHarnesses(a)
	for _, ev := range slices.Sorted(maps.Keys(a.SessionEvents)) {
		for _, h := range slices.Sorted(maps.Keys(declared)) {
			if hr, known := harnesses[h]; known && len(hr.events[ev]) == 0 {
				errs = append(errs, fmt.Errorf("session_events: el arnés %q no traduce el evento %q", h, ev))
			}
		}
		if check := a.SessionEvents[ev]; check != guardCheck {
			errs = append(errs, fmt.Errorf("session_events: el chequeo %q no existe (único: %s)", check, guardCheck))
		}
	}
	return errs
}

// sessionHooks arma el campo hooks del settings.json raíz: un hook por evento de session_events, que corre
// el binario construido por compile. Claude Code aplica ese archivo al hilo principal y a cada subagente.
func sessionHooks(name string, h harness, a atlas, hookRoot string) map[string]any {
	hooks := map[string]any{}
	for _, ev := range slices.Sorted(maps.Keys(a.SessionEvents)) {
		cmd := strings.NewReplacer("{root}", hookRoot, "{harness}", name, "{args}", a.SessionEvents[ev]).Replace(h.binaryCommand)
		for _, he := range h.events[ev] {
			handler := map[string]any{"type": "command", "command": cmd}
			if he.onFailure != "" {
				handler["onFailure"] = he.onFailure
			}
			entry := map[string]any{"hooks": []any{handler}}
			if he.matcher != "" {
				entry["matcher"] = he.matcher
			}
			hooks[he.name] = append(hooksOf(hooks, he.name), entry)
		}
	}
	return hooks
}

// hooksOf devuelve las entradas ya armadas para un evento del arnés, para sumar sin pisar otro evento neutral que traduzca igual.
func hooksOf(hooks map[string]any, name string) []any {
	cur, _ := hooks[name].([]any)
	return cur
}

// needsBinary dice si el atlas declara session_events: entonces compile construye el binario del hook.
func needsBinary(atlasData []byte) bool {
	var a atlas
	return json.Unmarshal(atlasData, &a) == nil && len(a.SessionEvents) > 0
}

// layerSettingsTargets arma, por cada capa que aporta archivos, el settings.json de la guarda
// de la carpeta de arranque: un hook por evento de outside_root_events. Claude Code solo lee
// ese archivo desde la carpeta donde se abre la sesión, así que vive en la carpeta de la capa.
func layerSettingsTargets(name string, h harness, a atlas, hookRoot string, outs map[string]*output) (map[string]file, error) {
	files := map[string]file{}
	if len(a.OutsideRootEvents) == 0 {
		return files, nil
	}
	hooks := map[string]any{}
	for ev, check := range a.OutsideRootEvents {
		cmd := strings.NewReplacer("{root}", hookRoot, "{harness}", name, "{args}", check).Replace(h.hookCommand)
		for _, he := range h.events[ev] {
			entry := map[string]any{"hooks": []any{map[string]any{"type": "command", "command": cmd}}}
			if he.matcher != "" {
				entry["matcher"] = he.matcher
			}
			hooks[he.name] = []any{entry}
		}
	}
	data, err := encodeObject(map[string]any{"hooks": hooks})
	if err != nil {
		return nil, err
	}
	for _, l := range layers {
		if slices.ContainsFunc(slices.Collect(maps.Values(outs)), func(o *output) bool {
			return slices.ContainsFunc(o.parts, func(p part) bool { return p.layer == l.name })
		}) {
			files[path.Join(l.dir, h.settings)] = file{data: data, from: "atlas: " + outs[atlasKey].layerNames()}
		}
	}
	return files, nil
}

// pythonCommands son los programas de Python que ningún rol puede tener en su lista bash.
var pythonCommands = []string{"python", "python3", "py", "pythonw"}

// firstWord devuelve la primera palabra de un comando, o vacío si no tiene.
func firstWord(command string) string {
	if f := strings.Fields(command); len(f) > 0 {
		return f[0]
	}
	return ""
}
