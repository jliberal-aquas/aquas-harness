package canon

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// exists dice si una ruta existe bajo dir.
func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
	return err == nil
}

// rosterAtlas es un atlas mínimo válido con dos roles.
const rosterAtlas = `{
  "default_agent": "gate",
  "roles": {
    "gate":   {"description": "habla: con el humano", "model": "claude-opus-5-5", "effort": "medium", "harness": ["claude-code"], "skills": ["grill"], "contracts": ["need"]},
    "reader": {"description": "lee", "model": "claude-haiku-5-5", "effort": "low", "harness": ["claude-code"], "tools": ["Read", "Grep"]}
  }
}`

// roster devuelve un canon válido con atlas, directrices, una skill y un schema;
// cada prueba cambia solo lo que quiere romper.
func roster(changes map[string]string) map[string]string {
	files := map[string]string{
		".aquas-governance/agents/atlas.json":                 rosterAtlas,
		".aquas-governance/agents/gate.md":                    "# Gate\ndirectriz G",
		".aquas-governance/agents/reader.md":                  "# Reader\ndirectriz R",
		".aquas-governance/skills/grill/SKILL.md":             "S",
		".aquas-governance/config/contracts/need.schema.json": `{"title": "need"}`,
	}
	for k, v := range changes {
		if v == "" {
			delete(files, k)
			continue
		}
		files[k] = v
	}
	return files
}

// TestRosterCompilesAgentsAndSettings comprueba el agente compilado (cabecera
// desde el atlas, directrices y schema) y el agente por defecto en settings.json.
func TestRosterCompilesAgentsAndSettings(t *testing.T) {
	dir := tree(t, roster(nil))
	run(t, dir)

	gate := read(t, dir, ".claude/agents/gate.md")
	for _, want := range []string{
		"---\nname: gate\n",
		`description: "habla: con el humano"`,
		"model: claude-opus-5-5\n",
		"effort: medium\n",
		"skills:\n  - grill\n---\n",
		"directriz G",
		"### `need`",
		`"title": "need"`,
	} {
		if !strings.Contains(gate, want) {
			t.Errorf("gate.md: falta %q:\n%s", want, gate)
		}
	}
	if !strings.HasPrefix(gate, "---\n") {
		t.Errorf("la cabecera YAML debe ir primero:\n%s", gate)
	}
	if reader := read(t, dir, ".claude/agents/reader.md"); !strings.Contains(reader, "tools: Read, Grep\n") || strings.Contains(reader, "## Contratos") {
		t.Errorf("reader.md: tools o contratos incorrectos:\n%s", reader)
	}
	if got, want := read(t, dir, ".claude/settings.json"), "{\n  \"agent\": \"gate\"\n}\n"; got != want {
		t.Errorf("settings.json: got %q, want %q", got, want)
	}
}

// TestProductOverridesAtlas comprueba que la capa de producto puede cambiar el
// esfuerzo de un rol sin repetir el resto del atlas.
func TestProductOverridesAtlas(t *testing.T) {
	files := roster(nil)
	files[".product-governance/agents/atlas.json"] = `{"roles": {"gate": {"effort": "high"}}}`
	dir := tree(t, files)
	out := run(t, dir)
	if want := ".claude/agents/gate.md  (atlas: governance + product · directrices: governance)"; !strings.Contains(out, want) {
		t.Errorf("la salida debe nombrar las capas de cada parte; falta %q:\n%s", want, out)
	}
	if got := read(t, dir, ".claude/agents/gate.md"); !strings.Contains(got, "effort: high\n") || !strings.Contains(got, "model: claude-opus-5-5\n") {
		t.Errorf("la fusión del atlas no se aplicó:\n%s", got)
	}
}

// TestInvalidRosterFails recorre atlas inválidos: cada uno debe fallar con un
// mensaje que nombre el problema y no escribir ningún archivo.
func TestInvalidRosterFails(t *testing.T) {
	cases := []struct {
		name    string
		changes map[string]string
		wantErr string
	}{
		{"model alias", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(rosterAtlas, "claude-opus-5-5", "opus", 1)}, `model "opus"`},
		{"bad effort", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(rosterAtlas, `"medium"`, `"extreme"`, 1)}, `effort "extreme"`},
		{"default not a role", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(rosterAtlas, `"default_agent": "gate"`, `"default_agent": "boss"`, 1)}, `default_agent "boss"`},
		{"unknown field", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(rosterAtlas, `"effort": "low"`, `"effort": "low", "modelo": "x"`, 1)}, "modelo"},
		{"unsupported harness", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(rosterAtlas, `"effort": "low", "harness": ["claude-code"]`, `"effort": "low", "harness": ["pi"]`, 1)}, `arnés "pi"`},
		{"role without md", map[string]string{".aquas-governance/agents/reader.md": ""}, "falta agents/reader.md"},
		{"md without role", map[string]string{".aquas-governance/agents/qa.md": "Q"}, "agents/qa.md no corresponde"},
		{"missing skill", map[string]string{".aquas-governance/skills/grill/SKILL.md": ""}, `skill "grill"`},
		{"missing contract", map[string]string{".aquas-governance/config/contracts/need.schema.json": ""}, `contrato "need"`},
		{"spanish role name", map[string]string{".aquas-governance/agents/atlas.json": strings.ReplaceAll(rosterAtlas, `"reader"`, `"lector_ñ"`), ".aquas-governance/agents/lector_ñ.md": "L"}, "inglés"},
		{"agents without atlas", map[string]string{".aquas-governance/agents/atlas.json": ""}, "sin agents/atlas.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := tree(t, roster(c.changes))
			_, err := Run(dir, false, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, c.wantErr)
			}
			if exists(dir, ".claude/settings.json") || exists(dir, ".claude/rules") {
				t.Error("con un atlas inválido no debe escribirse nada")
			}
		})
	}
}

// TestNoAtlasMeansNoRoster comprueba que un canon sin sección agents no crea
// agentes ni settings.json del arnés.
func TestNoAtlasMeansNoRoster(t *testing.T) {
	dir := tree(t, map[string]string{".aquas-governance/canon/x/rules.md": "G"})
	run(t, dir)
	if exists(dir, ".claude/settings.json") || exists(dir, ".claude/agents") {
		t.Error("sin atlas no debe haber agentes ni settings.json")
	}
}

// TestAgentOrphanIsWarned comprueba que un agente viejo en .claude/agents se avisa y no se borra.
func TestAgentOrphanIsWarned(t *testing.T) {
	files := roster(nil)
	files[".claude/agents/old.md"] = "viejo"
	dir := tree(t, files)
	out := run(t, dir)
	if !strings.Contains(out, ".claude/agents/old.md no viene de ninguna capa") {
		t.Errorf("faltó el aviso de huérfano:\n%s", out)
	}
	if read(t, dir, ".claude/agents/old.md") != "viejo" {
		t.Error("el huérfano no debía borrarse")
	}
}
