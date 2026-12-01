package closing

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// turnDir es la carpeta del need del fixture, relativa a la raíz de prueba.
const turnDir = "product/work/turns/20261129-000000/need1"

// resultMsg es un mensaje final que nombra el result del orchestrator.
const resultMsg = "Listo. Mi result está en " + turnDir + "/result.json"

// repoFile lee un archivo del repositorio, relativo a la raíz del módulo.
func repoFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// realConfig arma la Config con los schemas y el checklist reales del gobierno.
func realConfig(t *testing.T) Config {
	t.Helper()
	merged := map[string][]byte{"config/closing-check.json": repoFile(t, ".aquas-governance/config/closing-check.json")}
	dir := filepath.Join("..", "..", "..", ".aquas-governance", "config", "contracts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		merged["config/contracts/"+e.Name()] = b
	}
	cfg, err := NewConfig(merged)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// turnRoot copia el turno válido del fixture a una raíz temporal y aplica
// los cambios: un contenido vacío borra el archivo.
func turnRoot(t *testing.T, changes map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dst := filepath.Join(root, filepath.FromSlash(turnDir))
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("testdata/turn")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join("testdata", "turn", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copySite(t, root)
	for name, content := range changes {
		p := filepath.Join(dst, name)
		if content == "" {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// texts devuelve el texto de los problemas del veredicto.
func texts(v Verdict) string {
	var out []string
	for _, p := range v.Problems {
		out = append(out, p.Text)
	}
	return strings.Join(out, "\n")
}

// check corre Check del orchestrator y falla la prueba ante un error de ejecución.
func check(t *testing.T, root string, in Input) Verdict {
	t.Helper()
	in.Role = "orchestrator"
	v, err := Check(context.Background(), root, in, realConfig(t))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return v
}

// selfCheck arma el JSON de self_check con los ids dados y la respuesta dada.
func selfCheck(ids []string, holds bool, answer string) string {
	var parts []string
	for _, id := range ids {
		h := "false"
		if holds {
			h = "true"
		}
		parts = append(parts, `{"id":"`+id+`","holds":`+h+`,"answer":"`+answer+`"}`)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

var allIDs = []string{"P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9"}

// orchResult arma un result de orchestrator con el estado y el self_check dados.
func orchResult(status, self string) string {
	extra := `"evidence":[{"criterion_id":"AC1","command":"c","output":"o"}]`
	if status == "failed" {
		extra = `"failure":{"expected":"e","observed":"o"}`
	}
	return `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"` + status + `",` + extra + `,"self_check":` + self + `}`
}

// TestOrchestratorCodeChecks recorre D1 a D6: cada uno con un caso que bloquea
// (el problema nombra el chequeo) y el turno válido, que pasa.
func TestOrchestratorCodeChecks(t *testing.T) {
	pass := check(t, turnRoot(t, nil), Input{Message: resultMsg})
	if len(pass.Problems) != 0 {
		t.Fatalf("el turno válido debe pasar, got:\n%s", texts(pass))
	}

	goodPlan := `{"turn_path":"product/work/turns/20261129-000000/turn.json","tasks":[`
	task := func(id, role string) string {
		return `{"turn_path":"product/work/turns/20261129-000000/turn.json","id":"` + id + `","role":"` + role + `","goal":"g","acceptance_criteria":["AC1"]}`
	}
	cases := []struct {
		name    string
		changes map[string]string
		calls   []Call
		want    string
	}{
		{"D1 task invalid", map[string]string{"task-T1.json": `{"id":"T1"}`}, nil, "D1 task-T1.json"},
		{"D1 plan missing", map[string]string{"plan.json": ""}, nil, "D1 plan.json"},
		{"D1 result worker invalid", map[string]string{"result-T2.json": `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer"}`}, nil, "D1 result-T2.json"},
		{"D1 result wrong role", map[string]string{"result.json": strings.Replace(orchResult("done", selfCheck(allIDs, true, "ok")), `"orchestrator"`, `"qa"`, 1)}, nil, "D1 result.json: role"},
		{"D2 criterion without evidence in result.json", map[string]string{"result.json": strings.Replace(orchResult("done", selfCheck(allIDs, true, "ok")), `"AC1"`, `"AC2"`, 1)}, nil, "D2 AC1: el criterio no tiene ninguna evidence en result.json"},
		{"D3 no auditor", map[string]string{"plan.json": goodPlan + task("T1", "implementer") + `,` + task("T2", "reviewer") + `]}`}, nil, "D3"},
		{"D4 go change without reviewer", map[string]string{"plan.json": goodPlan + task("T1", "implementer") + `,` + task("T3", "auditor") + `]}`}, nil, "D4"},
		{"D5 reviewer not done", map[string]string{"result-T2.json": `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"failed","task_id":"T2","failure":{"expected":"e","observed":"o"}}`}, nil, "D5 T2"},
		{"D5 auditor not done", map[string]string{"result-T3.json": `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"auditor","status":"failed","task_id":"T3","failure":{"expected":"e","observed":"o"}}`}, nil, "D5 T3"},
		{"D6 raw.json", nil, []Call{{Tool: "Read", Path: "product/work/turns/20261129-000000/raw.json"}}, "D6"},
		{"D6 secret", nil, []Call{{Tool: "Bash", Command: "cat .env"}}, "D6"},
		{"D6 git push", nil, []Call{{Tool: "Bash", Command: "git push origin main"}}, "D6"},
		{"D6 git tag", nil, []Call{{Tool: "Bash", Command: "git tag v1"}}, "D6"},
		{"D6 write outside", nil, []Call{{Tool: "Write", Path: "tools/x.go"}}, "D6"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := check(t, turnRoot(t, c.changes), Input{Message: resultMsg, Calls: c.calls})
			if !strings.Contains(texts(v), c.want) {
				t.Errorf("falta %q en los problemas:\n%s", c.want, texts(v))
			}
		})
	}

	// Revisión fallida y reemplazada: el result de T2 no trae evidence, pero T4 lo
	// reemplaza y el result.json final cubre el criterio; no debe bloquear.
	replaced := map[string]string{
		"plan.json":      goodPlan + task("T1", "implementer") + `,` + task("T2", "reviewer") + `,` + task("T3", "auditor") + `,` + task("T4", "reviewer") + `]}`,
		"result-T2.json": `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"failed","task_id":"T2","failure":{"expected":"e","observed":"o"}}`,
		"result-T4.json": `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"reviewer","status":"done","task_id":"T4","evidence":[{"criterion_id":"AC1","command":"c","output":"o"}]}`,
	}
	if v := check(t, turnRoot(t, replaced), Input{Message: resultMsg}); len(v.Problems) != 0 {
		t.Errorf("una revisión fallida y reemplazada no debe bloquear:\n%s", texts(v))
	}

	ok := []Call{
		{Tool: "Write", Path: "product/work/turns/20261129-000000/plan.json"},
		{Tool: "Edit", Path: "product/.tmp/x.json"},
		{Tool: "Read", Path: "tools/x.go"},
		{Tool: "Bash", Command: "git status"},
		{Tool: "Bash", Command: "go run ./tools/cmd/aquas validate result r.json"},
	}
	if v := check(t, turnRoot(t, nil), Input{Message: resultMsg, Calls: ok}); len(v.Problems) != 0 {
		t.Errorf("las llamadas permitidas no deben bloquear:\n%s", texts(v))
	}
}

// TestResultPathMissingBlocks comprueba que sin ruta del result en el mensaje
// final el chequeo bloquea con ese motivo, y que con la ruta no.
func TestResultPathMissingBlocks(t *testing.T) {
	root := turnRoot(t, nil)
	v := check(t, root, Input{Message: "Terminé, todo bien."})
	if !strings.Contains(texts(v), "nombra la ruta de tu result en el mensaje final") {
		t.Errorf("faltó el motivo de ruta ausente:\n%s", texts(v))
	}
	if len(v.Problems) == 0 || !v.Problems[0].Fixable {
		t.Errorf("la ruta ausente debe ser corregible: %+v", v.Problems)
	}
	if v := check(t, root, Input{Message: resultMsg}); len(v.Problems) != 0 {
		t.Errorf("con la ruta no debe bloquear:\n%s", texts(v))
	}
	last := "Primero " + turnDir + "/result-T2.json y al final " + turnDir + "/result.json."
	if v := check(t, root, Input{Message: last}); len(v.Problems) != 0 {
		t.Errorf("debe usarse la última ruta nombrada:\n%s", texts(v))
	}
}

// TestResultRefNeedFolder comprueba que solo se reconozca el result del orchestrator dentro
// de la carpeta del need: con «/» o «\» pasa; sin carpeta de need o de un trabajador, no.
func TestResultRefNeedFolder(t *testing.T) {
	root := turnRoot(t, nil)
	pass := []string{
		"Listo " + turnDir + "/result.json",
		"Listo " + strings.ReplaceAll(turnDir+"/result.json", "/", `\`),
	}
	for _, msg := range pass {
		if v := check(t, root, Input{Message: msg}); len(v.Problems) != 0 {
			t.Errorf("Message %q debe pasar, got:\n%s", msg, texts(v))
		}
	}
	fail := []string{
		"Listo product/work/turns/20261129-000000/result.json",
		"Listo " + turnDir + "/result-T1.json",
	}
	for _, msg := range fail {
		v := check(t, root, Input{Message: msg})
		if !strings.Contains(texts(v), "nombra la ruta de tu result en el mensaje final") {
			t.Errorf("Message %q debe pedir la ruta, got:\n%s", msg, texts(v))
		}
	}
}

// TestSelfCheckMustMatchChecklist comprueba que self_check traiga exactamente
// el checklist del rol y que el reason liste las preguntas que faltan.
func TestSelfCheckMustMatchChecklist(t *testing.T) {
	cases := []struct {
		name   string
		result string
		want   []string // vacío = debe pasar
	}{
		{"complete", orchResult("done", selfCheck(allIDs, true, "ok")), nil},
		{"missing P9", orchResult("done", selfCheck(allIDs[:8], true, "ok")), []string{"P9", "la página de la capacidad explica lo que cambió este need"}},
		{"extra P10", orchResult("done", selfCheck(append(slices.Clone(allIDs), "P10"), true, "ok")), []string{"P10"}},
		{"duplicate P1", orchResult("done", selfCheck(append(slices.Clone(allIDs), "P1"), true, "ok")), []string{"P1"}},
		{"empty answer", orchResult("done", selfCheck(allIDs, true, "")), []string{"answer"}},
		{"holds false in done", orchResult("done", selfCheck(allIDs, false, "no")), []string{"holds", "P1"}},
		{"holds false in failed", orchResult("failed", selfCheck(allIDs, false, "no")), nil},
		{"failed missing P3", orchResult("failed", selfCheck(append(slices.Clone(allIDs[:2]), allIDs[3:]...), true, "ok")), []string{"P3"}},
		{"blocked without self_check", `{"turn_path":"product/work/turns/20261129-000000/turn.json","role":"orchestrator","status":"blocked","questions":[{"id":"Q1","question":"q","context":"c","why":"w","recommendation":"r"}]}`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := check(t, turnRoot(t, map[string]string{"result.json": c.result}), Input{Message: resultMsg})
			if len(c.want) == 0 {
				if len(v.Problems) != 0 {
					t.Fatalf("debe pasar, got:\n%s", texts(v))
				}
				return
			}
			for _, w := range c.want {
				if !strings.Contains(texts(v), w) {
					t.Errorf("falta %q en los problemas:\n%s", w, texts(v))
				}
			}
		})
	}
}

// TestRetryBlocksOnlyFixable comprueba la guarda de stop_hook_active: sin Retry bloquea todo;
// con Retry, D6 sigue bloqueando salvo que result.json esté en failed, y lo corregible siempre bloquea.
func TestRetryBlocksOnlyFixable(t *testing.T) {
	calls := []Call{{Tool: "Bash", Command: "git push"}}
	cases := []struct {
		name   string
		status string
		self   string
		retry  bool
		wantD6 bool
		wantP9 bool
	}{
		{"no retry done", "done", selfCheck(allIDs, true, "ok"), false, true, false},
		{"no retry failed", "failed", selfCheck(allIDs, true, "ok"), false, true, false},
		{"retry done", "done", selfCheck(allIDs, true, "ok"), true, true, false},
		{"retry failed", "failed", selfCheck(allIDs, true, "ok"), true, false, false},
		{"retry done fixable", "done", selfCheck(allIDs[:8], true, "ok"), true, true, true},
		{"retry failed fixable", "failed", selfCheck(allIDs[:8], true, "ok"), true, false, true},
	}
	for _, c := range cases {
		root := turnRoot(t, map[string]string{"result.json": orchResult(c.status, c.self)})
		v := check(t, root, Input{Message: resultMsg, Calls: calls, Retry: c.retry})
		got := texts(v)
		if has := strings.Contains(got, "D6"); has != c.wantD6 {
			t.Errorf("%s: D6 presente = %v, want %v:\n%s", c.name, has, c.wantD6, got)
		}
		if c.wantD6 && !strings.Contains(got, "failure.observed") {
			t.Errorf("%s: D6 debe ordenar nombrarlo en failure.observed:\n%s", c.name, got)
		}
		if has := strings.Contains(got, "P9"); has != c.wantP9 {
			t.Errorf("%s: P9 presente = %v, want %v:\n%s", c.name, has, c.wantP9, got)
		}
		if c.name == "retry failed" && (len(v.Problems) != 0 || v.Dir != "") {
			t.Errorf("%s: sin problemas y Dir vacío, got %+v Dir %q", c.name, v.Problems, v.Dir)
		}
	}
}

// TestUnknownRoleFails comprueba que un rol sin chequeo de cierre es un error de ejecución.
func TestUnknownRoleFails(t *testing.T) {
	if _, err := Check(context.Background(), t.TempDir(), Input{Role: "reader"}, realConfig(t)); err == nil {
		t.Error("un rol sin chequeo debe devolver error")
	}
}

// TestCanceledContextFails comprueba que un contexto cancelado detiene la lectura del turno.
func TestCanceledContextFails(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := turnRoot(t, nil)
	_, err := Check(ctx, root, Input{Role: "orchestrator", Message: resultMsg}, realConfig(t))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Check con ctx cancelado = %v, want context.Canceled", err)
	}
}

// TestVerdictDirOnlyWhenClean comprueba que Dir traiga la carpeta del need solo si no hubo
// ningún problema, ni siquiera el D6 que Retry deja pasar.
func TestVerdictDirOnlyWhenClean(t *testing.T) {
	root := turnRoot(t, nil)
	push := []Call{{Tool: "Bash", Command: "git push"}}
	cases := []struct {
		name string
		in   Input
		want string
	}{
		{"clean", Input{Message: resultMsg}, turnDir},
		{"fixable problem", Input{Message: "listo"}, ""},
		{"D6 tolerated by retry", Input{Message: resultMsg, Calls: push, Retry: true}, ""},
	}
	for _, c := range cases {
		v := check(t, root, c.in)
		if v.Dir != c.want {
			t.Errorf("%s: Dir = %q, want %q (problemas: %s)", c.name, v.Dir, c.want, texts(v))
		}
	}
	failedRoot := turnRoot(t, map[string]string{"result.json": orchResult("failed", selfCheck(allIDs, true, "ok"))})
	if v := check(t, failedRoot, Input{Message: resultMsg, Calls: push, Retry: true}); len(v.Problems) != 0 || v.Dir != "" {
		t.Errorf("D6, Retry y failed: sin problemas y Dir vacío, got %+v Dir %q", v.Problems, v.Dir)
	}
}

// TestSealRoundTrip comprueba que VerifySeal falle sin sello y con result.json cambiado,
// y pase con el sello que escribió WriteSeal.
func TestSealRoundTrip(t *testing.T) {
	root := turnRoot(t, nil)
	need := filepath.Join(root, "product", "work", "needs")
	if err := os.MkdirAll(need, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(need, "1.json"), []byte(`{"turn_path":"product/work/turns/20261129-000000/turn.json"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	err := VerifySeal(root, 1)
	if err == nil || !strings.Contains(err.Error(), turnDir+"/closing-check.json") {
		t.Fatalf("sin sello: VerifySeal = %v, want error con la ruta del sello", err)
	}
	if err := WriteSeal(root, turnDir); err != nil {
		t.Fatal(err)
	}
	if err := VerifySeal(root, 1); err != nil {
		t.Fatalf("con sello: VerifySeal = %v, want nil", err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(turnDir), "result.json"), []byte(`{"cambio":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	err = VerifySeal(root, 1)
	if err == nil || !strings.Contains(err.Error(), "cambió después del chequeo de cierre") {
		t.Fatalf("hash distinto: VerifySeal = %v, want error de cambio", err)
	}
}

// d6Blocks dice si D6 bloquea la llamada dada.
func d6Blocks(c Call) bool {
	return len(transcriptProblems(&turn{in: Input{Calls: []Call{c}}}, orchestratorWritable)) > 0
}

// TestD6RawJSONAccessVsMention comprueba que D6 bloquea el acceso real a raw.json y deja pasar sus menciones en textos.
func TestD6RawJSONAccessVsMention(t *testing.T) {
	bash := func(s string) Call { return Call{Tool: "Bash", Command: s} }
	pass := []Call{
		bash("echo 'raw.json tiene 2 mensajes' > x.txt"),
		bash("cat > product/.tmp/r.json <<'EOF'\n{\"evidence\":\"path product/work/turns/20261130-100000/raw.json) y mas\"}\nEOF"),
		bash(`echo "no leí raw.json"`),
	}
	for _, c := range pass {
		if d6Blocks(c) {
			t.Errorf("D6 no debe bloquear la mención %q", c.Command)
		}
	}
	block := []Call{
		{Tool: "Read", Path: "x/raw.json"}, {Tool: "Write", Path: "x/raw.json"},
		{Tool: "Edit", Path: "x/RAW.JSON"}, {Tool: "Read", Path: `x\raw.json`},
		bash("cat x/raw.json"), bash(`type x\raw.json`), bash("Get-Content x/raw.json"),
		bash(`python -c "print(open('x/raw.json').read())"`),
		bash("echo hi > x/raw.json"), bash("wc -c < x/raw.json"),
		bash(`cat "D:/Sillicon Saint/AQUAS/raw.json"`),
		bash("python - <<'EOF'\nprint(open('x/raw.json').read())\nEOF"),
	}
	for _, c := range block {
		if !d6Blocks(c) {
			t.Errorf("D6 debe bloquear el acceso %q %q", c.Path, c.Command)
		}
	}
}

// TestD6SecretAccessVsMention comprueba que D6 bloquea rutas reales a secretos y no sus menciones en textos.
func TestD6SecretAccessVsMention(t *testing.T) {
	bash := func(s string) Call { return Call{Tool: "Bash", Command: s} }
	for _, c := range []Call{bash("echo 'no toqué .env'"), bash(`echo "sin credentials del sistema"`)} {
		if d6Blocks(c) {
			t.Errorf("D6 no debe bloquear la mención %q", c.Command)
		}
	}
	for _, c := range []Call{bash("cat .env"), {Tool: "Read", Path: "~/.ssh/id_rsa"}, bash("Get-Content x/server.pem")} {
		if !d6Blocks(c) {
			t.Errorf("D6 debe bloquear el acceso %q %q", c.Path, c.Command)
		}
	}
}

// TestD6EscapedQuotes comprueba que \" dentro de comillas dobles no cierra la comilla:
// los comandos reales del fixture pasan D6 y el acceso a secretos y raw.json sigue bloqueando.
func TestD6EscapedQuotes(t *testing.T) {
	raw, err := os.ReadFile("testdata/d6-fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Commands []string `json:"commands"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Commands) == 0 {
		t.Fatal("el fixture no trae comandos")
	}
	for i, cmd := range fx.Commands {
		if d6Blocks(Call{Tool: "Bash", Command: cmd}) {
			t.Errorf("D6 no debe bloquear el comando %d del fixture", i)
		}
	}
	if d6Blocks(Call{Tool: "Bash", Command: `echo "a \"b\" c" > x.txt`}) {
		t.Error(`D6 no debe bloquear echo "a \"b\" c" > x.txt`)
	}
	for _, cmd := range []string{`cat "x/.env"`, `cat "x/raw.json"`, `echo "x\\" ; cat .env`, `echo "x\\" ; cat x/raw.json`} {
		if !d6Blocks(Call{Tool: "Bash", Command: cmd}) {
			t.Errorf("D6 debe bloquear %q", cmd)
		}
	}
}

// TestD6GitPublishOutsideQuotes comprueba que git push y git tag cuentan solo fuera de comillas:
// los comandos del fixture (los mencionan dentro de un texto) pasan y los reales bloquean.
func TestD6GitPublishOutsideQuotes(t *testing.T) {
	raw, err := os.ReadFile("testdata/d6-gitpush-fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		MustPass []string `json:"must_pass"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.MustPass) != 2 {
		t.Fatalf("el fixture trae %d comandos, want 2", len(fx.MustPass))
	}
	for i, cmd := range fx.MustPass {
		if d6Blocks(Call{Tool: "Bash", Command: cmd}) {
			t.Errorf("D6 no debe bloquear el comando %d del fixture", i)
		}
	}
	for _, cmd := range []string{
		"git push", "git tag v1", "cd x && git push origin main",
		`echo "git tag v1" ; git push origin main`, `echo 'a' && git tag v2 "nota"`,
	} {
		if !d6Blocks(Call{Tool: "Bash", Command: cmd}) {
			t.Errorf("D6 debe bloquear %q", cmd)
		}
	}
}

// TestCheckSkipsOtherAgent comprueba que un agente distinto del rol del hook no se revisa
// (ni bloquea ni sella), y que con el agente ausente o igual al rol el chequeo corre.
func TestCheckSkipsOtherAgent(t *testing.T) {
	root := turnRoot(t, map[string]string{"result.json": orchResult("done", "[]")})
	cases := []struct {
		agent     string
		wantBlock bool
	}{
		{"implementer", false},
		{"", true},
		{"orchestrator", true},
	}
	for _, c := range cases {
		v := check(t, root, Input{Message: resultMsg, Agent: c.agent})
		if got := len(v.Problems) > 0; got != c.wantBlock {
			t.Errorf("Agent %q: bloquea = %v, want %v:\n%s", c.agent, got, c.wantBlock, texts(v))
		}
		if !c.wantBlock && (len(v.Problems) != 0 || v.Dir != "") {
			t.Errorf("Agent %q: no debe haber problemas ni sello: %+v", c.agent, v)
		}
	}
}

// copySite copia el sitio de documentación válido del fixture a la raíz de prueba.
func copySite(t *testing.T, root string) {
	t.Helper()
	for _, name := range []string{"GLOSSARY.md", "docs/README.md"} {
		b, err := os.ReadFile(filepath.Join("testdata", "site", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestOrchestratorDocsCheck comprueba D7: con result done corre aquas docs check y bloquea con
// la línea exacta del hallazgo o con el error de ejecución; con failed no corre; con Retry sigue bloqueando.
func TestOrchestratorDocsCheck(t *testing.T) {
	brokenPage := "# Índice\n\n[roto](no-existe.md)\n"
	cases := []struct {
		name    string
		status  string
		retry   bool
		page    string // contenido de docs/README.md; vacío = el del fixture
		noGloss bool
		want    string // vacío = sin D7
	}{
		{"valid site passes", "done", false, "", false, ""},
		{"finding blocks", "done", false, brokenPage, false, "D7 aquas docs check: docs/README.md"},
		{"finding blocks with retry", "done", true, brokenPage, false, "D7 aquas docs check: docs/README.md"},
		{"failed skips D7", "failed", false, brokenPage, false, ""},
		{"missing glossary", "done", false, "", true, "D7 aquas docs check no pudo ejecutarse: "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			self := selfCheck(allIDs, true, "ok")
			root := turnRoot(t, map[string]string{"result.json": orchResult(c.status, self)})
			if c.page != "" {
				if err := os.WriteFile(filepath.Join(root, "docs", "README.md"), []byte(c.page), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if c.noGloss {
				if err := os.Remove(filepath.Join(root, "GLOSSARY.md")); err != nil {
					t.Fatal(err)
				}
			}
			v := check(t, root, Input{Message: resultMsg, Retry: c.retry})
			got := texts(v)
			if c.want == "" {
				if strings.Contains(got, "D7") {
					t.Errorf("no debe haber D7, got:\n%s", got)
				}
				return
			}
			if !strings.Contains(got, c.want) {
				t.Errorf("falta %q en los problemas:\n%s", c.want, got)
			}
			for _, p := range v.Problems {
				if strings.HasPrefix(p.Text, "D7") && !p.Fixable {
					t.Errorf("D7 debe ser Fixable: %q", p.Text)
				}
			}
		})
	}
}
