package canon

import (
	"bytes"
	"context"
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
		".aquas-governance/skills/atlas.json":                 `{"skills": {"grill": {"description": "d"}}}`,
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
			_, err := Run(context.Background(), dir, false, &bytes.Buffer{})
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

// eventsAtlas es rosterAtlas con el rol reader declarando finish: closing-check.
var eventsAtlas = strings.Replace(rosterAtlas, `"effort": "low", "harness"`, `"effort": "low", "events": {"finish": "closing-check"}, "harness"`, 1)

// checklistFile es un checklist con dos preguntas para reader.
const checklistFile = `{"reader": [{"id": "P1", "question": "¿cumpliste lo uno?"}, {"id": "P2", "question": "lo dos"}]}`

// eventsRoster es el roster válido con eventos y checklist, con los cambios dados.
func eventsRoster(changes map[string]string) map[string]string {
	files := roster(map[string]string{
		".aquas-governance/agents/atlas.json":         eventsAtlas,
		".aquas-governance/config/closing-check.json": checklistFile,
		govSettings: `{"harness": ["claude-code"], "root": "/repo con espacio"}`,
	})
	for k, v := range changes {
		if v == "" {
			delete(files, k)
			continue
		}
		files[k] = v
	}
	return files
}

// TestAtlasEventsCompileToStopHook comprueba que finish: closing-check se
// compile a hooks > Stop en la cabecera del agente y que un rol sin events no recibe hooks.
func TestAtlasEventsCompileToStopHook(t *testing.T) {
	dir := tree(t, eventsRoster(nil))
	run(t, dir)
	reader := read(t, dir, ".claude/agents/reader.md")
	want := "hooks:\n  Stop:\n    - hooks:\n        - type: command\n          command: " +
		`"go run -C \"/repo con espacio\" ./tools/cmd/aquas hook -harness claude-code -role reader closing-check"` + "\n" +
		"  PreToolUse:\n    - matcher: SubagentHandback\n      hooks:\n        - type: command\n          command: " +
		`"go run -C \"/repo con espacio\" ./tools/cmd/aquas hook -harness claude-code -role reader closing-check"` + "\n---\n"
	if !strings.Contains(reader, want) {
		t.Errorf("reader.md: falta la cabecera de hooks:\nwant %q\n%s", want, reader)
	}
	if gate := read(t, dir, ".claude/agents/gate.md"); strings.Contains(gate, "hooks:") {
		t.Errorf("un rol sin events no recibe hooks:\n%s", gate)
	}
}

// TestHookRootComesFromSettings comprueba que la raíz del comando del hook sale del campo
// root de la configuración y que un hook sin root en la configuración no compila.
func TestHookRootComesFromSettings(t *testing.T) {
	dir := tree(t, eventsRoster(nil))
	run(t, dir)
	if reader := read(t, dir, ".claude/agents/reader.md"); strings.Contains(reader, "CLAUDE_PROJECT_DIR") {
		t.Errorf("reader.md no debe depender de CLAUDE_PROJECT_DIR:\n%s", reader)
	}
	noRoot := tree(t, eventsRoster(map[string]string{govSettings: `{"harness": ["claude-code"]}`}))
	_, err := Run(context.Background(), noRoot, false, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), `falta «root»`) {
		t.Fatalf("got %v, want error containing %q", err, "falta «root»")
	}
}

// TestChecklistRenderedInAgent comprueba la sección Checklist de cierre con las preguntas del rol.
func TestChecklistRenderedInAgent(t *testing.T) {
	dir := tree(t, eventsRoster(nil))
	run(t, dir)
	reader := read(t, dir, ".claude/agents/reader.md")
	for _, want := range []string{"## Checklist de cierre", "- **P1** ¿cumpliste lo uno?", "- **P2** lo dos"} {
		if !strings.Contains(reader, want) {
			t.Errorf("reader.md: falta %q:\n%s", want, reader)
		}
	}
	real, err := os.ReadFile("../../../.claude/agents/orchestrator.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := "- **P9** la página de la capacidad explica lo que cambió este need"; !strings.Contains(string(real), want) {
		t.Errorf("orchestrator.md compilado: falta %q", want)
	}
	if gate := read(t, dir, ".claude/agents/gate.md"); strings.Contains(gate, "Checklist de cierre") {
		t.Errorf("un rol sin events no recibe checklist:\n%s", gate)
	}
}

// TestInvalidEventOrCheckFails comprueba que un evento sin traducción, un chequeo
// desconocido o un rol sin checklist fallen con el rol y el problema, sin escribir nada.
func TestInvalidEventOrCheckFails(t *testing.T) {
	cases := []struct {
		name    string
		changes map[string]string
		wantErr string
	}{
		{"untranslated event", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(eventsAtlas, `"finish"`, `"start"`, 1)}, `rol "reader": el arnés "claude-code" no traduce el evento "start"`},
		{"unknown check", map[string]string{".aquas-governance/agents/atlas.json": strings.Replace(eventsAtlas, `"closing-check"`, `"other-check"`, 1)}, `rol "reader": el chequeo "other-check" no existe`},
		{"no checklist file", map[string]string{".aquas-governance/config/closing-check.json": ""}, `rol "reader": closing-check sin checklist`},
		{"role without checklist", map[string]string{".aquas-governance/config/closing-check.json": `{"gate": [{"id": "P1", "question": "q"}]}`}, `rol "reader": closing-check sin checklist`},
		{"bad question id", map[string]string{".aquas-governance/config/closing-check.json": `{"reader": [{"id": "x", "question": "q"}]}`}, `pregunta "x"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := tree(t, eventsRoster(c.changes))
			_, err := Run(context.Background(), dir, false, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, c.wantErr)
			}
			if exists(dir, ".claude/settings.json") {
				t.Error("con un atlas inválido no debe escribirse nada")
			}
		})
	}
}

// outputStyleFiles es un roster con la skill human-communication, que se carga como estilo de salida.
func outputStyleFiles() map[string]string {
	return roster(map[string]string{
		".aquas-governance/skills/human-communication/SKILL.md": "# Reglas\r\nlínea única",
		".aquas-governance/skills/atlas.json":                   `{"skills": {"grill": {"description": "d"}, "human-communication": {"description": "Reglas: al humano"}}}`,
	})
}

// TestOutputStyleCarriesCommunicationRules comprueba que compile genera el estilo de
// salida con frontmatter y el mismo cuerpo que la skill, y lo declara en settings.json.
func TestOutputStyleCarriesCommunicationRules(t *testing.T) {
	dir := tree(t, outputStyleFiles())
	run(t, dir)
	want := "---\nname: human-communication\ndescription: \"Reglas: al humano\"\nkeep-coding-instructions: true\n---\n\n" +
		"<!-- Generado por aquas compile desde .aquas-governance/skills/human-communication/SKILL.md. No editar aquí: edita las fuentes. -->\n\n" +
		"# Reglas\nlínea única\n"
	if got := read(t, dir, ".claude/output-styles/human-communication.md"); got != want {
		t.Errorf("estilo de salida:\n got  %q\n want %q", got, want)
	}
	if got, want := read(t, dir, ".claude/settings.json"), "{\n  \"agent\": \"gate\",\n  \"outputStyle\": \"human-communication\"\n}\n"; got != want {
		t.Errorf("settings.json: got %q, want %q", got, want)
	}
}

// TestOutputStyleDriftDetected comprueba que -check marca la deriva si el estilo cambia a mano.
func TestOutputStyleDriftDetected(t *testing.T) {
	dir := tree(t, outputStyleFiles())
	run(t, dir)
	p := filepath.Join(dir, ".claude", "output-styles", "human-communication.md")
	if err := os.WriteFile(p, []byte("editado"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	stale, err := Run(context.Background(), dir, true, &out)
	if err != nil || !stale || !strings.Contains(out.String(), "desactualizado  .claude/output-styles/human-communication.md") {
		t.Errorf("Run(check) = %v, %v, want deriva en el estilo:\n%s", stale, err, out.String())
	}
}

// TestNoOutputStyleWithoutSkill comprueba que sin la skill no hay estilo ni outputStyle.
func TestNoOutputStyleWithoutSkill(t *testing.T) {
	dir := tree(t, roster(nil))
	run(t, dir)
	if exists(dir, ".claude/output-styles/human-communication.md") || strings.Contains(read(t, dir, ".claude/settings.json"), "outputStyle") {
		t.Error("sin la skill no debe haber estilo de salida")
	}
}

// outsideAtlas es eventsAtlas con la guarda de la carpeta de arranque declarada.
var outsideAtlas = strings.Replace(eventsAtlas, `"default_agent"`, `"outside_root_events": {"prompt": "session-root"}, "default_agent"`, 1)

// TestOutsideRootEventsCompileToLayerSettings comprueba que cada capa que aporta archivos
// reciba un settings.json con un único hook UserPromptSubmit y el comando exacto, y que
// .claude/settings.json y los agentes de la raíz no cambien.
func TestOutsideRootEventsCompileToLayerSettings(t *testing.T) {
	base := tree(t, eventsRoster(map[string]string{".product-governance/canon/x/rules.md": "# P"}))
	run(t, base)
	files := eventsRoster(map[string]string{
		".aquas-governance/agents/atlas.json":  outsideAtlas,
		".product-governance/canon/x/rules.md": "# P",
	})
	dir := tree(t, files)
	run(t, dir)
	want := `{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "command": "go run -C \"/repo con espacio\" ./tools/cmd/aquas hook -harness claude-code session-root",
            "type": "command"
          }
        ]
      }
    ]
  }
}
`
	for _, l := range []string{".aquas-governance", ".product-governance"} {
		if got := read(t, dir, l+"/.claude/settings.json"); got != want {
			t.Errorf("%s/.claude/settings.json = %q, want %q", l, got, want)
		}
	}
	for _, f := range []string{".claude/settings.json", ".claude/agents/reader.md", ".claude/agents/gate.md"} {
		if read(t, dir, f) != read(t, base, f) {
			t.Errorf("%s no debe cambiar con la guarda", f)
		}
	}
	if exists(base, ".aquas-governance/.claude/settings.json") {
		t.Error("sin outside_root_events no se escribe settings.json en la capa")
	}
}

// TestInvalidOutsideRootEventFails comprueba el error exacto de un evento sin traducción,
// un chequeo distinto de session-root y la falta de root, sin escribir nada.
func TestInvalidOutsideRootEventFails(t *testing.T) {
	bad := func(old, new string) string { return strings.Replace(outsideAtlas, old, new, 1) }
	cases := []struct {
		name    string
		changes map[string]string
		wantErr string
	}{
		{"untranslated event", map[string]string{".aquas-governance/agents/atlas.json": bad(`"prompt"`, `"start"`)}, `outside_root_events: el arnés "claude-code" no traduce el evento "start"`},
		{"unknown check", map[string]string{".aquas-governance/agents/atlas.json": bad(`"session-root"`, `"closing-check"`)}, `outside_root_events: el chequeo "closing-check" no existe (único: session-root)`},
		{"no root", map[string]string{govSettings: `{"harness": ["claude-code"]}`}, `falta «root»`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			changes := map[string]string{".aquas-governance/agents/atlas.json": outsideAtlas}
			for k, v := range c.changes {
				changes[k] = v
			}
			dir := tree(t, eventsRoster(changes))
			_, err := Run(context.Background(), dir, false, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, c.wantErr)
			}
			if exists(dir, ".aquas-governance/.claude/settings.json") {
				t.Error("con un atlas inválido no debe escribirse nada")
			}
		})
	}
}

// TestHumanGateToolsCompiled comprueba, con el gobierno real del repositorio, que la
// cabecera compilada del human-gate trae solo sus herramientas y sus dos skills.
func TestHumanGateToolsCompiled(t *testing.T) {
	dir := t.TempDir()
	src := os.DirFS(filepath.Join("..", "..", "..", ".aquas-governance"))
	if err := os.CopyFS(filepath.Join(dir, ".aquas-governance"), src); err != nil {
		t.Fatal(err)
	}
	// compile construye tools/bin/aquas.exe: necesita el módulo y el código de aquas.
	if err := os.CopyFS(filepath.Join(dir, "tools"), os.DirFS(filepath.Join("..", ".."))); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(t, dir)
	gate := read(t, dir, ".claude/agents/human-gate.md")
	header, _, _ := strings.Cut(gate, "\n---\n\n")
	header += "\n"
	for _, want := range []string{"tools: Agent, Bash, Write, Skill, SendMessage\n", "  - grill-with-docs\n", "  - human-gate\n"} {
		if !strings.Contains(header, want) {
			t.Errorf("cabecera de human-gate: falta %q:\n%s", want, header)
		}
	}
	if strings.Contains(header, "human-communication") {
		t.Errorf("cabecera de human-gate: no debe listar human-communication:\n%s", header)
	}
}

// TestOutputStyleSkillNotEmittedAsSkill comprueba que human-communication sale solo como
// estilo de salida si el arnés tiene carpeta de estilos, y como skill si no la tiene.
func TestOutputStyleSkillNotEmittedAsSkill(t *testing.T) {
	skill := ".claude/skills/human-communication/SKILL.md"
	dir := tree(t, outputStyleFiles())
	run(t, dir)
	if exists(dir, skill) || !exists(dir, ".claude/output-styles/human-communication.md") {
		t.Errorf("con carpeta de estilos: skill existe = %v, estilo existe = %v, want false y true", exists(dir, skill), exists(dir, ".claude/output-styles/human-communication.md"))
	}

	h := harnesses["claude-code"]
	t.Cleanup(func() { harnesses["claude-code"] = h })
	noStyles := h
	noStyles.outputStyles = ""
	harnesses["claude-code"] = noStyles
	dir = tree(t, outputStyleFiles())
	run(t, dir)
	if !exists(dir, skill) || exists(dir, ".claude/output-styles/human-communication.md") {
		t.Errorf("sin carpeta de estilos: skill existe = %v, estilo existe = %v, want true y false", exists(dir, skill), exists(dir, ".claude/output-styles/human-communication.md"))
	}
}

// TestWorkerToolsRule comprueba que un rol que no es default_agent declara tools
// sin SendMessage ni Monitor, y que el default_agent queda libre de esa regla.
func TestWorkerToolsRule(t *testing.T) {
	readerTools := `"tools": ["Read", "Grep"]`
	gateSkills := `"skills": ["grill"]`
	cases := []struct {
		name    string
		atlas   string
		wantErr []string
	}{
		{"worker without tools", strings.Replace(rosterAtlas, `, `+readerTools, ``, 1), []string{`rol "reader"`, "tools"}},
		{"worker with SendMessage", strings.Replace(rosterAtlas, readerTools, `"tools": ["Read", "SendMessage"]`, 1), []string{`rol "reader"`, "SendMessage"}},
		{"worker with Monitor", strings.Replace(rosterAtlas, readerTools, `"tools": ["Read", "Monitor"]`, 1), []string{`rol "reader"`, "Monitor"}},
		{"default with SendMessage", strings.Replace(rosterAtlas, gateSkills, gateSkills+`, "tools": ["SendMessage", "Monitor"]`, 1), nil},
		{"default without tools", rosterAtlas, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := tree(t, roster(map[string]string{".aquas-governance/agents/atlas.json": c.atlas}))
			_, err := Run(context.Background(), dir, false, &bytes.Buffer{})
			if c.wantErr == nil {
				if err != nil {
					t.Fatalf("got %v, want no error", err)
				}
				return
			}
			for _, w := range c.wantErr {
				if err == nil || !strings.Contains(err.Error(), w) {
					t.Fatalf("got %v, want error containing %q", err, w)
				}
			}
		})
	}
}

// TestAtlasRejectsPythonCommand comprueba que una entrada bash que empieza con Python haga fallar el compile y que el error la nombre.
func TestAtlasRejectsPythonCommand(t *testing.T) {
	for _, entry := range []string{"python", "python3 x.py", "py -c", "pythonw"} {
		atlas := strings.Replace(rosterAtlas, `"tools": ["Read", "Grep"]`, `"tools": ["Read", "Bash"], "bash": ["git status", "`+entry+`"]`, 1)
		dir := tree(t, roster(map[string]string{".aquas-governance/agents/atlas.json": atlas}))
		_, err := Run(context.Background(), dir, false, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), entry) {
			t.Errorf("bash %q: error = %v, want uno que nombre la entrada", entry, err)
		}
	}
	atlas := strings.Replace(rosterAtlas, `"tools": ["Read", "Grep"]`, `"tools": ["Read", "Bash"], "bash": ["git status"]`, 1)
	run(t, tree(t, roster(map[string]string{".aquas-governance/agents/atlas.json": atlas})))
}
