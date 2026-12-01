package session

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestCheckRoot comprueba que la misma ruta no dé problemas, también con «\» u otras
// mayúsculas en Windows, y que una subcarpeta dé un problema con el cwd y la raíz.
func TestCheckRoot(t *testing.T) {
	root := filepath.ToSlash(filepath.Join(t.TempDir(), "Repo"))
	cases := []struct {
		name, cwd string
		windows   bool // solo aplica en Windows
		wantBad   bool
	}{
		{"same", root, false, false},
		{"trailing separator", root + "/", false, false},
		{"backslashes", strings.ReplaceAll(root, "/", `\`), true, false},
		{"other case", strings.ToUpper(root), true, false},
		{"subfolder", root + "/.aquas-governance", false, true},
		{"sibling", root + "2", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.windows && runtime.GOOS != "windows" {
				t.Skip("solo Windows")
			}
			got := CheckRoot(root, c.cwd)
			if (len(got) > 0) != c.wantBad {
				t.Fatalf("CheckRoot(%q, %q) = %v, want problema=%v", root, c.cwd, got, c.wantBad)
			}
			if c.wantBad && (!strings.Contains(got[0], c.cwd) || !strings.Contains(got[0], root)) {
				t.Errorf("el problema debe nombrar cwd y raíz: %q", got[0])
			}
		})
	}
}

// TestReadRoot comprueba que la raíz salga del campo root de la configuración y que
// una configuración sin él o ilegible dé error.
func TestReadRoot(t *testing.T) {
	cases := []struct {
		name, settings string
		want           string
		wantErr        bool
	}{
		{"root", `{"root": "D:/repo"}`, "D:/repo", false},
		{"no root", `{"harness": []}`, "", true},
		{"bad json", `no`, "", true},
		{"no file", "", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := t.TempDir()
			if c.settings != "" {
				p := filepath.Join(repo, ".aquas-governance", "config", "settings.json")
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(c.settings), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := ReadRoot(repo)
			if got != c.want || (err != nil) != c.wantErr {
				t.Errorf("ReadRoot = %q, %v; want %q, error=%v", got, err, c.want, c.wantErr)
			}
		})
	}
}
