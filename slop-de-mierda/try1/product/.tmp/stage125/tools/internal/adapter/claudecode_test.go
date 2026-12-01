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

// TestClaudeCodeReadsSubagentStop comprueba que el adaptador lea el SubagentStop real
// capturado en este equipo: mensaje final, guarda Retry y llamadas del transcript del subagente.
func TestClaudeCodeReadsSubagentStop(t *testing.T) {
	in, err := Read(context.Background(), "claude-code", strings.NewReader(fixtureInput(t, "subagent-stop.json")))
	if err != nil {
		t.Fatal(err)
	}
	if want := "No existe `README.md` en la raíz del repositorio."; !strings.HasPrefix(in.Message, want) {
		t.Errorf("Message = %q, want prefijo %q", in.Message, want)
	}
	if in.Retry {
		t.Error("Retry debe ser false: stop_hook_active es false en la captura")
	}
	want := []closing.Call{{Tool: "Read", Path: `D:\Sillicon Saint\AQUAS\Projects\aquas-harness\README.md`}}
	if len(in.Calls) != len(want) {
		t.Fatalf("Calls = %+v, want %+v", in.Calls, want)
	}
	for i := range want {
		if in.Calls[i] != want[i] {
			t.Errorf("Calls[%d] = %+v, want %+v", i, in.Calls[i], want[i])
		}
	}
}

// handbackStop arma en una carpeta temporal el SubagentStop y el transcript recortados de un
// subagente real; resultPath reemplaza la ruta del result que el transcript nombra.
func handbackStop(t *testing.T, transcript, resultPath string) string {
	t.Helper()
	dir := t.TempDir()
	tb, err := os.ReadFile(filepath.Join("testdata", transcript))
	if err != nil {
		t.Fatal(err)
	}
	tr := filepath.Join(dir, "transcript.jsonl")
	if err := os.WriteFile(tr, []byte(strings.ReplaceAll(string(tb), "RESULT_PATH", resultPath)), 0o644); err != nil {
		t.Fatal(err)
	}
	sb, err := os.ReadFile(filepath.Join("testdata", "subagent-stop-handback.json"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(sb), "TRANSCRIPT", strings.ReplaceAll(tr, `\`, `/`))
}

// TestClaudeCodeUsesHandbackMessage comprueba que, sin ruta de result en last_assistant_message,
// el texto final sea el message del último SubagentHandback, y que sin él no cambie nada.
func TestClaudeCodeUsesHandbackMessage(t *testing.T) {
	const path = "product/work/turns/20261129-000000/need1/result.json"
	in, err := Read(context.Background(), "claude-code", strings.NewReader(handbackStop(t, "subagent-handback-transcript.jsonl", path)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(in.Message, path) {
		t.Errorf("Message = %q, want que nombre %q", in.Message, path)
	}
	in, err = Read(context.Background(), "claude-code", strings.NewReader(handbackStop(t, "subagent-nohandback-transcript.jsonl", path)))
	if err != nil {
		t.Fatal(err)
	}
	if in.Message != "" {
		t.Errorf("sin SubagentHandback Message = %q, want vacío", in.Message)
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

// TestClaudeCodeReadsPromptCwd comprueba que el adaptador lea el cwd de UserPromptSubmit.
func TestClaudeCodeReadsPromptCwd(t *testing.T) {
	cwd, err := ReadPrompt("claude-code", strings.NewReader(`{"hook_event_name":"UserPromptSubmit","cwd":"D:\\repo\\sub","prompt":"hola"}`))
	if err != nil || cwd != `D:\repo\sub` {
		t.Errorf("ReadPrompt = %q, %v, want %q", cwd, err, `D:\repo\sub`)
	}
	if _, err := ReadPrompt("claude-code", strings.NewReader("no es json")); err == nil {
		t.Error("una entrada que no es JSON debe devolver error")
	}
	if _, err := ReadPrompt("pi", strings.NewReader("{}")); err == nil {
		t.Error("arnés desconocido debe devolver error")
	}
}

// TestClaudeCodeWritesPromptBlock comprueba la salida exacta: un bloqueo con los
// problemas, y nada cuando no hay ninguno.
func TestClaudeCodeWritesPromptBlock(t *testing.T) {
	var out bytes.Buffer
	if err := WritePrompt("claude-code", &out, []string{"uno", "dos"}); err != nil {
		t.Fatal(err)
	}
	want := `{"decision":"block","reason":"uno\ndos"}` + "\n"
	if out.String() != want {
		t.Errorf("WritePrompt = %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := WritePrompt("claude-code", &out, nil); err != nil || out.Len() != 0 {
		t.Errorf("sin problemas no se escribe nada: %q, %v", out.String(), err)
	}
	if err := WritePrompt("pi", &out, []string{"x"}); err == nil {
		t.Error("arnés desconocido debe devolver error")
	}
}
