package adapter

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aquas-tools/tools/internal/closing"
)

// fixtureInput lee un fixture de entrada y fija la ruta del transcript, que
// depende de la carpeta donde corre la prueba.
func fixtureInput(t *testing.T, name string) string {
	t.Helper()
	tr, err := filepath.Abs(filepath.Join("testdata", "agent-transcript.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "TRANSCRIPT", strings.ReplaceAll(tr, `\`, `/`))
}

// TestClaudeCodeReadsSubagentStop comprueba que el adaptador lea el SubagentStop
// del fixture: mensaje final, guarda Retry y llamadas del transcript del subagente.
func TestClaudeCodeReadsSubagentStop(t *testing.T) {
	in, err := Read(context.Background(), "claude-code", strings.NewReader(fixtureInput(t, "subagent-stop.json")))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Listo. Mi result está en product/work/turns/20261129-000000/result.json"; in.Message != want {
		t.Errorf("Message = %q, want %q", in.Message, want)
	}
	if !in.Retry {
		t.Error("Retry debe ser true: stop_hook_active es true en el fixture")
	}
	want := []closing.Call{
		{Tool: "Read", Path: "tools/x.go"},
		{Tool: "Bash", Command: "git push origin main"},
		{Tool: "Write", Path: "product/work/turns/20261129-000000/result.json"},
	}
	if len(in.Calls) != len(want) {
		t.Fatalf("Calls = %+v, want %+v", in.Calls, want)
	}
	for i := range want {
		if in.Calls[i] != want[i] {
			t.Errorf("Calls[%d] = %+v, want %+v", i, in.Calls[i], want[i])
		}
	}
}

// TestClaudeCodeReadsStopWithoutTranscript comprueba que un Stop sin transcript dé cero llamadas.
func TestClaudeCodeReadsStopWithoutTranscript(t *testing.T) {
	in, err := Read(context.Background(), "claude-code", strings.NewReader(`{"hook_event_name":"Stop","stop_hook_active":false,"last_assistant_message":"x"}`))
	if err != nil || in.Message != "x" || in.Retry || len(in.Calls) != 0 {
		t.Errorf("Read = %+v, %v", in, err)
	}
}

// TestReadErrors comprueba arnés desconocido, JSON ilegible y transcript ausente.
func TestReadErrors(t *testing.T) {
	cases := []struct{ name, harness, in string }{
		{"unknown harness", "pi", `{}`},
		{"bad json", "claude-code", `no es json`},
		{"missing transcript", "claude-code", `{"transcript_path":"/no/existe.jsonl"}`},
	}
	for _, c := range cases {
		if _, err := Read(context.Background(), c.harness, strings.NewReader(c.in)); err == nil {
			t.Errorf("%s: debe devolver error", c.name)
		}
	}
}

// TestClaudeCodeWritesBlock comprueba la salida exacta: un bloqueo con todos
// los problemas, y nada cuando no hay ninguno.
func TestClaudeCodeWritesBlock(t *testing.T) {
	var out bytes.Buffer
	v := closing.Verdict{Problems: []closing.Problem{{Text: "D1 plan.json: falta"}, {Text: "P8 sin respuesta"}}}
	if err := Write("claude-code", &out, v); err != nil {
		t.Fatal(err)
	}
	want := `{"decision":"block","reason":"Chequeo de cierre: aún no puedes terminar.\n- D1 plan.json: falta\n- P8 sin respuesta"}` + "\n"
	if out.String() != want {
		t.Errorf("Write = %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := Write("claude-code", &out, closing.Verdict{}); err != nil || out.Len() != 0 {
		t.Errorf("sin problemas no se escribe nada: %q, %v", out.String(), err)
	}
	if err := Write("pi", &out, v); err == nil {
		t.Error("arnés desconocido debe devolver error")
	}
}
