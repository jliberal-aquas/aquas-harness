package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// needRoot arma una raíz temporal con los contratos reales y un feature.json con dos slices (S1 y la
// certificación S2) y con otra feature de solo certificación.
func needRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	slice := func(id, cert string) string {
		return `{"id":"` + id + `",` + cert + `"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g <&>","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}`
	}
	for feat, slices := range map[string]string{
		"f": slice("S1", "") + "," + slice("S2", `"certification":true,`),
		"g": slice("S1", `"certification":true,`),
	} {
		doc := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[` + slices + `]}`
		dir := filepath.Join(root, "product", "work", "initiatives", "u", "features", feat)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "feature.json"), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// copyModule copia a root el módulo Go y el código de aquas, que compile necesita para construir tools/bin/aquas.exe.
func copyModule(t *testing.T, root string) {
	t.Helper()
	copyTree(t, filepath.Join(repoRoot, "tools"), filepath.Join(root, "tools"))
	for _, name := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join(repoRoot, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// aquasRun corre un subcomando y devuelve su código, stdout y stderr.
func aquasRun(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestNeedBuild comprueba que need build escribe el need de la fila en curso como lo armaba el human-gate
// (campos y formato), sin slice_id para la certificación, y que una fila que no está en curso sale 1 sin escribir.
func TestNeedBuild(t *testing.T) {
	root := needRoot(t)
	for _, add := range [][]string{{"u", "f", "S1"}, {"u", "f", "S2"}, {"u", "g", "S1"}} {
		if code, _, e := aquasRun(t, "", "backlog", "add", "-root", root, "-type", "slice", "-initiative", add[0], "-feature", add[1], "-slice", add[2]); code != 0 {
			t.Fatalf("add %v: %d %s", add, code, e)
		}
	}
	if code, _, e := aquasRun(t, "", "backlog", "start", "-root", root, "1"); code != 0 {
		t.Fatalf("start 1: %d %s", code, e)
	}
	needPath := func(id string) string {
		return filepath.Join(root, "product", "work", "needs", id+".json")
	}

	if code, _, e := aquasRun(t, "", "need", "build", "-root", root, "1"); code != 0 {
		t.Fatalf("need build 1: %d %s", code, e)
	}
	want := `{
  "turn_path": "product/work/turns/20261128-153000/turn.json",
  "goal": "g <&>",
  "scope_in": [
    "a"
  ],
  "scope_out": [],
  "acceptance_criteria": [
    {
      "id": "AC1",
      "criterion": "c"
    }
  ],
  "feature_path": "product/work/initiatives/u/features/f/feature.json",
  "slice_id": "S1"
}
`
	got, err := os.ReadFile(needPath("1"))
	if err != nil || string(got) != want {
		t.Errorf("need 1 = %q (err %v), want %q", got, err, want)
	}
	if code, _, e := aquasRun(t, "", "validate", "-root", root, "need", needPath("1")); code != 0 {
		t.Errorf("validate need 1: %d %s", code, e)
	}

	// Una fila pendiente sale 1 y no escribe.
	if code, _, _ := aquasRun(t, "", "need", "build", "-root", root, "2"); code != 1 {
		t.Errorf("need build 2 (pendiente) = %d, want 1", code)
	}
	if _, err := os.Stat(needPath("2")); err == nil {
		t.Error("need build de una fila pendiente escribió el need")
	}
	if code, _, _ := aquasRun(t, "", "need", "build", "-root", root, "99"); code != 1 {
		t.Errorf("need build 99 (inexistente) = %d, want 1", code)
	}

	// La certificación va sin slice_id.
	for _, id := range []string{"1", "2"} {
		if code, _, e := aquasRun(t, "", "backlog", "cancel", "-root", root, id); code != 0 {
			t.Fatalf("cancel %s: %d %s", id, code, e)
		}
	}
	if code, _, e := aquasRun(t, "", "backlog", "start", "-root", root, "3"); code != 0 {
		t.Fatalf("start 3: %d %s", code, e)
	}
	if code, _, e := aquasRun(t, "", "need", "build", "-root", root, "3"); code != 0 {
		t.Fatalf("need build 3: %d %s", code, e)
	}
	cert, err := os.ReadFile(needPath("3"))
	if err != nil || strings.Contains(string(cert), "slice_id") || !strings.Contains(string(cert), `"feature_path": "product/work/initiatives/u/features/g/feature.json"`) {
		t.Errorf("need 3 = %q (err %v), want con feature_path y sin slice_id", cert, err)
	}
	if code, _, e := aquasRun(t, "", "validate", "-root", root, "need", needPath("3")); code != 0 {
		t.Errorf("validate need 3: %d %s", code, e)
	}
}

// TestTurnAssignsID comprueba que aquas turn sin turn_id lo crea con la hora UTC AAAAMMDD-HHMMSS,
// lo imprime y escribe el turno con ese id.
func TestTurnAssignsID(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	env := `{"message":"hola","turn":{"status":"refining","classification":[{"kind":"comment","summary":"s"}],"refinement":[],"response":"r"}}`
	code, out, e := aquasRun(t, env, "turn", "-root", root)
	if code != 0 {
		t.Fatalf("turn sin turn_id: %d\nstdout: %s\nstderr: %s", code, out, e)
	}
	m := regexp.MustCompile(`(?m)^turn_id: (\d{8}-\d{6})$`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("stdout %q no imprime «turn_id: AAAAMMDD-HHMMSS»", out)
	}
	data, err := os.ReadFile(filepath.Join(root, "product", "work", "turns", m[1], "turn.json"))
	if err != nil {
		t.Fatal(err)
	}
	var turn struct {
		TurnID string `json:"turn_id"`
	}
	if err := json.Unmarshal(data, &turn); err != nil || turn.TurnID != m[1] {
		t.Errorf("turn.json turn_id = %q (err %v), want %q", turn.TurnID, err, m[1])
	}
	if _, err := os.Stat(filepath.Join(root, "product", "work", "turns", m[1], "raw.json")); err != nil {
		t.Errorf("raw.json no existe: %v", err)
	}
	// Con turn_id explícito no imprime nada nuevo.
	explicit := `{"message":"hola","turn":{"turn_id":"20261130-100000","status":"refining","classification":[{"kind":"comment","summary":"s"}],"refinement":[],"response":"r"}}`
	if code, out, e := aquasRun(t, explicit, "turn", "-root", root); code != 0 || strings.Contains(out, "turn_id:") {
		t.Errorf("turn con turn_id: %d %q %s, want 0 y sin línea turn_id:", code, out, e)
	}
}

// splitCommand parte un comando en palabras respetando las comillas dobles.
func splitCommand(cmd string) []string {
	var words []string
	var cur strings.Builder
	quoted, has := false, false
	for _, r := range cmd {
		switch {
		case r == '"':
			quoted, has = !quoted, true
		case r == ' ' && !quoted:
			if has {
				words = append(words, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		words = append(words, cur.String())
	}
	return words
}

// TestCompiledGuardCommandDenies compila el repositorio en una raíz temporal, corre el comando que quedó
// en .claude/settings.json con la entrada PreToolUse del human-gate y comprueba que niega cat y deja pasar backlog next.
func TestCompiledGuardCommandDenies(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance"), filepath.Join(root, ".aquas-governance"))
	copyModule(t, root)
	// El root de la configuración apunta a la raíz temporal, para que el comando compilado la use.
	cfgPath := filepath.Join(root, ".aquas-governance", "config", "settings.json")
	b, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	cfg["root"] = filepath.ToSlash(root)
	if b, err = json.Marshal(cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, e := aquasRun(t, "", "compile", "-root", root); code != 0 {
		t.Fatalf("compile: %d\n%s\n%s", code, out, e)
	}

	settings, err := os.ReadFile(filepath.Join(root, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Hooks struct {
			PreToolUse []struct {
				Hooks []struct {
					Command string `json:"command"`
				} `json:"hooks"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(settings, &s); err != nil || len(s.Hooks.PreToolUse) != 1 {
		t.Fatalf("settings.json sin PreToolUse: %v\n%s", err, settings)
	}
	words := splitCommand(s.Hooks.PreToolUse[0].Hooks[0].Command)
	call := func(command string) (string, error) {
		in, err := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "agent_type": "human-gate", "tool_name": "Bash", "tool_input": map[string]string{"command": command}})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(words[0], words[1:]...)
		cmd.Stdin = bytes.NewReader(in)
		out, err := cmd.Output()
		return string(out), err
	}
	out, err := call("cat product/work/backlog.json")
	if err != nil || !strings.Contains(out, `"permissionDecision":"deny"`) {
		t.Errorf("cat backlog.json: salida %q, err %v, want permissionDecision deny", out, err)
	}
	out, err = call("go run ./tools/cmd/aquas backlog next")
	if err != nil || out != "" {
		t.Errorf("backlog next: salida %q, err %v, want salida 0 y vacía", out, err)
	}
}
