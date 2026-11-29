package contract

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// canonSchemas lee los schemas reales del canon de gobierno, para probar
// exactamente lo que usan los agentes.
func canonSchemas(t *testing.T) map[string][]byte {
	t.Helper()
	dir := filepath.Join("..", "..", "..", ".aquas-governance", "config", "contracts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = b
	}
	return out
}

const need = `{"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"Sum","scope_in":["func Sum"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"go test pasa"}]}`

// TestValidate recorre, por tipo, un caso que debe pasar y casos que deben fallar.
func TestValidate(t *testing.T) {
	schemas := canonSchemas(t)
	cases := []struct {
		name, typ, doc string
		wantErr        string // vacío = debe pasar
	}{
		{"need valid", "need", need, ""},
		{"need bad turn path", "need", strings.Replace(need, "product/work/turns", "work/pedidos", 1), "turn_path"},
		{"need extra field", "need", strings.Replace(need, `"goal"`, `"raw":"x","goal"`, 1), "raw"},
		{"turn ready without need", "turn", `{"turn_id":"20261128-153000","status":"ready","classification":[{"kind":"need","summary":"s"}],"refinement":[],"response":"r"}`, "need"},
		{"turn ready with need", "turn", `{"turn_id":"20261128-153000","status":"ready","classification":[{"kind":"need","summary":"s"}],"refinement":[],"response":"r","need":` + need + `}`, ""},
		{"turn error without evidence", "turn", `{"turn_id":"20261128-153000","status":"refining","classification":[{"kind":"error","summary":"s"}],"refinement":[],"response":"r"}`, "error_evidence"},
		{"raw valid", "raw", `{"turn_id":"20261128-153000","messages":[{"at":"2026-11-28T15:30:00Z","text":"hola"}]}`, ""},
		{"task valid", "task", `{"id":"T1","role":"implementer","goal":"g","acceptance_criteria":["AC1"]}`, ""},
		{"task human-gate role", "task", `{"id":"T1","role":"human-gate","goal":"g","acceptance_criteria":["AC1"]}`, "role"},
		{"plan valid", "plan", `{"turn_path":"product/work/turns/20261128-153000/turn.json","tasks":[{"id":"T1","role":"qa","goal":"g","acceptance_criteria":["AC1"]}]}`, ""},
		{"result done without evidence", "result", `{"role":"qa","status":"done"}`, "evidence"},
		{"result done with empty evidence", "result", `{"role":"qa","status":"done","evidence":[]}`, "evidence"},
		{"result done with evidence", "result", `{"role":"qa","status":"done","evidence":[{"criterion_id":"AC1","command":"go test ./...","output":"ok"}]}`, ""},
		{"result blocked without questions", "result", `{"role":"orchestrator","status":"blocked"}`, "questions"},
		{"result blocked with question", "result", `{"role":"orchestrator","status":"blocked","questions":[{"id":"Q1","question":"q","context":"c","why":"w","recommendation":"r"}]}`, ""},
		{"result question without why", "result", `{"role":"orchestrator","status":"blocked","questions":[{"id":"Q1","question":"q","context":"c","recommendation":"r"}]}`, "why"},
		{"task reviewer role", "task", `{"id":"T2","role":"reviewer","goal":"g","acceptance_criteria":["AC1"]}`, ""},
		{"result done with judgement finding", "result", `{"role":"reviewer","status":"done","evidence":[{"criterion_id":"AC1","command":"go vet ./...","output":"(sin salida)"}],"findings":[{"id":"F1","axis":"standards","severity":"judgement","file":"tools/x.go","rule":"posible Feature Envy","observed":"o","fix":"f"}]}`, ""},
		{"result done with hard finding", "result", `{"role":"reviewer","status":"done","evidence":[{"criterion_id":"AC1","command":"go vet ./...","output":"(sin salida)"}],"findings":[{"id":"F1","axis":"standards","severity":"hard","file":"tools/x.go","rule":"go-engineering · Errores","observed":"o","fix":"f"}]}`, "severity"},
		{"result failed with hard finding", "result", `{"role":"reviewer","status":"failed","failure":{"expected":"e","observed":"o"},"findings":[{"id":"F1","axis":"spec","severity":"hard","file":"tools/x.go","line":12,"rule":"AC1","observed":"o","fix":"f"}]}`, ""},
		{"result finding without rule", "result", `{"role":"reviewer","status":"failed","failure":{"expected":"e","observed":"o"},"findings":[{"id":"F1","axis":"standards","severity":"hard","file":"tools/x.go","observed":"o","fix":"f"}]}`, "rule"},
		{"answer valid", "answer", `{"turn_path":"product/work/turns/20261128-153000/turn.json","answers":[{"question_id":"Q1","decision":"sí"}]}`, ""},
		{"not json", "answer", `{`, "JSON"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Validate(schemas, c.typ, []byte(c.doc))
			switch {
			case c.wantErr == "" && err != nil:
				t.Errorf("got %v, want nil", err)
			case c.wantErr != "" && err == nil:
				t.Errorf("got nil, want error containing %q", c.wantErr)
			case c.wantErr != "" && !strings.Contains(err.Error(), c.wantErr):
				t.Errorf("got %v, want error containing %q", err, c.wantErr)
			}
		})
	}
}

// TestUnknownTypeFails comprueba que un tipo sin schema se rechaza con su centinela.
func TestUnknownTypeFails(t *testing.T) {
	err := Validate(canonSchemas(t), "slice", []byte(`{}`))
	if !errors.Is(err, ErrUnknownType) {
		t.Errorf("got %v, want ErrUnknownType", err)
	}
}

// TestTypes comprueba que se listan los siete tipos del canon.
func TestTypes(t *testing.T) {
	got := strings.Join(Types(canonSchemas(t)), ",")
	want := "answer,need,plan,raw,result,task,turn"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
