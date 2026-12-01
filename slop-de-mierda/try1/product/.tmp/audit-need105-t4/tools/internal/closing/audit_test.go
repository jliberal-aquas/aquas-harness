package closing

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const auditBroken = "# Índice\n\n[roto](no-existe.md)\n"

func auditRoot(t *testing.T, status string) string {
	root := turnRoot(t, map[string]string{"result.json": orchResult(status, selfCheck(allIDs, true, "ok"))})
	if err := os.WriteFile(filepath.Join(root, "docs", "README.md"), []byte(auditBroken), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAuditBlockedSkipsD7(t *testing.T) {
	got := texts(check(t, auditRoot(t, "blocked"), Input{Message: resultMsg}))
	t.Logf("blocked problems:\n%s", got)
	if strings.Contains(got, "D7") {
		t.Errorf("blocked no debe correr D7")
	}
}

func TestAuditExactLine(t *testing.T) {
	for _, retry := range []bool{false, true} {
		v := check(t, auditRoot(t, "done"), Input{Message: resultMsg, Retry: retry})
		for _, p := range v.Problems {
			t.Logf("retry=%v fixable=%v text=%q", retry, p.Fixable, p.Text)
		}
	}
	root := turnRoot(t, nil)
	os.Remove(filepath.Join(root, "GLOSSARY.md"))
	for _, p := range check(t, root, Input{Message: resultMsg}).Problems {
		t.Logf("noglossary fixable=%v text=%q", p.Fixable, p.Text)
	}
}

func TestAuditUncommitted(t *testing.T) {
	root := turnRoot(t, nil)
	git := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	w := func(name, c string) {
		p := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	w("a.go", "package a\n")
	git("add", "a.go", "GLOSSARY.md")
	git("commit", "-qm", "base")
	head := git("rev-parse", "--short", "HEAD")
	w("docs/cap/README.md", "---\nsources:\n  - a.go\nverified: "+head+"\n---\n# T\n")
	run := func() (string, int) {
		c := exec.Command(os.Getenv("AQUAS_BIN"), "docs", "check", "-root", root)
		out, _ := c.CombinedOutput()
		return string(out), c.ProcessState.ExitCode()
	}
	out, code := run()
	t.Logf("ANTES del cambio: aquas docs check exit=%d\n%s", code, out)
	v := check(t, root, Input{Message: resultMsg})
	t.Logf("ANTES del cambio: problemas del cierre=%d %q", len(v.Problems), texts(v))
	w("a.go", "package a // cambio\n")
	t.Logf("git status: %s", git("status", "--porcelain", "--", "a.go"))
	v = check(t, root, Input{Message: resultMsg})
	t.Logf("DESPUES: problemas del cierre=%d %q", len(v.Problems), texts(v))
	if strings.Contains(texts(v), "D7") {
		t.Errorf("D7 no debe reportar cambios sin commit")
	}
	out, code = run()
	t.Logf("DESPUES: aquas docs check exit=%d\n%s", code, out)
	if code != 1 || !strings.Contains(out, "sin commit:") {
		t.Errorf("docs check debe salir 1 con sin commit")
	}
}
