package canon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// guardBin es el binario que compile construye para el hook del guardián.
const guardBin = "tools/bin/aquas.exe"

// guardAtlas es rosterAtlas con session_events {"tool": "guard"}.
var guardAtlas = strings.Replace(rosterAtlas, `"roles"`, `"session_events": {"tool": "guard"}, "roles"`, 1)

// guardFiles es un canon válido con el guardián declarado y un módulo Go mínimo que compile construye.
func guardFiles(changes map[string]string) map[string]string {
	files := roster(map[string]string{
		".aquas-governance/agents/atlas.json": guardAtlas,
		govSettings:                           `{"harness": ["claude-code"], "root": "/repo con espacio"}`,
		"go.mod":                              "module m\n\ngo 1.21\n",
		"tools/cmd/aquas/main.go":             "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Print(\"built\") }\n",
	})
	for k, v := range changes {
		files[k] = v
	}
	return files
}

// TestGuardCompiledIntoSettings comprueba que compile escribe en el settings.json raíz el PreToolUse
// del guardián (matcher *, onFailure block, comando del binario con el root entre comillas) y que -check queda al día.
func TestGuardCompiledIntoSettings(t *testing.T) {
	dir := tree(t, guardFiles(nil))
	run(t, dir)
	var s struct {
		Agent string `json:"agent"`
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type      string `json:"type"`
				Command   string `json:"command"`
				OnFailure string `json:"onFailure"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(read(t, dir, ".claude/settings.json")), &s); err != nil {
		t.Fatal(err)
	}
	pre := s.Hooks["PreToolUse"]
	if s.Agent != "gate" || len(pre) != 1 || pre[0].Matcher != "*" || len(pre[0].Hooks) != 1 {
		t.Fatalf("settings.json = %+v, want agent gate y un PreToolUse con matcher *", s)
	}
	h := pre[0].Hooks[0]
	want := `"/repo con espacio/tools/bin/aquas.exe" hook -root "/repo con espacio" -harness claude-code guard`
	if h.Type != "command" || h.OnFailure != "block" || h.Command != want {
		t.Errorf("hook = %+v, want type command, onFailure block y command %q", h, want)
	}
	stale, err := Run(context.Background(), dir, true, &bytes.Buffer{})
	if err != nil || stale {
		t.Errorf("Run(check) = stale %v, err %v, want al día", stale, err)
	}
}

// TestCompileBuildsGuardBinary comprueba que compile construye tools/bin/aquas.exe con go build.
func TestCompileBuildsGuardBinary(t *testing.T) {
	dir := tree(t, guardFiles(nil))
	if exists(dir, guardBin) {
		t.Fatalf("%s no debe existir antes de compilar", guardBin)
	}
	run(t, dir)
	out, err := exec.Command(filepath.Join(dir, filepath.FromSlash(guardBin))).Output()
	if err != nil || string(out) != "built" {
		t.Errorf("%s corre con salida %q, err %v, want \"built\"", guardBin, out, err)
	}
	if exists(dir, guardBin+".tmp") {
		t.Errorf("%s.tmp no debe quedar", guardBin)
	}
}

// TestCompileKeepsBinaryOnBuildFailure comprueba que con un árbol que no compila, compile falla y el binario anterior queda intacto.
func TestCompileKeepsBinaryOnBuildFailure(t *testing.T) {
	dir := tree(t, guardFiles(nil))
	run(t, dir)
	before := read(t, dir, guardBin)
	if err := os.WriteFile(filepath.Join(dir, "tools", "cmd", "aquas", "main.go"), []byte("package main\n\nfunc main() { sin compilar }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(context.Background(), dir, false, &bytes.Buffer{}); err == nil {
		t.Fatal("Run con un árbol que no compila: err = nil, want error")
	}
	if after := read(t, dir, guardBin); after != before {
		t.Errorf("el binario anterior cambió: %d bytes, antes %d", len(after), len(before))
	}
	if exists(dir, guardBin+".tmp") {
		t.Errorf("%s.tmp no debe quedar", guardBin)
	}
}

// TestCompileBuildHonorsContext comprueba que con el contexto cancelado compile no construye el binario y falla.
func TestCompileBuildHonorsContext(t *testing.T) {
	dir := tree(t, guardFiles(nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, dir, false, &bytes.Buffer{}); !errors.Is(err, context.Canceled) {
		t.Errorf("Run con ctx cancelado = %v, want context.Canceled", err)
	}
	if exists(dir, guardBin) {
		t.Errorf("%s no debe existir con el contexto cancelado", guardBin)
	}
}

// TestInvalidSessionEventFails comprueba que un chequeo distinto de guard o un evento sin traducción hace fallar, también con check, y el error nombra session_events.
func TestInvalidSessionEventFails(t *testing.T) {
	cases := map[string]string{
		"other check":   `"session_events": {"tool": "closing-check"}`,
		"unknown event": `"session_events": {"bogus": "guard"}`,
	}
	for name, ev := range cases {
		for _, check := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s check=%v", name, check), func(t *testing.T) {
				atlas := strings.Replace(guardAtlas, `"session_events": {"tool": "guard"}`, ev, 1)
				dir := tree(t, guardFiles(map[string]string{".aquas-governance/agents/atlas.json": atlas}))
				_, err := Run(context.Background(), dir, check, &bytes.Buffer{})
				if err == nil || !strings.Contains(err.Error(), "session_events") {
					t.Errorf("Run(check=%v) = %v, want error que nombre session_events", check, err)
				}
			})
		}
	}
}
