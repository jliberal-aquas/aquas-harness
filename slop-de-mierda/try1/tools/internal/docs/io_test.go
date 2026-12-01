package docs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestListCode comprueba qué archivos del gobierno exigen página: código, schemas,
// agentes, el atlas y el SKILL.md de cada skill; no las pruebas ni las referencias.
func TestListCode(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"tools/a.go",
		"tools/a_test.go",
		".aquas-governance/config/contracts/need.schema.json",
		".aquas-governance/agents/orchestrator.md",
		".aquas-governance/agents/atlas.json",
		".aquas-governance/skills/orchestrate/SKILL.md",
		".aquas-governance/skills/capability-docs/references/method.md",
	}
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	got, err := listCode(root)
	if err != nil {
		t.Fatalf("listCode: %v", err)
	}
	slices.Sort(got)
	want := []string{
		".aquas-governance/agents/atlas.json",
		".aquas-governance/agents/orchestrator.md",
		".aquas-governance/config/contracts/need.schema.json",
		".aquas-governance/skills/orchestrate/SKILL.md",
		"tools/a.go",
	}
	if !slices.Equal(got, want) {
		t.Errorf("listCode() = %v, want %v", got, want)
	}
}
