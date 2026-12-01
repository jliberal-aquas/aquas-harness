package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// realPolicy arma la política con el atlas real del repositorio y el root del repositorio.
func realPolicy(t *testing.T) Policy {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return policyAt(t, root)
}

// policyAt arma la política con el atlas real y un root de configuración dado.
func policyAt(t *testing.T, root string) Policy {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", ".aquas-governance", "agents", "atlas.json"))
	if err != nil {
		t.Fatal(err)
	}
	settings := []byte(`{"root":"` + filepath.ToSlash(root) + `"}`)
	p, err := NewPolicy(map[string][]byte{atlasKey: data, settingsKey: settings})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

var allRoles = []string{"human-gate", "orchestrator", "architect", "auditor", "implementer", "qa", "reviewer", "reader"}

// TestGuardToolList comprueba que una herramienta fuera de la lista del rol se niegue y que el motivo nombre las del rol.
func TestGuardToolList(t *testing.T) {
	p := realPolicy(t)
	for _, role := range allRoles {
		for _, tool := range []string{"PowerShell", "NotebookEdit", "WebSearch", "mcp__x__y"} {
			d := Check(p, Call{Role: role, Tool: tool})
			if d.Allow {
				t.Errorf("Check(%s, %s) permite, want deny", role, tool)
			}
			if !strings.Contains(d.Reason, "Read") && !strings.Contains(d.Reason, "Agent") {
				t.Errorf("motivo %q no nombra las herramientas de %s", d.Reason, role)
			}
		}
	}
	if d := Check(p, Call{Role: "reader", Tool: "Read"}); !d.Allow {
		t.Errorf("reader Read negado: %s", d.Reason)
	}
	if d := Check(p, Call{Role: "reader", Tool: "Bash"}); d.Allow || !strings.Contains(d.Reason, "Grep") {
		t.Errorf("reader Bash = %+v, want deny nombrando Grep", d)
	}
}

// TestGuardRoleResolution comprueba que un rol vacío sea el default_agent del atlas.
func TestGuardRoleResolution(t *testing.T) {
	p := realPolicy(t)
	if d := Check(p, Call{Tool: "Read"}); d.Allow || !strings.Contains(d.Reason, "human-gate") || !strings.Contains(d.Reason, "Bash") {
		t.Errorf("rol vacío Read = %+v, want deny del human-gate con sus herramientas", d)
	}
	if d := Check(p, Call{Tool: "Bash", Command: "git status"}); !d.Allow {
		t.Errorf("rol vacío Bash negado: %s", d.Reason)
	}
	if d := Check(p, Call{Role: "orchestrator", Tool: "Read"}); !d.Allow {
		t.Errorf("orchestrator Read negado: %s", d.Reason)
	}
}

// TestGuardUnknownRole comprueba que un rol fuera del roster quede negado en toda herramienta.
func TestGuardUnknownRole(t *testing.T) {
	p := realPolicy(t)
	for _, role := range []string{"general-purpose", "Explore", "claude"} {
		for _, tool := range []string{"Read", "Bash", "SubagentHandback", "ToolSearch"} {
			d := Check(p, Call{Role: role, Tool: tool, Flow: tool == "SubagentHandback" || tool == "ToolSearch"})
			if d.Allow || !strings.Contains(d.Reason, "orchestrator") {
				t.Errorf("Check(%s, %s) = %+v, want deny nombrando el roster", role, tool, d)
			}
		}
	}
}

// TestGuardFlowTools comprueba que las herramientas de flujo pasen para todo rol del roster.
func TestGuardFlowTools(t *testing.T) {
	p := realPolicy(t)
	for _, role := range allRoles {
		for _, tool := range []string{"SubagentHandback", "ToolSearch"} {
			if d := Check(p, Call{Role: role, Tool: tool, Flow: true}); !d.Allow {
				t.Errorf("Check(%s, %s) negado: %s", role, tool, d.Reason)
			}
		}
	}
}

// TestGuardAgentTypes comprueba la regla de Agent por roles[rol].agents.
func TestGuardAgentTypes(t *testing.T) {
	p := realPolicy(t)
	cases := []struct {
		role, sub string
		want      bool
	}{
		{"orchestrator", "implementer", true},
		{"orchestrator", "general-purpose", false},
		{"orchestrator", "Explore", false},
		{"orchestrator", "claude", false},
		{"orchestrator", "", false},
		{"human-gate", "orchestrator", true},
		{"human-gate", "architect", true},
		{"human-gate", "reader", true},
		{"human-gate", "implementer", false},
		{"", "orchestrator", true},
	}
	for _, c := range cases {
		d := Check(p, Call{Role: c.role, Tool: "Agent", SubagentType: c.sub})
		if d.Allow != c.want {
			t.Errorf("Check(%q, Agent, %q) = %v, want %v (%s)", c.role, c.sub, d.Allow, c.want, d.Reason)
		}
		if !d.Allow && !strings.Contains(d.Reason, "reader") {
			t.Errorf("motivo %q no nombra los tipos permitidos", d.Reason)
		}
	}
}

// TestNewPolicyMissingAtlas comprueba que sin atlas no haya política.
func TestNewPolicyMissingAtlas(t *testing.T) {
	if _, err := NewPolicy(map[string][]byte{}); err == nil {
		t.Error("NewPolicy sin atlas no falló")
	}
}

// TestGuardBashAllowlist comprueba que Bash solo pase con un inicio de la lista bash del rol y que el motivo la nombre.
func TestGuardBashAllowlist(t *testing.T) {
	p := realPolicy(t)
	cases := []struct {
		role, cmd string
		want      bool
	}{
		{"human-gate", "go run ./tools/cmd/aquas backlog next", true},
		{"human-gate", "git status", true},
		{"human-gate", "cat product/work/backlog.json", false},
		{"human-gate", "go run ./tools/cmd/aquas", false},
		{"human-gate", "go run ./tools/cmd/aquasx backlog", false},
		{"human-gate", "git -C . push", false},
		{"human-gate", "git push origin main", false},
		{"human-gate", "git 'status'", true},
		{"implementer", "go test ./...", true},
		{"implementer", "gofmt -l .", true},
		{"implementer", "go run ./tools/cmd/aquas validate result x.json", true},
		{"implementer", "rm tools/x.go", false},
		{"reviewer", "go build ./...", false},
		{"orchestrator", "go run ./tools/cmd/aquas docs check", true},
		{"orchestrator", "", false},
	}
	for _, c := range cases {
		d := Check(p, Call{Role: c.role, Tool: "Bash", Command: c.cmd})
		if d.Allow != c.want {
			t.Errorf("Check(%s, Bash, %q) = %v, want %v (%s)", c.role, c.cmd, d.Allow, c.want, d.Reason)
		}
	}
	d := Check(p, Call{Role: "human-gate", Tool: "Bash", Command: "cat product/work/backlog.json"})
	for _, want := range []string{"go run ./tools/cmd/aquas turn", "git commit"} {
		if !strings.Contains(d.Reason, want) {
			t.Errorf("motivo %q no lista %q", d.Reason, want)
		}
	}
}

// TestGuardBashPythonDenied comprueba que Python quede negado para los 8 roles.
func TestGuardBashPythonDenied(t *testing.T) {
	p := realPolicy(t)
	for _, role := range allRoles {
		for _, cmd := range []string{`python -c "print(1)"`, "python3 x.py", "py -c 1", "pythonw x.py"} {
			if d := Check(p, Call{Role: role, Tool: "Bash", Command: cmd}); d.Allow {
				t.Errorf("Check(%s, Bash, %q) permite, want deny", role, cmd)
			}
		}
	}
}

// TestGuardBashShellSyntax comprueba que los operadores y expansiones de shell nieguen un comando que empieza con una entrada permitida.
func TestGuardBashShellSyntax(t *testing.T) {
	p := realPolicy(t)
	const base = "go run ./tools/cmd/aquas backlog next"
	for _, op := range []string{";", "&", "|", "<", ">", "(", ")", "{", "}", "$", "`", "*", "?", "[", "]", "~", "#", "!", `\`, "\n"} {
		cmd := base + " " + op + " git push"
		if d := Check(p, Call{Role: "human-gate", Tool: "Bash", Command: cmd}); d.Allow {
			t.Errorf("Check(human-gate, Bash, %q) permite, want deny", cmd)
		}
	}
	for _, cmd := range []string{base + "; git push", base + " && git push", base + ` "$(git push)"`, base + " \"`x`\"", base + ` "unterminated`, `git log "\" '"; echo PWNED; \'`} {
		if d := Check(p, Call{Role: "human-gate", Tool: "Bash", Command: cmd}); d.Allow {
			t.Errorf("Check(human-gate, Bash, %q) permite, want deny", cmd)
		}
	}
	// Dentro de comillas simples todo es literal; dentro de dobles solo $, ` y \ se niegan.
	for _, cmd := range []string{"git commit -m 'a; b | c $x `y` *'", `git commit -m "a; b | c"`} {
		if d := Check(p, Call{Role: "human-gate", Tool: "Bash", Command: cmd}); !d.Allow {
			t.Errorf("Check(human-gate, Bash, %q) negado: %s", cmd, d.Reason)
		}
	}
}

// TestGuardBashHeredoc comprueba el heredoc final con delimitador entre comillas simples y sus rechazos.
func TestGuardBashHeredoc(t *testing.T) {
	p := realPolicy(t)
	const head = "go run ./tools/cmd/aquas turn"
	cases := []struct {
		name, cmd string
		want      bool
	}{
		{"quoted", head + " <<'AQUAS_EOF'\n{\"a\": \"$x `y`\"}\nAQUAS_EOF", true},
		{"quoted trailing newline", head + " <<'AQUAS_EOF'\nbody\nAQUAS_EOF\n", true},
		{"unquoted", head + " <<EOF\nbody\nEOF", false},
		{"double quoted tag", head + ` <<"EOF"` + "\nbody\nEOF", false},
		{"text after close", head + " <<'AQUAS_EOF'\nbody\nAQUAS_EOF\ngit push", false},
		{"early close", head + " <<'EOF'\nbody\nEOF\ngit push\nEOF", false},
		{"no close", head + " <<'EOF'\nbody", false},
		{"command not allowed", "cat <<'EOF'\nbody\nEOF", false},
		{"operator in head", head + "; git push <<'EOF'\nbody\nEOF", false},
	}
	for _, c := range cases {
		if d := Check(p, Call{Role: "human-gate", Tool: "Bash", Command: c.cmd}); d.Allow != c.want {
			t.Errorf("%s: Check = %v, want %v (%s)", c.name, d.Allow, c.want, d.Reason)
		}
	}
}
