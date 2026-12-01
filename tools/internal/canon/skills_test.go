package canon

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// goAtlas es un atlas de skills con la skill «go».
const goAtlas = `{"skills": {"go": {"description": "Reglas: de Go", "when_to_use": "Al tocar Go"}}}`

// TestSkillHeaderFromAtlasAndLayersJoined comprueba que la cabecera sale del atlas y
// que las instrucciones de gobierno y producto se unen en un solo SKILL.md.
func TestSkillHeaderFromAtlasAndLayersJoined(t *testing.T) {
	dir := tree(t, map[string]string{
		".aquas-governance/skills/atlas.json":    goAtlas,
		".aquas-governance/skills/go/SKILL.md":   "# Gobierno\r\nregla G\r\n",
		".product-governance/skills/go/SKILL.md": "# Producto\nregla P\n",
	})
	run(t, dir)
	want := "---\nname: go\ndescription: \"Reglas: de Go\"\nwhen_to_use: \"Al tocar Go\"\n---\n\n" +
		"<!-- Generado por aquas compile desde .aquas-governance/skills/go/SKILL.md + .product-governance/skills/go/SKILL.md. No editar aquí: edita las fuentes. -->\n\n" +
		"# Gobierno\nregla G\n\n# Producto\nregla P\n"
	if got := read(t, dir, ".claude/skills/go/SKILL.md"); got != want {
		t.Errorf("SKILL.md compilado:\n got  %q\n want %q", got, want)
	}
}

// TestSkillsAtlasIsNotWrittenToHarness comprueba que el atlas no se copia al arnés
// y que los demás archivos de la skill sí se copian tal cual.
func TestSkillsAtlasIsNotWrittenToHarness(t *testing.T) {
	dir := tree(t, map[string]string{
		".aquas-governance/skills/atlas.json":      goAtlas,
		".aquas-governance/skills/go/SKILL.md":     "S",
		".aquas-governance/skills/go/ref/extra.md": "extra\r\n",
	})
	run(t, dir)
	if exists(dir, ".claude/skills/atlas.json") {
		t.Error("el atlas de skills no debe escribirse en el arnés")
	}
	if got := read(t, dir, ".claude/skills/go/ref/extra.md"); got != "extra\r\n" {
		t.Errorf("faltó un archivo interno de la skill, o se alteró: %q", got)
	}
}

// TestSkillAtlasMismatchFails comprueba que una skill sin cabecera, o una cabecera sin skill, dan error.
func TestSkillAtlasMismatchFails(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string]string
		wantErr string
	}{
		{"skill without header", map[string]string{".aquas-governance/skills/go/SKILL.md": "S"}, `la skill "go" no tiene cabecera`},
		{"header without skill", map[string]string{".aquas-governance/skills/atlas.json": goAtlas}, `la skill "go" no existe en ninguna capa`},
		{"empty description", map[string]string{
			".aquas-governance/skills/atlas.json":  `{"skills": {"go": {"description": " "}}}`,
			".aquas-governance/skills/go/SKILL.md": "S",
		}, `la skill "go" no tiene description`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := tree(t, c.files)
			_, err := Run(context.Background(), dir, false, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, c.wantErr)
			}
		})
	}
}
