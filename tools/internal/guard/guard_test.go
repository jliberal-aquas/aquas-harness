package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// realPolicy arma la política con el atlas real del repositorio.
func realPolicy(t *testing.T) Policy {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", ".aquas-governance", "agents", "atlas.json"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPolicy(map[string][]byte{atlasKey: data})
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
	if d := Check(p, Call{Tool: "Bash"}); !d.Allow {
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
