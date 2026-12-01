package adapter

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aquas-tools/tools/internal/closing"
	"aquas-tools/tools/internal/guard"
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
	in, ev, err := Read(context.Background(), "claude-code", strings.NewReader(fixtureInput(t, "subagent-stop.json")))
	if err != nil {
		t.Fatal(err)
	}
	if want := "No existe `README.md` en la raíz del repositorio."; !strings.HasPrefix(in.Message, want) {
		t.Errorf("Message = %q, want prefijo %q", in.Message, want)
	}
	if ev != "SubagentStop" {
		t.Errorf("evento = %q, want SubagentStop", ev)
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
	in, _, err := Read(context.Background(), "claude-code", strings.NewReader(handbackStop(t, "subagent-handback-transcript.jsonl", path)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(in.Message, path) {
		t.Errorf("Message = %q, want que nombre %q", in.Message, path)
	}
	in, _, err = Read(context.Background(), "claude-code", strings.NewReader(handbackStop(t, "subagent-nohandback-transcript.jsonl", path)))
	if err != nil {
		t.Fatal(err)
	}
	if in.Message != "" {
		t.Errorf("sin SubagentHandback Message = %q, want vacío", in.Message)
	}
}

// TestClaudeCodeReadsStopWithoutTranscript comprueba que un Stop sin transcript dé cero llamadas.
func TestClaudeCodeReadsStopWithoutTranscript(t *testing.T) {
	in, _, err := Read(context.Background(), "claude-code", strings.NewReader(`{"hook_event_name":"Stop","stop_hook_active":false,"last_assistant_message":"x"}`))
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
		if _, _, err := Read(context.Background(), c.harness, strings.NewReader(c.in)); err == nil {
			t.Errorf("%s: debe devolver error", c.name)
		}
	}
}

// TestClaudeCodeWritesBlock comprueba la salida exacta: un bloqueo con todos
// los problemas, y nada cuando no hay ninguno.
func TestClaudeCodeWritesBlock(t *testing.T) {
	var out bytes.Buffer
	v := closing.Verdict{Problems: []closing.Problem{{Text: "D1 plan.json: falta"}, {Text: "P8 sin respuesta"}}}
	if err := Write("claude-code", "Stop", &out, v); err != nil {
		t.Fatal(err)
	}
	want := `{"decision":"block","reason":"Chequeo de cierre: aún no puedes terminar.\n- D1 plan.json: falta\n- P8 sin respuesta"}` + "\n"
	if out.String() != want {
		t.Errorf("Write = %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := Write("claude-code", "Stop", &out, closing.Verdict{}); err != nil || out.Len() != 0 {
		t.Errorf("sin problemas no se escribe nada: %q, %v", out.String(), err)
	}
	if err := Write("pi", "Stop", &out, v); err == nil {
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

// TestClaudeCodeReadsPreToolUseHandback comprueba que el adaptador lea el PreToolUse sobre
// SubagentHandback: mensaje de tool_input, agente, Retry true y llamadas del transcript.
func TestClaudeCodeReadsPreToolUseHandback(t *testing.T) {
	in, ev, err := Read(context.Background(), "claude-code", strings.NewReader(preToolUseFixture(t, "git status")))
	if err != nil {
		t.Fatal(err)
	}
	if ev != "PreToolUse" {
		t.Errorf("evento = %q, want PreToolUse", ev)
	}
	if want := "Listo. Mi result está en product/work/turns/20261129-000000/need1/result.json"; in.Message != want {
		t.Errorf("Message = %q, want %q", in.Message, want)
	}
	if in.Agent != "orchestrator" {
		t.Errorf("Agent = %q, want orchestrator", in.Agent)
	}
	if !in.Retry {
		t.Error("Retry debe ser true: la entrega ya pasó por el bloqueo si lo hubo")
	}
	if len(in.Calls) == 0 {
		t.Error("Calls debe traer las llamadas del transcript")
	}
}

// TestClaudeCodeWritesDeny comprueba la salida exacta de PreToolUse: deny con el mismo
// texto que Stop, y nada cuando no hay problemas.
func TestClaudeCodeWritesDeny(t *testing.T) {
	var out bytes.Buffer
	v := closing.Verdict{Problems: []closing.Problem{{Text: "D1 plan.json: falta"}}}
	if err := Write("claude-code", "PreToolUse", &out, v); err != nil {
		t.Fatal(err)
	}
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"Chequeo de cierre: aún no puedes terminar.\n- D1 plan.json: falta"}}` + "\n"
	if out.String() != want {
		t.Errorf("Write = %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := Write("claude-code", "PreToolUse", &out, closing.Verdict{}); err != nil || out.Len() != 0 {
		t.Errorf("sin problemas no se escribe nada: %q, %v", out.String(), err)
	}
}

// writeSubagentTranscript crea la sesión principal con main y el transcript derivado del
// subagente agent-7f3e9a con sub; devuelve la ruta de la sesión principal, sin .jsonl.
func writeSubagentTranscript(t *testing.T, main, sub string) string {
	t.Helper()
	line := func(cmd string) string {
		return `{"message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"` + cmd + `"}}]}}` + "\n"
	}
	base := filepath.Join(t.TempDir(), "session")
	if err := os.MkdirAll(filepath.Join(base, "subagents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base+".jsonl", []byte(line(main)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "subagents", "agent-7f3e9a.jsonl"), []byte(line(sub)), 0o644); err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(base, `\`, "/")
}

// preToolUseFixture arma el PreToolUse del fixture con la sesión principal (push solo allí)
// y un subagente con sub; sin agent_transcript_path, así que ejercita la rama derivada.
func preToolUseFixture(t *testing.T, sub string) string {
	t.Helper()
	base := writeSubagentTranscript(t, "git push", sub)
	b, err := os.ReadFile(filepath.Join("testdata", "pretooluse-handback.json"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "TRANSCRIPT", base+".jsonl")
}

// TestPreToolUseUsesSubagentTranscript comprueba que PreToolUse lea las llamadas del
// subagente derivado y no las de la sesión principal.
func TestPreToolUseUsesSubagentTranscript(t *testing.T) {
	in, _, err := Read(context.Background(), "claude-code", strings.NewReader(preToolUseFixture(t, "git push")))
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Calls) != 1 || in.Calls[0].Command != "git push" {
		t.Errorf("Calls = %v, want el git push del subagente", in.Calls)
	}
	in, _, err = Read(context.Background(), "claude-code", strings.NewReader(preToolUseFixture(t, "git status")))
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Calls) != 1 || in.Calls[0].Command != "git status" {
		t.Errorf("Calls = %v, want solo git status: el push de la sesión principal no cuenta", in.Calls)
	}
}

// TestSubagentTranscript comprueba cada rama de la resolución de la ruta del transcript.
func TestSubagentTranscript(t *testing.T) {
	tests := []struct {
		name string
		in   stopInput
		want string
	}{
		{"agent_transcript_path manda", stopInput{AgentTranscriptPath: "/a/x.jsonl", TranscriptPath: "/s.jsonl", AgentID: "z"}, "/a/x.jsonl"},
		{"transcript_path ya es del subagente", stopInput{TranscriptPath: "/s/subagents/agent-z.jsonl", AgentID: "z"}, "/s/subagents/agent-z.jsonl"},
		{"transcript_path ya es del subagente con prefijo", stopInput{TranscriptPath: "/s/subagents/agent-z.jsonl", AgentID: "agent-z"}, "/s/subagents/agent-z.jsonl"},
		{"sesión principal se deriva", stopInput{TranscriptPath: "/s/main.jsonl", AgentID: "z"}, "/s/main/subagents/agent-z.jsonl"},
		{"sesión principal con prefijo en el id", stopInput{TranscriptPath: "/s/main.jsonl", AgentID: "agent-z"}, "/s/main/subagents/agent-z.jsonl"},
		{"sin agent_id queda transcript_path", stopInput{TranscriptPath: "/s/main.jsonl"}, "/s/main.jsonl"},
		{"sin nada", stopInput{}, ""},
	}
	for _, tt := range tests {
		if got := subagentTranscript(tt.in); got != tt.want {
			t.Errorf("%s: subagentTranscript = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestReadClaudeCodeTool comprueba que el adaptador lea agent_type, tool_name y tool_input, marque las herramientas de flujo y escriba el deny.
func TestReadClaudeCodeTool(t *testing.T) {
	in := `{"hook_event_name":"PreToolUse","agent_type":"qa","tool_name":"Bash","tool_input":{"command":"go test ./...","file_path":"a/b.go","subagent_type":"reader"}}`
	got, err := ReadTool("claude-code", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := guard.Call{Role: "qa", Tool: "Bash", Command: "go test ./...", Path: "a/b.go", SubagentType: "reader"}
	if got != want {
		t.Errorf("ReadTool = %+v, want %+v", got, want)
	}
	flow, err := ReadTool("claude-code", strings.NewReader(`{"tool_name":"SubagentHandback"}`))
	if err != nil || !flow.Flow {
		t.Errorf("SubagentHandback = %+v, %v, want Flow", flow, err)
	}
	if c, _ := ReadTool("claude-code", strings.NewReader(`{"tool_name":"Read"}`)); c.Flow {
		t.Error("Read no es herramienta de flujo")
	}
	if _, err := ReadTool("claude-code", strings.NewReader("no es json")); err == nil {
		t.Error("una entrada que no es JSON no falló")
	}
	var out bytes.Buffer
	if err := WriteTool("claude-code", &out, guard.Decision{Allow: true}); err != nil || out.Len() != 0 {
		t.Errorf("allow escribió %q, %v", out.String(), err)
	}
	if err := WriteTool("claude-code", &out, guard.Decision{Reason: "no"}); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`"hookEventName":"PreToolUse"`, `"permissionDecision":"deny"`, `"permissionDecisionReason":"no"`} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("deny %q no contiene %q", out.String(), w)
		}
	}
}

// TestReadClaudeCodeGrep comprueba que el adaptador lea path y glob de Grep, y use cwd como path cuando Grep no trae uno.
func TestReadClaudeCodeGrep(t *testing.T) {
	cases := []struct {
		in   string
		want guard.Call
	}{
		{`{"tool_name":"Grep","cwd":"D:/x","tool_input":{"pattern":"a","path":"src","glob":"*.go"}}`, guard.Call{Tool: "Grep", Path: "src", Glob: "*.go"}},
		{`{"tool_name":"Grep","cwd":"D:/x","tool_input":{"pattern":"a"}}`, guard.Call{Tool: "Grep", Path: "D:/x"}},
		{`{"tool_name":"Grep","tool_input":{"pattern":"a"}}`, guard.Call{Tool: "Grep"}},
		{`{"tool_name":"Read","cwd":"D:/x","tool_input":{"file_path":"a.go"}}`, guard.Call{Tool: "Read", Path: "a.go"}},
	}
	for _, c := range cases {
		got, err := ReadTool("claude-code", strings.NewReader(c.in))
		if err != nil || got != c.want {
			t.Errorf("ReadTool(%s) = %+v, %v, want %+v", c.in, got, err, c.want)
		}
	}
}
