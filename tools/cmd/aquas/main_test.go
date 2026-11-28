package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// repoRoot es la raíz del repositorio vista desde tools/cmd/aquas.
var repoRoot = filepath.Join("..", "..", "..")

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
