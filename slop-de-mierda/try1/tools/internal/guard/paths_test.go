package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGuardWritePathNormalization comprueba que Write y Edit comparen la ruta contra el root con «/» o «\», absoluta o relativa.
func TestGuardWritePathNormalization(t *testing.T) {
	p := realPolicy(t)
	root := filepath.ToSlash(p.root)
	cases := []struct {
		name, path string
		want       bool
	}{
		{"relativa", "tools/internal/docs/check.go", true},
		{"barra invertida", `tools\internal\docs\check.go`, true},
		{"absoluta", root + "/tools/x.go", true},
		{"absoluta con barra invertida", strings.ReplaceAll(root, "/", `\`) + `\tools\x.go`, true},
		{"mayusculas", "TOOLS/Internal/X.go", true},
		{"punto y punto", "tools/../tools/x.go", true},
		{"fuera por ..", "../x.go", false},
		{"fuera por ruta absoluta", "C:/Windows/x.go", false},
		{"fuera por ruta absoluta de otra carpeta", root + "-otro/x.go", false},
		{"vacía", "", false},
	}
	for _, role := range allRoles {
		for _, tool := range []string{"Write", "Edit"} {
			for _, c := range cases {
				if role != "implementer" && c.want {
					continue // el rol solo prueba lo que está fuera del root
				}
				d := Check(p, Call{Role: role, Tool: tool, Path: c.path})
				if role == "reader" && d.Allow {
					t.Errorf("reader %s %q permite", tool, c.path)
				}
				if role == "implementer" && d.Allow != c.want {
					t.Errorf("implementer %s %s (%q) = %v, want %v: %s", tool, c.name, c.path, d.Allow, c.want, d.Reason)
				}
				if !c.want && d.Allow {
					t.Errorf("%s %s %s (%q) permite, want deny", role, tool, c.name, c.path)
				}
			}
		}
	}
}

// TestGuardAquasOnlyFiles comprueba que los archivos que solo escribe aquas queden negados para los 8 roles, incluido el implementer con **.
func TestGuardAquasOnlyFiles(t *testing.T) {
	p := realPolicy(t)
	paths := []string{
		"product/work/turns/20261130-230738/raw.json",
		"product/work/turns/20261130-230738/RAW.JSON",
		"product/work/turns/20261130-230738/turn.json",
		"product/work/backlog.json",
		`product\work\backlog.json`,
		"product/work/backlog-archive.json",
		"product/work/turns/20261130-230738/need137/closing-check.json",
		"product/work/turns/x/need1/sub/closing-check.json",
		"product/work/backlog.json ",
		"product/work/backlog.json.",
		"product/work/backlog.json::$DATA",
		"product/work/turns/t/raw.json.",
		"product/work/turns/t/raw.json ",
		"product/work /backlog.json",
		"product/work/BACKLO~1.JSO",
		`product\work\backlog.json `,
	}
	for _, role := range allRoles {
		for _, tool := range []string{"Write", "Edit"} {
			for _, path := range paths {
				d := Check(p, Call{Role: role, Tool: tool, Path: path})
				if d.Allow {
					t.Errorf("%s %s %q permite, want deny", role, tool, path)
				}
			}
		}
	}
	d := Check(p, Call{Role: "implementer", Tool: "Write", Path: "product/work/backlog.json"})
	if !strings.Contains(d.Reason, "aquas") {
		t.Errorf("motivo %q no dice que solo aquas escribe ese archivo", d.Reason)
	}
	d = Check(p, Call{Role: "implementer", Tool: "Write", Path: "product/work/backlog.json "})
	if !strings.Contains(d.Reason, "ambiguo") || !strings.Contains(d.Reason, "**") {
		t.Errorf("motivo %q no dice que el nombre es ambiguo ni lo que el rol sí puede escribir", d.Reason)
	}
}

// TestGuardWriteByRole comprueba la lista write de cada rol y que el motivo nombre lo que sí puede escribir.
func TestGuardWriteByRole(t *testing.T) {
	p := realPolicy(t)
	cases := []struct {
		role, tool, path string
		want             bool
	}{
		{"human-gate", "Write", "product/work/needs/132.json", true},
		{"human-gate", "Write", "tools/x.go", false},
		{"human-gate", "Write", "product/.tmp/a/b.txt", true},
		{"human-gate", "Write", "product/work/turns/t/need1/answer.json", true},
		{"human-gate", "Write", "product/work/initiatives/i/features/f/feature.json", true},
		{"", "Write", "product/work/needs/132.json", true},
		{"orchestrator", "Write", "product/work/turns/t/need132/plan.json", true},
		{"orchestrator", "Edit", "product/work/turns/t/need132/plan.json", true},
		{"orchestrator", "Write", "product/work/needs/132.json", false},
		{"implementer", "Edit", "tools/internal/docs/check.go", true},
		{"implementer", "Write", "docs/tool-guard/README.md", true},
		{"reviewer", "Write", "product/work/turns/t/need1/result-T1.json", true},
		{"reviewer", "Write", "tools/x.go", false},
		{"reviewer", "Write", "product/work/turns/t/need1/plan.json", false},
		{"qa", "Write", "product/.tmp/x.json", true},
		{"architect", "Write", "product/.tmp/x.json", false},
		{"auditor", "Write", "product/work/turns/t/need1/result-T3.json", true},
	}
	for _, c := range cases {
		d := Check(p, Call{Role: c.role, Tool: c.tool, Path: c.path})
		if d.Allow != c.want {
			t.Errorf("Check(%q, %s, %q) = %v, want %v (%s)", c.role, c.tool, c.path, d.Allow, c.want, d.Reason)
		}
	}
	d := Check(p, Call{Role: "reviewer", Tool: "Write", Path: "tools/x.go"})
	if !strings.Contains(d.Reason, "result-T*.json") {
		t.Errorf("motivo %q no nombra lo que el reviewer sí puede escribir", d.Reason)
	}
}

// TestGuardSecretReads comprueba que Read de un secreto se niegue a los 8 roles, dentro o fuera del root.
func TestGuardSecretReads(t *testing.T) {
	p := realPolicy(t)
	root := filepath.ToSlash(p.root)
	secrets := []string{
		".env", ".env.local", "sub/.env", "sub/.ENV.prod", "config/secrets.json", "Config/SECRETS.json",
		`config\secrets.json`, "a/credentials", "keys/server.pem", "a/b/x.key", "secrets/readme.txt", "config/secrets/a/b.txt",
		root + "/config/secrets.json", "C:/Users/someone/.aws/credentials", `C:\Users\someone\.aws\credentials`,
		"c:/users/someone/.AWS/Credentials", "/home/u/.ssh/id.key", "../fuera/.env",
		"keys/server.pem ", "keys/server.pem.", "keys/server.pem::$DATA", ".env ", ".env::$DATA", "a/b/x.key.", "config/SECRET~1.JSO",
		`keys\server.pem `, root + "/keys/x.pem ", "keys /server.pem",
	}
	for _, role := range allRoles {
		for _, path := range secrets {
			if d := Check(p, Call{Role: role, Tool: "Read", Path: path}); d.Allow {
				t.Errorf("%s Read %q permite, want deny", role, path)
			}
		}
	}
	d := Check(p, Call{Role: "implementer", Tool: "Read", Path: ".env"})
	if !strings.Contains(d.Reason, "secrets") && !strings.Contains(d.Reason, "secreto") {
		t.Errorf("motivo %q no explica la lectura prohibida", d.Reason)
	}
	for _, path := range []string{"tools/internal/guard/guard.go", root + "/tools/internal/guard/guard.go", "product/work/needs/137.json", "tools/internal/guard/testdata/probe/secretEnv.jsonl"} {
		if d := Check(p, Call{Role: "implementer", Tool: "Read", Path: path}); !d.Allow {
			t.Errorf("implementer Read %q negado: %s", path, d.Reason)
		}
	}
}

// TestGuardSecretGrep comprueba que Grep niegue un path o glob secreto y una carpeta que contiene un secreto a cualquier profundidad.
func TestGuardSecretGrep(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"config/secrets.json", "deep/a/b/c/.env", "clean/a.txt", "pem/x/y/k.PEM"} {
		name := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := policyAt(t, root)
	rootSlash := filepath.ToSlash(root)
	cases := []struct {
		name string
		call Call
		want bool
	}{
		{"path secreto", Call{Path: "config/secrets.json"}, false},
		{"carpeta con secreto", Call{Path: "config"}, false},
		{"carpeta con secreto absoluta", Call{Path: rootSlash + "/config"}, false},
		{"carpeta con barra invertida", Call{Path: `deep\a`}, false},
		{"carpeta con pem en mayúsculas", Call{Path: "pem"}, false},
		{"root entero", Call{Path: rootSlash}, false},
		{"sin path es el root", Call{}, false},
		{"glob secreto", Call{Path: "clean", Glob: "**/.env"}, false},
		{"glob pem", Call{Path: "clean", Glob: "*.pem"}, false},
		{"path dentro de carpeta secreta", Call{Path: "secrets/x"}, false},
		{"carpeta limpia", Call{Path: "clean"}, true},
		{"carpeta limpia con glob normal", Call{Path: "clean", Glob: "*.txt"}, true},
		{"carpeta inexistente", Call{Path: "nada"}, true},
		{"fuera del root con secreto", Call{Path: "C:/Users/someone/.aws/credentials"}, false},
		{"path con espacio final", Call{Path: "clean "}, false},
		{"path con punto final", Call{Path: "clean."}, false},
		{"path con flujo", Call{Path: "clean/a.txt::$DATA"}, false},
		{"path con nombre corto", Call{Path: "CLEAN~1"}, false},
		{"glob con punto final", Call{Path: "clean", Glob: "*.txt."}, false},
		{"glob con espacio final", Call{Path: "clean", Glob: "*.txt "}, false},
	}
	for _, role := range allRoles {
		for _, c := range cases {
			call := c.call
			call.Role, call.Tool = role, "Grep"
			d := Check(p, call)
			if d.Allow && !c.want {
				t.Errorf("%s Grep %s permite, want deny", role, c.name)
			}
			if role == "implementer" && d.Allow != c.want {
				t.Errorf("implementer Grep %s = %v, want %v (%s)", c.name, d.Allow, c.want, d.Reason)
			}
		}
	}
	repoPolicy := realPolicy(t)
	if d := Check(repoPolicy, Call{Role: "implementer", Tool: "Grep", Path: "tools/internal/guard"}); !d.Allow {
		t.Errorf("implementer Grep tools/internal/guard negado: %s", d.Reason)
	}
	d := Check(p, Call{Role: "implementer", Tool: "Grep", Path: "config"})
	if !strings.Contains(d.Reason, "secrets") {
		t.Errorf("motivo %q no nombra la entrada de secrets que coincide", d.Reason)
	}
	// Un nombre con byte nulo hace fallar el recorrido con un error distinto de «no existe».
	d = Check(p, Call{Role: "implementer", Tool: "Grep", Path: "clean/a\x00b"})
	if d.Allow || !strings.Contains(d.Reason, "no se pudo recorrer") || !strings.Contains(d.Reason, "puede buscar en cualquier carpeta sin secretos") {
		t.Errorf("Grep con recorrido fallido = %v (%q), want deny que nombre lo que el rol sí puede usar", d.Allow, d.Reason)
	}
}
