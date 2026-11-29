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
		if got := run(args, &out, &errOut); got != c.want {
			t.Fatalf("%s: got %d, want %d\nstdout: %s\nstderr: %s", c.name, got, c.want, out.String(), errOut.String())
		}
		if c.out != "" && !strings.Contains(out.String(), c.out) {
			t.Errorf("%s: stdout %q no contiene %q", c.name, out.String(), c.out)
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
			if got := run(c.args, &out, &errOut); got != c.want {
				t.Errorf("got %d, want %d\nstdout: %s\nstderr: %s", got, c.want, out.String(), errOut.String())
			}
		})
	}
}
