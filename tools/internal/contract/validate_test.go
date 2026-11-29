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

const (
	initiativeDoc = `{"goal":"g","capability":"docs/users/README.md"}`
	featureDoc    = `{"goal":"g","design":"d","depends_on":[],"integration_tests":["go test ./..."],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}`
	rowSlice      = `{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","created_at":"2026-11-29T03:10:00Z","priority":1,"status":"pending","paths":["p.json"]}`
	rowInbox      = `{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","created_at":"2026-11-29T03:20:00Z","priority":2,"status":"pending","paths":["t.json"]}`
)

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
		{"result architect with proposal", "result", `{"role":"architect","status":"done","evidence":[{"criterion_id":"AC1","command":"git log","output":"o"}],"proposal":{"goal":"g","design":"d","depends_on":[],"integration_tests":["go test ./..."],"slices":[{"id":"S1","turn_path":"product/work/turns/20261129-120000/turn.json","goal":"g","scope_in":["x"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}}`, ""},
		{"result proposal without integration test", "result", `{"role":"architect","status":"done","evidence":[{"criterion_id":"AC1","command":"git log","output":"o"}],"proposal":{"goal":"g","design":"d","depends_on":[],"integration_tests":[],"slices":[{"id":"S1","turn_path":"product/work/turns/20261129-120000/turn.json","goal":"g","scope_in":["x"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}}`, "integration_tests"},
		{"answer valid", "answer", `{"turn_path":"product/work/turns/20261128-153000/turn.json","answers":[{"question_id":"Q1","decision":"sí"}]}`, ""},
		{"initiative valid", "initiative", initiativeDoc, ""},
		{"initiative bad capability", "initiative", `{"goal":"g","capability":"docs/x.md"}`, "capability"},
		{"feature valid", "feature", featureDoc, ""},
		{"feature empty integration tests", "feature", strings.Replace(featureDoc, `"integration_tests":["go test ./..."]`, `"integration_tests":[]`, 1), "integration_tests"},
		{"feature slice without criteria", "feature", strings.Replace(featureDoc, `"acceptance_criteria":[{"id":"AC1","criterion":"c"}],`, ``, 1), "acceptance_criteria"},
		{"feature slice empty tests", "feature", strings.Replace(featureDoc, `"tests":["TestX"]`, `"tests":[]`, 1), "tests"},
		{"backlog valid", "backlog", `[` + rowSlice + `,` + rowInbox + `]`, ""},
		{"backlog empty", "backlog", `[]`, ""},
		{"backlog inbox with initiative", "backlog", `[` + strings.Replace(rowInbox, `"initiative":""`, `"initiative":"x"`, 1) + `]`, "initiative"},
		{"backlog paused without reason", "backlog", `[` + strings.Replace(rowSlice, `"pending"`, `"paused"`, 1) + `]`, "pause_reason"},
		{"backlog paused with reason", "backlog", `[` + strings.Replace(strings.Replace(rowSlice, `"pending"`, `"paused"`, 1), `"paths":["p.json"]`, `"paths":["p.json"],"pause_reason":"bug 5"`, 1) + `]`, ""},
		{"backlog bug without slice", "backlog", `[` + strings.Replace(strings.Replace(rowSlice, `"type":"slice"`, `"type":"bug"`, 1), `"slice":"S1"`, `"slice":""`, 1) + `]`, "slice"},
		{"backlog two in progress", "backlog", `[` + strings.Replace(rowSlice, `"pending"`, `"in_progress"`, 1) + `,` + strings.Replace(strings.Replace(rowSlice, `"pending"`, `"in_progress"`, 1), `"id":1`, `"id":2`, 1) + `]`, "contains"},
		{"backlog one in progress", "backlog", `[` + strings.Replace(rowSlice, `"pending"`, `"in_progress"`, 1) + `]`, ""},
		{"turn on_hold", "turn", `{"turn_id":"20261128-153000","status":"on_hold","classification":[{"kind":"need","summary":"s"}],"refinement":[],"response":"r"}`, "status"},
		{"turn ready with outputs", "turn", `{"turn_id":"20261128-153000","status":"ready","classification":[{"kind":"need","summary":"s"}],"refinement":[],"response":"r","outputs":["product/work/initiatives/users/initiative.json","product/work/initiatives/users/features/users-read/feature.json"]}`, ""},
		{"turn bad outputs path", "turn", `{"turn_id":"20261128-153000","status":"ready","classification":[{"kind":"need","summary":"s"}],"refinement":[],"response":"r","outputs":["x.json"]}`, "outputs"},
		{"need with feature path", "need", strings.Replace(need, `"scope_out"`, `"feature_path":"product/work/initiatives/users/features/users-read/feature.json","slice_id":"S1","scope_out"`, 1), ""},
		{"need slice without feature path", "need", strings.Replace(need, `"scope_out"`, `"slice_id":"S1","scope_out"`, 1), "feature_path"},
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

// TestTypes comprueba que se listan los diez tipos del canon.
func TestTypes(t *testing.T) {
	got := strings.Join(Types(canonSchemas(t)), ",")
	want := "answer,backlog,feature,initiative,need,plan,raw,result,task,turn"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// TestResultSelfCheckRequiredForOrchestrator comprueba que un result de
// orchestrator en done o failed exija self_check, y que uno blocked no.
func TestResultSelfCheckRequiredForOrchestrator(t *testing.T) {
	schemas := canonSchemas(t)
	sc := `"self_check":[{"id":"P1","holds":true,"answer":"a"}]`
	ev := `"evidence":[{"criterion_id":"AC1","command":"c","output":"o"}]`
	fail := `"failure":{"expected":"e","observed":"o"}`
	q := `"questions":[{"id":"Q1","question":"q","context":"c","why":"w","recommendation":"r"}]`
	cases := []struct {
		name, doc, wantErr string
	}{
		{"done without self_check", `{"role":"orchestrator","status":"done",` + ev + `}`, "self_check"},
		{"failed without self_check", `{"role":"orchestrator","status":"failed",` + fail + `}`, "self_check"},
		{"done with self_check", `{"role":"orchestrator","status":"done",` + ev + `,` + sc + `}`, ""},
		{"failed with self_check", `{"role":"orchestrator","status":"failed",` + fail + `,` + sc + `}`, ""},
		{"blocked without self_check", `{"role":"orchestrator","status":"blocked",` + q + `}`, ""},
		{"qa done without self_check", `{"role":"qa","status":"done",` + ev + `}`, ""},
		{"empty self_check", `{"role":"orchestrator","status":"done",` + ev + `,"self_check":[]}`, "self_check"},
		{"self_check bad id", `{"role":"orchestrator","status":"done",` + ev + `,"self_check":[{"id":"x","holds":true,"answer":"a"}]}`, "id"},
		{"self_check empty answer", `{"role":"orchestrator","status":"done",` + ev + `,"self_check":[{"id":"P1","holds":true,"answer":""}]}`, "answer"},
		{"self_check extra field", `{"role":"orchestrator","status":"done",` + ev + `,"self_check":[{"id":"P1","holds":true,"answer":"a","x":1}]}`, "x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Validate(schemas, "result", []byte(c.doc))
			switch {
			case c.wantErr == "" && err != nil:
				t.Fatalf("debe pasar, got %v", err)
			case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)):
				t.Fatalf("got %v, want error containing %q", err, c.wantErr)
			}
		})
	}
}
