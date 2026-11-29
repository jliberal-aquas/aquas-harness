package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot es la raíz del repositorio vista desde tools/cmd/aquas.
var repoRoot = filepath.Join("..", "..", "..")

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
	feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
	if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		name string
		args []string
		want int
		out  string
	}{
		{"add certification", []string{"add", "-type", "certification", "-initiative", "u", "-feature", "f", "-priority", "1", "-path", "p"}, 1, ""},
		{"add slice", []string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S1", "-priority", "1", "-path", "p"}, 0, "fila 1 agregada (slice)"},
		{"add slice 2", []string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S2", "-priority", "1", "-path", "p"}, 0, "fila 2 agregada (slice)"},
		{"next", []string{"next"}, 0, `"id": 1`},
		{"start out of order", []string{"start", "2"}, 1, ""},
		{"start", []string{"start", "1"}, 0, "fila 1 en curso"},
		{"start busy", []string{"start", "2"}, 1, ""},
		{"pause without reason", []string{"pause", "1"}, 1, ""},
		{"pause", []string{"pause", "-reason", "bug 3", "1"}, 0, "fila 1 en pausa: bug 3"},
		{"cancel", []string{"cancel", "2"}, 0, "fila 2 cancelada y archivada"},
		{"resume", []string{"start", "1"}, 0, "fila 1 en curso"},
		{"done", []string{"done", "1"}, 0, "fila 3 agregada (certification de f)"},
		{"next certification", []string{"next"}, 0, `"type": "certification"`},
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

// TestBacklogCommandCancelCreatesCertification comprueba que done del S1 y cancel del S2
// dejan una certification pendiente con los paths de la feature.
func TestBacklogCommandCancelCreatesCertification(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, ".aquas-governance", "config", "contracts"), filepath.Join(root, ".aquas-governance", "config", "contracts"))
	fdir := filepath.Join(root, "product", "work", "initiatives", "u", "features", "f")
	if err := os.MkdirAll(fdir, 0o755); err != nil {
		t.Fatal(err)
	}
	feat := `{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}`
	if err := os.WriteFile(filepath.Join(fdir, "feature.json"), []byte(feat), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		args []string
		out  string
	}{
		{[]string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S1", "-priority", "1", "-path", "p"}, "fila 1 agregada"},
		{[]string{"add", "-type", "slice", "-initiative", "u", "-feature", "f", "-slice", "S2", "-priority", "1", "-path", "p"}, "fila 2 agregada"},
		{[]string{"start", "1"}, "fila 1 en curso"},
		{[]string{"done", "1"}, "fila 1 terminada y archivada"},
		{[]string{"cancel", "2"}, "fila 3 agregada (certification de f)"},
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
	}
	data, err := os.ReadFile(filepath.Join(root, "product", "work", "backlog.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"type": "certification"`, `"status": "pending"`, "product/work/initiatives/u/features/f/feature.json"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("backlog.json no contiene %q:\n%s", want, data)
		}
	}
}

// TestRunExitCodes comprueba el despacho de subcomandos y sus códigos de salida
// con los schemas reales del canon.
func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(good, []byte(`{"role":"qa","status":"done","evidence":[{"criterion_id":"AC1","command":"go test","output":"ok"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte(`{"role":"qa","status":"done"}`), 0o644); err != nil {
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
	const turn = "product/work/turns/20261129-000000"
	copyTree(t, filepath.Join(repoRoot, "tools", "internal", "closing", "testdata", "turn"), filepath.Join(root, filepath.FromSlash(turn)))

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
