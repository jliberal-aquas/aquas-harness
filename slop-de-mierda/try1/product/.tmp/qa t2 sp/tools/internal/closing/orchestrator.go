package closing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"aquas-tools/tools/internal/docs"
)

// orchestratorWritable son las carpetas donde el orchestrator puede escribir.
var orchestratorWritable = []string{"product/work/", "product/.tmp/"}

// planFile y workerResult son lo que D2 a D5 leen del plan y de los result de los trabajadores.
type planFile struct {
	Tasks []struct {
		ID       string   `json:"id"`
		Role     string   `json:"role"`
		Criteria []string `json:"acceptance_criteria"`
	} `json:"tasks"`
}

type workerResult struct {
	Status    string     `json:"status"`
	Evidence  []evidence `json:"evidence"`
	Artifacts []string   `json:"artifacts"`
}

// evidence es la parte de una evidence que D2 necesita: el criterio que dice probar.
type evidence struct {
	CriterionID string `json:"criterion_id"`
}

// orchestratorChecks corre D1 a D7 del orchestrator: contratos del turno, evidencia,
// auditor, reviewer, últimos result, transcript y documentación.
func orchestratorChecks(ctx context.Context, t *turn) []Problem {
	var out []Problem
	if t.dir != "" {
		out = append(out, t.turnContracts()...)
		out = append(out, t.turnVerdicts()...)
		out = append(out, t.docsProblems(ctx)...)
	}
	return append(out, transcriptProblems(t, orchestratorWritable)...)
}

// turnContracts es D1: cada contrato de la carpeta del turno valida con su schema y
// el result.json es del orchestrator.
func (t *turn) turnContracts() []Problem {
	var out []Problem
	add := func(p *Problem) {
		if p != nil {
			out = append(out, *p)
		}
	}
	data, p := t.validate(t.dir+"/result.json", "result")
	add(p)
	var r struct {
		Role string `json:"role"`
	}
	if p == nil && json.Unmarshal(data, &r) == nil && r.Role != "orchestrator" {
		out = append(out, Problem{Text: fmt.Sprintf("D1 result.json: role es %q y debe ser orchestrator", r.Role), Fixable: true})
	}
	_, p = t.validate(t.dir+"/plan.json", "plan")
	add(p)
	for _, g := range []struct{ pattern, typ string }{{"task-T*.json", "task"}, {"result-T*.json", "result"}} {
		for _, name := range slices.Sorted(maps.Keys(t.files)) {
			if ok, _ := path.Match(t.dir+"/"+g.pattern, name); ok { // un patrón fijo nunca es inválido
				_, p = t.validate(name, g.typ)
				add(p)
			}
		}
	}
	return out
}

// turnVerdicts es D2 a D5: solo con result done, evidencia por criterio en result.json, auditor,
// reviewer si cambió Go y último result de reviewer y auditor en done.
func (t *turn) turnVerdicts() []Problem {
	var res struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(t.read(t.dir+"/result.json"), &res) != nil || res.Status != "done" {
		return nil
	}
	var plan planFile
	if json.Unmarshal(t.read(t.dir+"/plan.json"), &plan) != nil {
		return nil // un plan ilegible lo reporta D1
	}
	results := map[string]*workerResult{}
	for _, task := range plan.Tasks {
		var w workerResult
		if json.Unmarshal(t.read(t.dir+"/result-"+task.ID+".json"), &w) == nil {
			results[task.ID] = &w
		}
	}

	var out []Problem
	fix := func(format string, args ...any) {
		out = append(out, Problem{Text: fmt.Sprintf(format, args...), Fixable: true})
	}
	// D2: los criterios son la unión de los del plan; cada uno necesita una evidence en result.json.
	var final workerResult
	if json.Unmarshal(t.read(t.dir+"/result.json"), &final) == nil {
		seen := map[string]bool{}
		for _, task := range plan.Tasks {
			for _, ac := range task.Criteria {
				if seen[ac] {
					continue
				}
				seen[ac] = true
				if !slices.ContainsFunc(final.Evidence, func(e evidence) bool { return e.CriterionID == ac }) {
					fix("D2 %s: el criterio no tiene ninguna evidence en result.json", ac)
				}
			}
		}
	}
	last := map[string]string{} // rol -> id de su última tarea
	goChange := ""
	for _, task := range plan.Tasks {
		if prev, ok := last[task.Role]; !ok || taskNum(task.ID) > taskNum(prev) {
			last[task.Role] = task.ID
		}
		w := results[task.ID]
		if w == nil {
			continue
		}
		if task.Role == "implementer" {
			for _, a := range w.Artifacts {
				if strings.HasSuffix(a, ".go") || a == "go.mod" || strings.HasSuffix(a, "/go.mod") {
					goChange = a
				}
			}
		}
	}
	if _, ok := last["auditor"]; !ok {
		fix("D3 el plan no trae una tarea auditor")
	}
	if _, ok := last["reviewer"]; !ok && goChange != "" {
		fix("D4 un result de implementer lista %s y el plan no trae una tarea reviewer", goChange)
	}
	for _, role := range []string{"reviewer", "auditor"} {
		id, ok := last[role]
		if !ok {
			continue
		}
		if w := results[id]; w == nil || w.Status != "done" {
			status := "sin result"
			if w != nil {
				status = w.Status
			}
			fix("D5 %s (%s): su último result es %s y debe ser done", id, role, status)
		}
	}
	return out
}

// docsProblems es D7: solo con result done corre aquas docs check sin contar cambios sin commit
// (la revisión humana de las páginas es P9) y devuelve su salida exacta o el error de ejecución.
func (t *turn) docsProblems(ctx context.Context) []Problem {
	var res struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(t.read(t.dir+"/result.json"), &res) != nil || res.Status != "done" {
		return nil
	}
	var buf bytes.Buffer
	n, err := docs.Run(ctx, t.rootDir, false, &buf)
	if err != nil {
		return []Problem{{Text: fmt.Sprintf("D7 aquas docs check no pudo ejecutarse: %v", err), Fixable: true}}
	}
	if n == 0 {
		return nil
	}
	return []Problem{{Text: "D7 aquas docs check: " + strings.TrimSpace(buf.String()), Fixable: true}}
}

// taskNum devuelve el número de un id de tarea («T12» es 12); 0 si no tiene esa forma.
func taskNum(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "T")) // un id inválido cuenta como 0
	return n
}
