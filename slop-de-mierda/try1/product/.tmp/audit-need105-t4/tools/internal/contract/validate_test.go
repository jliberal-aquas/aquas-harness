package contract

import (
	"errors"
	"fmt"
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
	featureDoc    = `{"goal":"g","design":"d","depends_on":[],"integration_tests":["go test ./..."],"slices":[{"id":"S1","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}`
	rowSlice      = `{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"pending","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-11-30T12:00:00Z","priority":1,"path":"product/work/initiatives/users/features/users-read/feature.json"}`
	rowInbox      = `{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261129-000000","status":"pending","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-11-30T12:00:00Z","priority":2,"path":"product/work/turns/20261129-000000/raw.json"}`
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
		{"task valid", "task", `{"turn_path":"product/work/turns/20261129-000000/turn.json","id":"T1","role":"implementer","goal":"g","acceptance_criteria":["AC1"]}`, ""},
		{"task human-gate role", "task", `{"turn_path":"product/work/turns/20261129-000000/turn.json","id":"T1","role":"human-gate","goal":"g","acceptance_criteria":["AC1"]}`, "role"},
		{"plan valid", "plan", `{"turn_path":"product/work/turns/20261128-153000/turn.json","tasks":[{"turn_path":"product/work/turns/20261129-000000/turn.json","id":"T1","role":"qa","goal":"g","acceptance_criteria":["AC1"]}]}`, ""},
		{"result done without evidence", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"qa","status":"done"}`, "evidence"},
		{"result done with empty evidence", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"qa","status":"done","evidence":[]}`, "evidence"},
		{"result done with evidence", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"qa","status":"done","evidence":[{"criterion_id":"AC1","command":"go test ./...","output":"ok"}]}`, ""},
		{"result blocked without questions", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"blocked"}`, "questions"},
		{"result blocked with question", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"blocked","questions":[{"id":"Q1","question":"q","context":"c","why":"w","recommendation":"r"}]}`, ""},
		{"result question without why", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"blocked","questions":[{"id":"Q1","question":"q","context":"c","recommendation":"r"}]}`, "why"},
		{"task reviewer role", "task", `{"turn_path":"product/work/turns/20261129-000000/turn.json","id":"T2","role":"reviewer","goal":"g","acceptance_criteria":["AC1"]}`, ""},
		{"result done with judgement finding", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"done","evidence":[{"criterion_id":"AC1","command":"go vet ./...","output":"(sin salida)"}],"findings":[{"id":"F1","axis":"standards","severity":"judgement","file":"tools/x.go","rule":"posible Feature Envy","observed":"o","fix":"f"}]}`, ""},
		{"result done with hard finding", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"done","evidence":[{"criterion_id":"AC1","command":"go vet ./...","output":"(sin salida)"}],"findings":[{"id":"F1","axis":"standards","severity":"hard","file":"tools/x.go","rule":"go-engineering · Errores","observed":"o","fix":"f"}]}`, "severity"},
		{"result failed with hard finding", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"failed","failure":{"expected":"e","observed":"o"},"findings":[{"id":"F1","axis":"spec","severity":"hard","file":"tools/x.go","line":12,"rule":"AC1","observed":"o","fix":"f"}]}`, ""},
		{"result finding without rule", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"failed","failure":{"expected":"e","observed":"o"},"findings":[{"id":"F1","axis":"standards","severity":"hard","file":"tools/x.go","observed":"o","fix":"f"}]}`, "rule"},
		{"result architect with proposal", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"architect","status":"done","evidence":[{"criterion_id":"AC1","command":"git log","output":"o"}],"proposal":{"goal":"g","design":"d","depends_on":[],"integration_tests":["go test ./..."],"slices":[{"id":"S1","certification":true,"turn_path":"product/work/turns/20261129-120000/turn.json","goal":"g","scope_in":["x"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}}`, ""},
		{"result proposal without integration test", "result", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"architect","status":"done","evidence":[{"criterion_id":"AC1","command":"git log","output":"o"}],"proposal":{"goal":"g","design":"d","depends_on":[],"integration_tests":[],"slices":[{"id":"S1","certification":true,"turn_path":"product/work/turns/20261129-120000/turn.json","goal":"g","scope_in":["x"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}}`, "integration_tests"},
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
		{"backlog inbox paused", "backlog", `[` + strings.Replace(rowInbox, `"pending"`, `"paused"`, 1) + `]`, "status"},
		{"backlog bug paused", "backlog", `[` + strings.Replace(strings.Replace(strings.Replace(rowSlice, `"type":"slice"`, `"type":"bug"`, 1), `"turn":""`, `"turn":"20261129-000000"`, 1), `"pending"`, `"paused"`, 1) + `]`, "status"},
		{"backlog bug without turn", "backlog", `[` + strings.Replace(rowSlice, `"type":"slice"`, `"type":"bug"`, 1) + `]`, "turn"},
		{"backlog slice paused", "backlog", `[` + strings.Replace(rowSlice, `"pending"`, `"paused"`, 1) + `]`, ""},
		{"backlog type certification", "backlog", `[` + strings.Replace(rowSlice, `"type":"slice"`, `"type":"certification"`, 1) + `]`, "type"},
		{"backlog slice with inbox path", "backlog", `[` + strings.Replace(rowSlice, `features/users-read/feature.json`, `x`, 1) + `]`, "path"},
		{"backlog open row without priority", "backlog", `[` + strings.Replace(rowSlice, `"priority":1,`, ``, 1) + `]`, "priority"},
		{"feature without certification slice", "feature", strings.Replace(featureDoc, `"certification":true,`, ``, 1), "slices"},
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
		{"done without self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"done",` + ev + `}`, "self_check"},
		{"failed without self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"failed",` + fail + `}`, "self_check"},
		{"done with self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"done",` + ev + `,` + sc + `}`, ""},
		{"failed with self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"failed",` + fail + `,` + sc + `}`, ""},
		{"blocked without self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"blocked",` + q + `}`, ""},
		{"qa done without self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"qa","status":"done",` + ev + `}`, ""},
		{"empty self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"done",` + ev + `,"self_check":[]}`, "self_check"},
		{"self_check bad id", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"done",` + ev + `,"self_check":[{"id":"x","holds":true,"answer":"a"}]}`, "id"},
		{"self_check empty answer", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"done",` + ev + `,"self_check":[{"id":"P1","holds":true,"answer":""}]}`, "answer"},
		{"self_check extra field", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"done",` + ev + `,"self_check":[{"id":"P1","holds":true,"answer":"a","x":1}]}`, "x"},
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

// TestTaskRequiresTurnPath comprueba que task exija turn_path con el formato de need.
func TestTaskRequiresTurnPath(t *testing.T) {
	requireTurnPath(t, "task", `{"id":"T1","role":"qa","goal":"g","acceptance_criteria":["AC1"]%s}`)
}

// TestResultRequiresTurnPath comprueba que result exija turn_path con el formato de need.
func TestResultRequiresTurnPath(t *testing.T) {
	requireTurnPath(t, "result", `{"role":"qa","status":"done","evidence":[{"criterion_id":"AC1","command":"c","output":"o"}]%s}`)
}

// requireTurnPath prueba un tipo sin turn_path, con uno mal formado y con uno válido.
func requireTurnPath(t *testing.T, typ, tmpl string) {
	t.Helper()
	schemas := canonSchemas(t)
	cases := []struct{ name, extra, wantErr string }{
		{"missing", ``, "turn_path"},
		{"malformed", `,"turn_path":"work/pedidos/turn.json"`, "turn_path"},
		{"valid", `,"turn_path":"product/work/turns/20261129-171630/turn.json"`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Validate(schemas, typ, []byte(fmt.Sprintf(tmpl, c.extra)))
			switch {
			case c.wantErr == "" && err != nil:
				t.Errorf("got %v, want nil", err)
			case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)):
				t.Errorf("got %v, want error containing %q", err, c.wantErr)
			}
		})
	}
}
