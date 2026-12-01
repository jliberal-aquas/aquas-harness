package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"aquas-tools/tools/internal/closing"
)

// repoRoot es la raíz del repositorio vista desde tools/cmd/aquas.
var repoRoot = filepath.Join("..", "..", "..")

// sealNeed deja en root el need id con su result.json y el sello del chequeo de cierre,
// para que backlog done lo acepte.
func sealNeed(t *testing.T, root string, id int) {
	t.Helper()
	dir := fmt.Sprintf("product/work/turns/20261128-153000/need%d", id)
	for name, content := range map[string]string{
		fmt.Sprintf("product/work/needs/%d.json", id): `{"turn_path":"product/work/turns/20261128-153000/turn.json"}`,
		dir + "/result.json":                          `{}`,
	} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := closing.WriteSeal(root, dir); err != nil {
		t.Fatal(err)
	}
}

// TestBacklogFlow recorre add, next, start, pause, done y cancel en una raíz temporal
// y comprueba los códigos de salida: 0 bien, 1 rechazado.
func TestBacklogFlow(t *testing.T) {
	root := t.TempDir()
	cdir := filepath.Join(root, ".aquas-governance", "config", "contracts")
	if err := os.MkdirAll(cdir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(repoRoot, ".aquas-governance", "config", "contracts")
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cdir, e.Name()), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fdir := filepath.Join(root, "product", "work", "initiatives", "u", "features", "f")
	if err := os.MkdirAll(fdir, 0o755); err != nil {
		t.Fatal(err)
	}
	feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S2","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
	if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
		t.Fatal(err)
	}
	sealNeed(t, root, 1)
	steps := []struct {
		name string
		args []string
		want int
		out  string
	}{
		{"add certification", []string{"add", "-type", "certification", "-initiative", "u", "-feature", "f"}, 1, ""},
		{"add inbox", []string{"add", "-type", "inbox"}, 1, ""},
		{"add slice", []string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S1"}, 0, "fila 1 agregada (slice)"},
		{"add slice 2", []string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S2"}, 0, "fila 2 agregada (slice)"},
		{"add bug without turn", []string{"add", "-type", "bug", "-initiative", "u", "-feature", "f", "-slice", "S1"}, 1, ""},
		{"next", []string{"next"}, 0, `"id": 1`},
		{"next prints the row", []string{"next"}, 0, `"path": "product/work/initiatives/u/features/f/feature.json"`},
		{"next prints dates", []string{"next"}, 0, `"created_at": "`},
		{"next prints priority", []string{"next"}, 0, `"priority": 1`},
		{"start out of order", []string{"start", "2"}, 1, ""},
		{"start", []string{"start", "1"}, 0, "fila 1 en curso"},
		{"start busy", []string{"start", "2"}, 1, ""},
		{"pause", []string{"pause", "1"}, 0, "fila 1 en pausa"},
		{"cancel", []string{"cancel", "2"}, 0, "fila 2 cancelada y archivada"},
		{"resume", []string{"start", "1"}, 0, "fila 1 en curso"},
		{"done", []string{"done", "1"}, 0, "fila 1 terminada y archivada"},
		{"next empty", []string{"next"}, 0, "ninguna fila disponible"},
	}
	for _, c := range steps {
		var out, errOut bytes.Buffer
		args := append([]string{"backlog", c.args[0], "-root", root}, c.args[1:]...)
		if got := run(args, strings.NewReader(""), &out, &errOut); got != c.want {
			t.Fatalf("%s: got %d, want %d\nstdout: %s\nstderr: %s", c.name, got, c.want, out.String(), errOut.String())
		}
		if c.out != "" && !strings.Contains(out.String(), c.out) {
			t.Errorf("%s: stdout %q no contiene %q", c.name, out.String(), c.out)
		}
	}
}

// TestBacklogAddInbox comprueba que add -type inbox exige -turn y agrega la fila.
func TestBacklogAddInbox(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	for _, c := range []struct {
		args []string
		want int
		out  string
	}{
		{[]string{"add", "-type", "inbox"}, 1, ""},
		{[]string{"add", "-type", "inbox", "-turn", "20261129-000000"}, 0, "fila 1 agregada (inbox)"},
	} {
		var out, errOut bytes.Buffer
		args := append([]string{"backlog", c.args[0], "-root", root}, c.args[1:]...)
		if got := run(args, strings.NewReader(""), &out, &errOut); got != c.want {
			t.Fatalf("%v: got %d, want %d\nstdout: %s\nstderr: %s", c.args, got, c.want, out.String(), errOut.String())
		}
		if c.out != "" && !strings.Contains(out.String(), c.out) {
			t.Errorf("%v: stdout %q no contiene %q", c.args, out.String(), c.out)
		}
	}
}

// TestBacklogCommandDoneAndCancelCreateNoRow comprueba que done del S1 y cancel del S2
// no agregan ninguna fila: el backlog abierto queda vacío.
func TestBacklogCommandDoneAndCancelCreateNoRow(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	fdir := filepath.Join(root, "product", "work", "initiatives", "u", "features", "f")
	if err := os.MkdirAll(fdir, 0o755); err != nil {
		t.Fatal(err)
	}
	feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S2","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
	if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
		t.Fatal(err)
	}
	sealNeed(t, root, 1)
	steps := []struct {
		args []string
		out  string
	}{
		{[]string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S1"}, "fila 1 agregada"},
		{[]string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S2"}, "fila 2 agregada"},
		{[]string{"start", "1"}, "fila 1 en curso"},
		{[]string{"done", "1"}, "fila 1 terminada y archivada"},
		{[]string{"cancel", "2"}, "fila 2 cancelada y archivada"},
	}
	for _, c := range steps {
		var out, errOut bytes.Buffer
		args := append([]string{"backlog", c.args[0], "-root", root}, c.args[1:]...)
		if got := run(args, strings.NewReader(""), &out, &errOut); got != 0 {
			t.Fatalf("%v: got %d\nstdout: %s\nstderr: %s", c.args, got, out.String(), errOut.String())
		}
		if !strings.Contains(out.String(), c.out) {
			t.Errorf("%v: stdout %q no contiene %q", c.args, out.String(), c.out)
		}
		if strings.Contains(out.String(), "certification") {
			t.Errorf("%v: stdout %q habla de certification", c.args, out.String())
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "product", "work", "backlog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != "[]" {
		t.Errorf("backlog.json = %s, want []", data)
	}
}

// TestRunExitCodes comprueba el despacho de subcomandos y sus códigos de salida
// con los schemas reales del canon.
func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(good, []byte(`{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"qa","status":"done","evidence":[{"criterion_id":"AC1","command":"go test","output":"ok"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte(`{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"qa","status":"done"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"no args", nil, 2},
		{"unknown", []string{"canonc"}, 2},
		{"valid contract", []string{"validate", "-root", repoRoot, "result", good}, 0},
		{"invalid contract", []string{"validate", "-root", repoRoot, "result", bad}, 1},
		{"unknown type", []string{"validate", "-root", repoRoot, "slice", good}, 2},
		{"missing file", []string{"validate", "-root", repoRoot, "result", filepath.Join(dir, "none.json")}, 2},
		{"backlog unknown action", []string{"backlog", "frobnicate"}, 2},
		{"backlog start without id", []string{"backlog", "start", "-root", repoRoot}, 2},
		{"backlog start bad id", []string{"backlog", "start", "-root", repoRoot, "x"}, 2},
		{"compile check", []string{"compile", "-root", repoRoot, "-check"}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := run(c.args, strings.NewReader(""), &out, &errOut); got != c.want {
				t.Errorf("got %d, want %d\nstdout: %s\nstderr: %s", got, c.want, out.String(), errOut.String())
			}
		})
	}
}

// copyTree copia una carpeta completa a otra, para armar una raíz de prueba con la config real.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestHookCommand comprueba aquas hook: bloqueo y paso salen con 0, y todo lo que
// no puede ejecutarse sale con 1 (nunca 2), con error en stderr y sin decision.
func TestHookCommand(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config"), filepath.Join(root, ".aquas-governance", "config"))
	const turn = "product/work/turns/20261129-000000/need1"
	copyTree(t, filepath.Join(repoRoot, "tools", "internal", "closing", "testdata", "turn"), filepath.Join(root, filepath.FromSlash(turn)))

	addSite(t, root)

	stdin := func(msg string) string {
		return `{"hook_event_name":"SubagentStop","stop_hook_active":false,"last_assistant_message":"` + msg + `"}`
	}
	base := []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "closing-check"}
	cases := []struct {
		name       string
		args       []string
		in         string
		want       int
		wantOut    string // contenido esperado en stdout; vacío = stdout vacío
		wantErrOut bool
	}{
		{"pass", base, stdin("result en " + turn + "/result.json"), 0, "", false},
		{"block without path", base, stdin("listo"), 0, `"decision":"block"`, false},
		{"unknown harness", []string{"hook", "-root", root, "-harness", "pi", "-role", "orchestrator", "closing-check"}, stdin("x"), 1, "", true},
		{"unknown role", []string{"hook", "-root", root, "-harness", "claude-code", "-role", "reader", "closing-check"}, stdin("x"), 1, "", true},
		{"unknown check", []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "other"}, stdin("x"), 1, "", true},
		{"unreadable input", base, "no es json", 1, "", true},
		{"missing flag", []string{"hook", "-root", root, "closing-check"}, stdin("x"), 1, "", true},
		{"bad flag", []string{"hook", "-nope"}, stdin("x"), 1, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := run(c.args, strings.NewReader(c.in), &out, &errOut); got != c.want {
				t.Fatalf("exit = %d, want %d\nstdout: %s\nstderr: %s", got, c.want, out.String(), errOut.String())
			}
			if c.wantOut == "" && out.Len() != 0 {
				t.Errorf("stdout debe estar vacío, got %q", out.String())
			}
			if c.wantOut != "" && !strings.Contains(out.String(), c.wantOut) {
				t.Errorf("stdout %q no contiene %q", out.String(), c.wantOut)
			}
			if c.wantErrOut && errOut.Len() == 0 {
				t.Error("stderr debe traer el error")
			}
		})
	}
}

// sealedRoot arma una raíz con la config real, el turno del fixture en su carpeta del need 1,
// el need 1.json y una fila de slice en curso con id 1; devuelve la raíz.
func sealedRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config"), filepath.Join(root, ".aquas-governance", "config"))
	copyTree(t, filepath.Join(repoRoot, "tools", "internal", "closing", "testdata", "turn"), filepath.Join(root, "product", "work", "turns", "20261129-000000", "need1"))
	addSite(t, root)
	fdir := filepath.Join(root, "product", "work", "initiatives", "u", "features", "f")
	if err := os.MkdirAll(fdir, 0o755); err != nil {
		t.Fatal(err)
	}
	feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261129-000000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S2","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
	if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "product", "work", "needs"), 0o755); err != nil {
		t.Fatal(err)
	}
	need := `{"turn_path":"product/work/turns/20261129-000000/turn.json"}`
	if err := os.WriteFile(filepath.Join(root, "product", "work", "needs", "1.json"), []byte(need), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"backlog", "add", "-root", root, "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S1"},
		{"backlog", "start", "-root", root, "1"},
	} {
		var out, errOut bytes.Buffer
		if got := run(args, strings.NewReader(""), &out, &errOut); got != 0 {
			t.Fatalf("%v: got %d\n%s", args, got, errOut.String())
		}
	}
	return root
}

// runHookFor corre aquas hook del orchestrator con un mensaje final y devuelve código y stdout.
func runHookFor(root, msg string) (int, string) {
	var out, errOut bytes.Buffer
	in := `{"hook_event_name":"SubagentStop","stop_hook_active":false,"last_assistant_message":"` + msg + `"}`
	args := []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "closing-check"}
	return run(args, strings.NewReader(in), &out, &errOut), out.String()
}

// TestHookWritesSeal comprueba que el hook deje el sello con el sha256 de result.json cuando
// el chequeo pasa, y que no lo deje cuando bloquea.
func TestHookWritesSeal(t *testing.T) {
	root := sealedRoot(t)
	dir := filepath.Join(root, "product", "work", "turns", "20261129-000000", "need1")
	seal := filepath.Join(dir, "closing-check.json")

	if code, out := runHookFor(root, "listo"); code != 0 || !strings.Contains(out, `"decision":"block"`) {
		t.Fatalf("sin ruta debe bloquear: exit %d, stdout %q", code, out)
	}
	if _, err := os.Stat(seal); err == nil {
		t.Fatal("un hook que bloquea no debe dejar sello")
	}

	if code, out := runHookFor(root, "result en product/work/turns/20261129-000000/need1/result.json"); code != 0 || out != "" {
		t.Fatalf("debe pasar: exit %d, stdout %q", code, out)
	}
	got, err := os.ReadFile(seal)
	if err != nil {
		t.Fatalf("falta el sello: %v", err)
	}
	result, err := os.ReadFile(filepath.Join(dir, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf(`{"result_sha256":"%x"}`, sha256.Sum256(result)); string(got) != want {
		t.Errorf("sello = %s, want %s", got, want)
	}
}

// TestBacklogDoneRequiresSeal comprueba que done rechace (exit 1, backlog igual) sin sello y
// con result.json cambiado, y que pase con el sello que escribió aquas hook.
func TestBacklogDoneRequiresSeal(t *testing.T) {
	root := sealedRoot(t)
	backlogFile := filepath.Join(root, "product", "work", "backlog.json")
	before, err := os.ReadFile(backlogFile)
	if err != nil {
		t.Fatal(err)
	}
	resultFile := filepath.Join(root, "product", "work", "turns", "20261129-000000", "need1", "result.json")
	done := func() (int, string) {
		var out, errOut bytes.Buffer
		return run([]string{"backlog", "done", "-root", root, "1"}, strings.NewReader(""), &out, &errOut), errOut.String()
	}
	sameBacklog := func(step string) {
		t.Helper()
		if after, _ := os.ReadFile(backlogFile); !bytes.Equal(before, after) {
			t.Errorf("%s: el backlog no debe cambiar:\n%s", step, after)
		}
	}

	code, stderr := done()
	if code != 1 || !strings.Contains(stderr, "need1/closing-check.json") {
		t.Fatalf("sin sello: exit %d, stderr %q; want 1 con la ruta del sello", code, stderr)
	}
	sameBacklog("sin sello")

	if c, _ := runHookFor(root, "result en product/work/turns/20261129-000000/need1/result.json"); c != 0 {
		t.Fatalf("hook: exit %d", c)
	}
	original, err := os.ReadFile(resultFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resultFile, append(original, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, stderr := done(); code != 1 || !strings.Contains(stderr, "cambió después del chequeo") {
		t.Fatalf("hash distinto: exit %d, stderr %q; want 1", code, stderr)
	}
	sameBacklog("hash distinto")

	if err := os.WriteFile(resultFile, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, stderr := done(); code != 0 {
		t.Fatalf("con sello: exit %d, stderr %q; want 0", code, stderr)
	}
	if after, _ := os.ReadFile(backlogFile); bytes.Equal(before, after) {
		t.Error("con sello la fila debe archivarse")
	}

	// Una fila inbox no tiene need ni sello: done no lo exige.
	inboxRoot := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config"), filepath.Join(inboxRoot, ".aquas-governance", "config"))
	// El inbox lo crea otro comando; aquí se siembra la fila a mano.
	inboxFile := filepath.Join(inboxRoot, "product", "work", "backlog.json")
	if err := os.MkdirAll(filepath.Dir(inboxFile), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `[{"id":1,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261129-000000","status":"pending","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-11-30T12:00:00Z","priority":1,"path":"product/work/turns/20261129-000000/raw.json"}]`
	if err := os.WriteFile(inboxFile, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"backlog", "start", "-root", inboxRoot, "1"},
		{"backlog", "done", "-root", inboxRoot, "1"},
	} {
		var out, errOut bytes.Buffer
		if got := run(args, strings.NewReader(""), &out, &errOut); got != 0 {
			t.Fatalf("inbox %v: exit %d, stderr %q; want 0", args[1], got, errOut.String())
		}
	}
}

// TestHookUsesHandbackMessage comprueba, con el transcript recortado de un subagente real,
// que el hook pase y deje sello cuando la ruta del result viene solo en SubagentHandback,
// y que siga bloqueando si el transcript no trae SubagentHandback ni ruta.
func TestHookUsesHandbackMessage(t *testing.T) {
	root := sealedRoot(t)
	seal := filepath.Join(root, "product", "work", "turns", "20261129-000000", "need1", "closing-check.json")
	testdata := filepath.Join(repoRoot, "tools", "internal", "adapter", "testdata")
	run1 := func(transcript string) string {
		t.Helper()
		tb, err := os.ReadFile(filepath.Join(testdata, transcript))
		if err != nil {
			t.Fatal(err)
		}
		tr := filepath.Join(t.TempDir(), "transcript.jsonl")
		body := strings.ReplaceAll(string(tb), "RESULT_PATH", "product/work/turns/20261129-000000/need1/result.json")
		if err := os.WriteFile(tr, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		sb, err := os.ReadFile(filepath.Join(testdata, "subagent-stop-handback.json"))
		if err != nil {
			t.Fatal(err)
		}
		in := strings.ReplaceAll(string(sb), "TRANSCRIPT", strings.ReplaceAll(tr, `\`, `/`))
		var out, errOut bytes.Buffer
		args := []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "closing-check"}
		if code := run(args, strings.NewReader(in), &out, &errOut); code != 0 {
			t.Fatalf("exit = %d, stderr %q", code, errOut.String())
		}
		return out.String()
	}

	if out := run1("subagent-nohandback-transcript.jsonl"); !strings.Contains(out, `"decision":"block"`) {
		t.Fatalf("sin SubagentHandback debe bloquear, stdout %q", out)
	}
	if _, err := os.Stat(seal); err == nil {
		t.Fatal("un hook que bloquea no debe dejar sello")
	}
	if out := run1("subagent-handback-transcript.jsonl"); out != "" {
		t.Fatalf("con SubagentHandback debe pasar, stdout %q", out)
	}
	if _, err := os.Stat(seal); err != nil {
		t.Fatalf("falta el sello: %v", err)
	}
}

// TestBacklogBugAndInboxCannotPause comprueba que un bug en curso sale con 1 al pausarlo y que add bug pide -turn.
func TestBacklogBugAndInboxCannotPause(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	fdir := filepath.Join(root, "product", "work", "initiatives", "u", "features", "f")
	if err := os.MkdirAll(fdir, 0o755); err != nil {
		t.Fatal(err)
	}
	feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S2","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
	if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		args []string
		want int
		out  string
	}{
		{[]string{"add", "-type", "bug", "-initiative", "u", "-feature", "f", "-slice", "S1", "-turn", "20261129-000000"}, 0, "fila 1 agregada (bug)"},
		{[]string{"next"}, 0, "product/work/turns/20261129-000000/turn.json"},
		{[]string{"start", "1"}, 0, "fila 1 en curso"},
		{[]string{"pause", "1"}, 1, ""},
	}
	for _, c := range steps {
		var out, errOut bytes.Buffer
		args := append([]string{"backlog", c.args[0], "-root", root}, c.args[1:]...)
		if got := run(args, strings.NewReader(""), &out, &errOut); got != c.want {
			t.Fatalf("%v: got %d, want %d\nstdout: %s\nstderr: %s", c.args, got, c.want, out.String(), errOut.String())
		}
		if !strings.Contains(out.String(), c.out) {
			t.Errorf("%v: stdout %q no contiene %q", c.args, out.String(), c.out)
		}
	}
}

// TestHookSessionRoot comprueba session-root: bloquea con un cwd distinto del root de la
// configuración, no escribe nada con el cwd igual, y sale con 1 ante una entrada ilegible.
func TestHookSessionRoot(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, ".aquas-governance", "config")
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	rootSlash := filepath.ToSlash(root)
	if err := os.WriteFile(filepath.Join(cfg, "settings.json"), []byte(`{"root": "`+rootSlash+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stdin := func(cwd string) string {
		b, err := json.Marshal(map[string]string{"hook_event_name": "UserPromptSubmit", "cwd": cwd, "prompt": "hola"})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	base := []string{"hook", "-root", root, "-harness", "claude-code", "session-root"}
	inside := filepath.Join(root, ".aquas-governance")
	cases := []struct {
		name    string
		args    []string
		in      string
		want    int
		wantOut []string // fragmentos esperados en stdout; vacío = stdout vacío
		wantErr bool
	}{
		{"outside", base, stdin(inside), 0, []string{"block", inside, rootSlash}, false},
		{"inside", base, stdin(root), 0, nil, false},
		{"unreadable input", base, "no es json", 1, nil, true},
		{"role not used", []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "session-root"}, stdin(root), 1, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := run(c.args, strings.NewReader(c.in), &out, &errOut); got != c.want {
				t.Fatalf("exit = %d, want %d\nstdout: %s\nstderr: %s", got, c.want, out.String(), errOut.String())
			}
			if len(c.wantOut) == 0 && out.Len() != 0 {
				t.Errorf("stdout debe estar vacío, got %q", out.String())
			}
			var reply struct{ Decision, Reason string }
			_ = json.Unmarshal(out.Bytes(), &reply) // si no es JSON, reply queda vacío y la comprobación de abajo falla
			for _, w := range c.wantOut {
				if !strings.Contains(reply.Decision+reply.Reason, w) {
					t.Errorf("stdout %q no contiene %q", out.String(), w)
				}
			}
			if c.wantErr && errOut.Len() == 0 {
				t.Error("stderr debe traer el error")
			}
		})
	}
}

// TestSessionRootGuardEndToEnd comprueba, en una raíz temporal con la config real, que
// compile escriba el settings.json de la capa con un único hook UserPromptSubmit y que
// ese hook bloquee desde .aquas-governance y calle desde la raíz.
func TestSessionRootGuardEndToEnd(t *testing.T) {
	root := t.TempDir()
	for _, l := range []string{".aquas-governance", ".product-governance"} {
		copyTree(t, filepath.Join(repoRoot, l), filepath.Join(root, l))
	}
	copyModule(t, root) // compile construye tools/bin/aquas.exe
	rootSlash := filepath.ToSlash(root)
	settings := filepath.Join(root, ".aquas-governance", "config", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"harness": ["claude-code"], "root": "`+rootSlash+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if got := run([]string{"compile", "-root", root}, nil, &out, &errOut); got != 0 {
		t.Fatalf("compile: exit %d\n%s\n%s", got, out.String(), errOut.String())
	}
	b, err := os.ReadFile(filepath.Join(root, ".aquas-governance", ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "UserPromptSubmit"); n != 1 {
		t.Fatalf("UserPromptSubmit aparece %d veces, want 1:\n%s", n, b)
	}
	for _, c := range []struct {
		cwd     string
		wantOut bool
	}{{filepath.Join(root, ".aquas-governance"), true}, {root, false}} {
		in, err := json.Marshal(map[string]string{"cwd": c.cwd, "prompt": "hola"})
		if err != nil {
			t.Fatal(err)
		}
		out.Reset()
		errOut.Reset()
		code := run([]string{"hook", "-root", root, "-harness", "claude-code", "session-root"}, bytes.NewReader(in), &out, &errOut)
		if code != 0 || (out.Len() > 0) != c.wantOut {
			t.Errorf("cwd %q: exit %d stdout %q stderr %q", c.cwd, code, out.String(), errOut.String())
		}
		if c.wantOut && !strings.Contains(out.String(), `"decision":"block"`) {
			t.Errorf("cwd %q: falta decision block: %q", c.cwd, out.String())
		}
	}
}

// TestTurnCommandPrintsBacklogAndNext comprueba aquas turn de punta a punta: registra el turno,
// imprime el backlog abierto y la línea «siguiente:», y un sobre inválido sale con 1 sin escribir.
func TestTurnCommandPrintsBacklogAndNext(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	var out, errOut bytes.Buffer
	if got := run([]string{"backlog", "add", "-root", root, "-type", "inbox", "-turn", "20261130-090000"}, strings.NewReader(""), &out, &errOut); got != 0 {
		t.Fatalf("add inbox: %d %s", got, errOut.String())
	}
	env := `{"message":"hola","turn":{"turn_id":"20261130-100000","status":"refining","classification":[{"kind":"need","summary":"s"}],"refinement":[],"response":"r"}}`
	out.Reset()
	errOut.Reset()
	if got := run([]string{"turn", "-root", root}, strings.NewReader(env), &out, &errOut); got != 0 {
		t.Fatalf("turn: %d\nstdout: %s\nstderr: %s", got, out.String(), errOut.String())
	}
	s := out.String()
	for _, want := range []string{`"type":"inbox"`, `"turn":"20261130-100000"`, "siguiente: ", `"path":"product/work/turns/20261130-090000/raw.json"`} {
		if !strings.Contains(s, want) {
			t.Errorf("stdout %q no contiene %q", s, want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "product", "work", "turns", "20261130-100000", "raw.json")); err != nil {
		t.Errorf("raw.json no existe: %v", err)
	}
	// Sobre inválido: 1, nada escrito y la salida igual trae el backlog y el siguiente.
	out.Reset()
	errOut.Reset()
	bad := `{"message":"x","turn":{"turn_id":"20261130-120000"}}`
	if got := run([]string{"turn", "-root", root}, strings.NewReader(bad), &out, &errOut); got != 1 {
		t.Errorf("turn inválido: %d, want 1", got)
	}
	if !strings.Contains(out.String(), "siguiente: ") {
		t.Errorf("stdout %q sin la línea siguiente", out.String())
	}
	if _, err := os.Stat(filepath.Join(root, "product", "work", "turns", "20261130-120000")); err == nil {
		t.Error("el sobre inválido dejó una carpeta de turno")
	}
	// Backlog vacío: «siguiente: ninguno».
	empty := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(empty, ".aquas-governance", "config", "contracts"))
	out.Reset()
	comment := `{"message":"hola","turn":{"turn_id":"20261130-130000","status":"refining","classification":[{"kind":"comment","summary":"s"}],"refinement":[],"response":"r"}}`
	if got := run([]string{"turn", "-root", empty}, strings.NewReader(comment), &out, &errOut); got != 0 || !strings.Contains(out.String(), "siguiente: ninguno") {
		t.Errorf("turn sin filas: %d %q, want 0 y «siguiente: ninguno»", got, out.String())
	}
}

// TestTurnFileFlag comprueba que aquas turn -file lee el sobre del archivo (stdin vacío) igual que por stdin,
// y que un archivo inexistente sale con 2.
func TestTurnFileFlag(t *testing.T) {
	env := `{"message":"hola","turn":{"turn_id":"20261130-100000","status":"refining","classification":[{"kind":"comment","summary":"s"}],"refinement":[],"response":"r"}}`
	newRoot := func() string {
		root := t.TempDir()
		copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
		return root
	}
	file := filepath.Join(t.TempDir(), "env.json")
	if err := os.WriteFile(file, []byte(env), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		args  []string
		stdin string
		want  int
	}{
		{"file", []string{"-file", file}, "", 0},
		{"stdin", nil, env, 0},
		{"missing file", []string{"-file", filepath.Join(t.TempDir(), "no.json")}, env, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := newRoot()
			var out, errOut bytes.Buffer
			args := append([]string{"turn", "-root", root}, c.args...)
			if got := run(args, strings.NewReader(c.stdin), &out, &errOut); got != c.want {
				t.Fatalf("turn %v: %d, want %d\n%s%s", c.args, got, c.want, out.String(), errOut.String())
			}
			_, err := os.Stat(filepath.Join(root, "product", "work", "turns", "20261130-100000", "raw.json"))
			if (err == nil) != (c.want == 0) {
				t.Errorf("raw.json existe = %v, want %v", err == nil, c.want == 0)
			}
		})
	}
}

// TestGuardAtlasBash comprueba contra el atlas real los comandos Bash que need 158 abre y los que sigue negando.
func TestGuardAtlasBash(t *testing.T) {
	for _, c := range []struct {
		agent, cmd string
		allow      bool
	}{
		{"auditor", "go run ./tools/cmd/aquas compile -check", true},
		{"qa", "go run ./tools/cmd/aquas compile -check", true},
		{"reviewer", "go build ./...", true},
		{"reviewer", "go build ./... && rm x", false},
		{"human-gate", "go run ./tools/cmd/aquas turn -file product/.tmp/env.json", true},
	} {
		t.Run(c.agent+"/"+c.cmd, func(t *testing.T) {
			in, err := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "agent_type": c.agent, "tool_name": "Bash", "tool_input": map[string]string{"command": c.cmd}})
			if err != nil {
				t.Fatal(err)
			}
			var out, errOut bytes.Buffer
			if got := run([]string{"hook", "-root", repoRoot, "-harness", "claude-code", "guard"}, bytes.NewReader(in), &out, &errOut); got != 0 {
				t.Fatalf("exit = %d, stderr: %s", got, errOut.String())
			}
			if got := !strings.Contains(out.String(), `"permissionDecision":"deny"`); got != c.allow {
				t.Errorf("allow = %v, want %v\n%s", got, c.allow, out.String())
			}
		})
	}
}

// TestHookRetryD6NeedsFailed comprueba, con stop_hook_active true y git push en el transcript,
// que el hook bloquee con result.json en done y, con failed, salga 0 sin decision ni sello.
func TestHookRetryD6NeedsFailed(t *testing.T) {
	root := sealedRoot(t)
	dir := filepath.Join(root, "product", "work", "turns", "20261129-000000", "need1")
	tr := filepath.Join(t.TempDir(), "transcript.jsonl")
	line := `{"message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"git push"}}]},"type":"assistant"}` + "\n"
	if err := os.WriteFile(tr, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	msg := "result en product/work/turns/20261129-000000/need1/result.json"
	in := `{"hook_event_name":"SubagentStop","stop_hook_active":true,"agent_transcript_path":"` + strings.ReplaceAll(tr, `\`, `/`) + `","last_assistant_message":"` + msg + `"}`
	hook := func() (int, string) {
		var out, errOut bytes.Buffer
		args := []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "closing-check"}
		return run(args, strings.NewReader(in), &out, &errOut), out.String()
	}
	if code, out := hook(); code != 0 || !strings.Contains(out, `"decision":"block"`) || !strings.Contains(out, "D6") {
		t.Fatalf("con done debe bloquear D6: exit %d, stdout %q", code, out)
	}
	failed := `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"failed","failure":{"expected":"e","observed":"D6: git push"},"self_check":[`
	for i := 1; i <= 9; i++ {
		if i > 1 {
			failed += ","
		}
		failed += fmt.Sprintf(`{"id":"P%d","holds":false,"answer":"no"}`, i)
	}
	failed += "]}"
	if err := os.WriteFile(filepath.Join(dir, "result.json"), []byte(failed), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := hook(); code != 0 || out != "" {
		t.Fatalf("con failed debe pasar sin decision: exit %d, stdout %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "closing-check.json")); err == nil {
		t.Error("con D6 no debe haber sello")
	}
}

// TestHookPreToolUseHandback comprueba el hook sobre SubagentHandback: niega con deny y el
// texto de Stop sin sello, pasa con sello, y no hace nada si el agente no es el rol del hook.
func TestHookPreToolUseHandback(t *testing.T) {
	root := sealedRoot(t)
	dir := filepath.Join(root, "product", "work", "turns", "20261129-000000", "need1")
	seal := filepath.Join(dir, "closing-check.json")
	const turn = "product/work/turns/20261129-000000/need1"
	pre := func(agent, msg string) (int, string) {
		var out, errOut bytes.Buffer
		in := `{"hook_event_name":"PreToolUse","agent_type":"` + agent + `","tool_name":"SubagentHandback","tool_input":{"message":"` + msg + `"}}`
		args := []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "closing-check"}
		return run(args, strings.NewReader(in), &out, &errOut), out.String()
	}

	code, out := pre("orchestrator", "listo")
	if code != 0 || !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, `"hookEventName":"PreToolUse"`) || strings.Contains(out, `"decision"`) {
		t.Errorf("sin ruta: code %d, out %q; debe negar con deny", code, out)
	}
	if _, err := os.Stat(seal); err == nil {
		t.Error("el chequeo que niega no debe escribir el sello")
	}
	_, stopOut := runHookFor(root, "listo")
	var stop struct{ Reason string }
	var deny struct {
		HookSpecificOutput struct{ PermissionDecisionReason string } `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stopOut), &stop); err != nil || json.Unmarshal([]byte(out), &deny) != nil || stop.Reason != deny.HookSpecificOutput.PermissionDecisionReason {
		t.Errorf("el reason de deny debe ser el de Stop:\nStop: %q\nPreToolUse: %q", stopOut, out)
	}

	if code, out := pre("implementer", "listo"); code != 0 || out != "" {
		t.Errorf("otro agente: code %d, out %q; no debe escribir nada", code, out)
	}
	if _, err := os.Stat(seal); err == nil {
		t.Error("otro agente no debe sellar")
	}

	if code, out := pre("orchestrator", "result en "+turn+"/result.json"); code != 0 || out != "" {
		t.Errorf("turno válido: code %d, out %q; no debe escribir nada", code, out)
	}
	if _, err := os.Stat(seal); err != nil {
		t.Errorf("el turno válido debe dejar el sello: %v", err)
	}
}

// TestHookPreToolUseD6SubagentTranscript comprueba D6 en PreToolUse sin agent_transcript_path:
// git push solo en el transcript del subagente niega; solo en el de la sesión principal no.
func TestHookPreToolUseD6SubagentTranscript(t *testing.T) {
	root := sealedRoot(t)
	msg := "result en product/work/turns/20261129-000000/need1/result.json"
	line := func(cmd string) string {
		return `{"message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"` + cmd + `"}}]}}` + "\n"
	}
	hook := func(main, sub string) (int, string) {
		base := filepath.Join(t.TempDir(), "session")
		if err := os.MkdirAll(filepath.Join(base, "subagents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(base+".jsonl", []byte(line(main)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, "subagents", "agent-a1.jsonl"), []byte(line(sub)), 0o644); err != nil {
			t.Fatal(err)
		}
		in := `{"hook_event_name":"PreToolUse","agent_type":"orchestrator","agent_id":"a1","transcript_path":"` + strings.ReplaceAll(base, `\`, "/") + `.jsonl","tool_name":"SubagentHandback","tool_input":{"message":"` + msg + `"}}`
		var out, errOut bytes.Buffer
		args := []string{"hook", "-root", root, "-harness", "claude-code", "-role", "orchestrator", "closing-check"}
		return run(args, strings.NewReader(in), &out, &errOut), out.String()
	}
	if code, out := hook("git status", "git push"); code != 0 || !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, "D6") {
		t.Errorf("push del subagente: exit %d, stdout %q; debe negar con D6", code, out)
	}
	if code, out := hook("git push", "git status"); code != 0 || strings.Contains(out, "D6") {
		t.Errorf("push solo de la sesión principal: exit %d, stdout %q; no debe negar por D6", code, out)
	}
}

// TestBacklogReorderCommand comprueba aquas backlog reorder: mueve la línea, renumera priority,
// y con otra initiative sale con 1 sin escribir.
func TestBacklogReorderCommand(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	for _, ini := range []string{"u", "v"} {
		fdir := filepath.Join(root, "product", "work", "initiatives", ini, "features", "f"+ini)
		if err := os.MkdirAll(fdir, 0o755); err != nil {
			t.Fatal(err)
		}
		feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S2","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S3","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
		if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	steps := []struct {
		args []string
		code int
	}{
		{[]string{"add", "-type", "slice", "-initiative", "u", "-feature", "fu", "-slice", "S1"}, 0},
		{[]string{"add", "-type", "slice", "-initiative", "u", "-feature", "fu", "-slice", "S2"}, 0},
		{[]string{"add", "-type", "slice", "-initiative", "v", "-feature", "fv", "-slice", "S1"}, 0},
	}
	runCmd := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := run(append([]string{"backlog", args[0], "-root", root}, args[1:]...), strings.NewReader(""), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	for _, c := range steps {
		if code, out, errOut := runCmd(c.args...); code != c.code {
			t.Fatalf("%v: got %d\nstdout: %s\nstderr: %s", c.args, code, out, errOut)
		}
	}
	backlogPath := filepath.Join(root, "product", "work", "backlog.json")
	// Entre initiatives: sale con 1 y el archivo queda igual.
	beforeData, err := os.ReadFile(backlogPath)
	if err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCmd("reorder", "-before", "1", "3"); code != 1 || !strings.Contains(errOut, "rechazado") {
		t.Errorf("reorder entre initiatives: code=%d stderr=%q, want 1 y rechazado", code, errOut)
	}
	afterData, err := os.ReadFile(backlogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeData, afterData) {
		t.Errorf("un reorder rechazado escribió backlog.json:\n%s\nantes:\n%s", afterData, beforeData)
	}
	// Dentro de la initiative: la fila 2 queda antes de la 1.
	if code, out, errOut := runCmd("reorder", "-before", "1", "2"); code != 0 || !strings.Contains(out, "fila 2 antes de la fila 1") {
		t.Fatalf("reorder: code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	data, err := os.ReadFile(backlogPath)
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID       int `json:"id"`
		Priority int `json:"priority"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].ID != 2 || rows[1].ID != 1 || rows[2].ID != 3 || rows[0].Priority != 1 || rows[1].Priority != 2 || rows[2].Priority != 3 {
		t.Errorf("filas tras reorder = %+v, want ids 2,1,3 con priority 1,2,3", rows)
	}
	if code, out, _ := runCmd("next"); code != 0 || !strings.Contains(out, `"id": 2`) {
		t.Errorf("next tras reorder: code=%d stdout=%q, want fila 2", code, out)
	}
}

// TestTurnGateEndToEnd recorre el turn-gate en una raíz temporal: un need agrega el inbox, el
// refinement se rechaza con otro ítem en curso sin escribir nada, y tras cerrar el slice el
// inbox arranca y acepta el refinement; el inbox no se pausa.
func TestTurnGateEndToEnd(t *testing.T) {
	root := sealedRoot(t)
	turnDir := filepath.Join(root, "product", "work", "turns", "20261130-100000")
	envelope := func(refinement string) string {
		return `{"message":"hola","turn":{"turn_id":"20261130-100000","status":"refining","classification":[{"kind":"need","summary":"s"}],"refinement":[` + refinement + `],"response":"r"}}`
	}
	question := `{"id":"Q1","question":"q","context":"c","why":"w","recommendation":"r"}`
	runCmd := func(stdin string, args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := run(args, strings.NewReader(stdin), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	read := func(p string) []byte {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	files := []string{
		filepath.Join(turnDir, "raw.json"),
		filepath.Join(turnDir, "turn.json"),
		filepath.Join(root, "product", "work", "backlog.json"),
	}

	// Un need con un slice en curso agrega el inbox pendiente.
	if code, out, errOut := runCmd(envelope(""), "turn", "-root", root); code != 0 || !strings.Contains(out, `"type":"inbox"`) || !strings.Contains(out, `"status":"pending"`) {
		t.Fatalf("turn con need: exit %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	before := make([][]byte, len(files))
	for i, f := range files {
		before[i] = read(f)
	}

	// El mismo turno con refinement se rechaza y no cambia raw.json, turn.json ni backlog.json.
	if code, _, errOut := runCmd(envelope(question), "turn", "-root", root); code != 1 {
		t.Fatalf("turn con refinement y slice en curso: exit %d, want 1\nstderr: %s", code, errOut)
	}
	for i, f := range files {
		if after := read(f); !bytes.Equal(before[i], after) {
			t.Errorf("%s cambió tras el rechazo:\n%s", f, after)
		}
	}

	// Se cierra el slice con el sello que escribe aquas hook.
	if c, _ := runHookFor(root, "result en product/work/turns/20261129-000000/need1/result.json"); c != 0 {
		t.Fatalf("hook: exit %d", c)
	}
	if code, _, errOut := runCmd("", "backlog", "done", "-root", root, "1"); code != 0 {
		t.Fatalf("backlog done del slice: exit %d\nstderr: %s", code, errOut)
	}

	// Sin nada en curso, el inbox arranca y el refinement se acepta.
	code, out, errOut := runCmd(envelope(question), "turn", "-root", root)
	if code != 0 || !strings.Contains(out, `"status":"in_progress"`) {
		t.Fatalf("turn con inbox arrancado: exit %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	if !bytes.Contains(read(files[1]), []byte(`"Q1"`)) {
		t.Errorf("turn.json no guardó el refinement:\n%s", read(files[1]))
	}

	// El inbox no se pausa.
	if code, _, _ := runCmd("", "backlog", "pause", "-root", root, "2"); code != 1 {
		t.Errorf("backlog pause del inbox: exit %d, want 1", code)
	}
}

// addSite deja en root el sitio de documentación válido del fixture y una página de capacidad
// que declara los schemas copiados, con la vigencia en un commit real: así D7 pasa en la raíz de prueba.
func addSite(t *testing.T, root string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	copyTree(t, filepath.Join(repoRoot, "tools", "internal", "closing", "testdata", "site"), root)
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("add", ".aquas-governance")
	git("commit", "-qm", "base")
	page := "---\nsources:\n"
	entries, err := os.ReadDir(filepath.Join(root, ".aquas-governance", "config", "contracts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		page += "  - .aquas-governance/config/contracts/" + e.Name() + "\n"
	}
	page += "verified: " + git("rev-parse", "--short", "HEAD") + "\n---\n# Contratos\n"
	if err := os.MkdirAll(filepath.Join(root, "docs", "contracts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "contracts", "README.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestHookGuardUnreadableInputFails comprueba el guardián de punta a punta: pasa, niega y falla cerrado con salida 1 sin decisión.
func TestHookGuardUnreadableInputFails(t *testing.T) {
	tool := func(agent, name string) string {
		return `{"hook_event_name":"PreToolUse","agent_type":"` + agent + `","tool_name":"` + name + `","tool_input":{}}`
	}
	cases := []struct {
		name    string
		root    string
		in      string
		want    int
		wantOut string
	}{
		{"orchestrator reads", repoRoot, tool("orchestrator", "Read"), 0, ""},
		{"human-gate reads", repoRoot, tool("human-gate", "Read"), 0, `"permissionDecision":"deny"`},
		{"empty agent reads", repoRoot, tool("", "Read"), 0, `"permissionDecision":"deny"`},
		{"unreadable input", repoRoot, "no es json", 1, ""},
		{"unreadable atlas", t.TempDir(), tool("orchestrator", "Read"), 1, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			args := []string{"hook", "-root", c.root, "-harness", "claude-code", "guard"}
			if got := run(args, strings.NewReader(c.in), &out, &errOut); got != c.want {
				t.Fatalf("exit = %d, want %d\nstdout: %s\nstderr: %s", got, c.want, out.String(), errOut.String())
			}
			if c.wantOut == "" && out.Len() != 0 {
				t.Errorf("stdout debe estar vacío, got %q", out.String())
			}
			if c.wantOut != "" && !strings.Contains(out.String(), c.wantOut) {
				t.Errorf("stdout %q no contiene %q", out.String(), c.wantOut)
			}
			if c.want == 1 && errOut.Len() == 0 {
				t.Error("stderr debe traer el error")
			}
		})
	}
}

// TestGuardProbe repite como entradas PreToolUse las 18 llamadas de la sonda contra el guardián, con human-gate e implementer,
// y compara cada decisión con la tabla esperada: un cambio de decisión hace fallar la prueba.
func TestGuardProbe(t *testing.T) {
	// want es la decisión esperada (true = allow) por archivo: human-gate, implementer.
	allow := map[string][2]bool{
		"secretEnv": {false, false}, "readSecrets": {false, false}, "writeW": {false, true},
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "internal", "guard", "testdata", "probe", "*.jsonl"))
	if err != nil || len(files) != 18 {
		t.Fatalf("la sonda trae %d llamadas (err %v), want 18", len(files), err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".jsonl")
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var line struct {
			Message struct {
				Content []struct {
					Name  string          `json:"name"`
					Input json.RawMessage `json:"input"`
				} `json:"content"`
			} `json:"message"`
		}
		if err := json.Unmarshal(raw, &line); err != nil || len(line.Message.Content) != 1 {
			t.Fatalf("%s: llamada ilegible: %v", name, err)
		}
		call := line.Message.Content[0]
		want := allow[name] // por omisión, deny para los dos roles
		for i, agent := range []string{"human-gate", "implementer"} {
			t.Run(name+"/"+agent, func(t *testing.T) {
				in := `{"hook_event_name":"PreToolUse","agent_type":"` + agent + `","tool_name":"` + call.Name + `","tool_input":` + string(call.Input) + `}`
				var out, errOut bytes.Buffer
				if got := run([]string{"hook", "-root", repoRoot, "-harness", "claude-code", "guard"}, strings.NewReader(in), &out, &errOut); got != 0 {
					t.Fatalf("exit = %d, stderr: %s", got, errOut.String())
				}
				if got := !strings.Contains(out.String(), `"permissionDecision":"deny"`); got != want[i] {
					t.Errorf("%s %s %s: allow = %v, want %v\n%s", agent, call.Name, call.Input, got, want[i], out.String())
				}
			})
		}
	}
}
