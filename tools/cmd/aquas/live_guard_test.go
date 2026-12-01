package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestRealAtlasGuardDecisions fija contra el atlas real del repositorio las decisiones del guardián que se probaron en vivo,
// con la entrada PreToolUse escrita en el código y la decisión esperada (deny o allow) por caso.
func TestRealAtlasGuardDecisions(t *testing.T) {
	cases := []struct {
		name  string
		agent string
		tool  string
		input string
		deny  bool
	}{
		{"human-gate cat backlog", "human-gate", "Bash", `{"command":"cat product/work/backlog.json"}`, true},
		{"human-gate backlog next", "human-gate", "Bash", `{"command":"go run ./tools/cmd/aquas backlog next"}`, false},
		{"implementer grep without path", "implementer", "Grep", `{"pattern":"TODO"}`, false},
		{"human-gate need build", "human-gate", "Bash", `{"command":"go run ./tools/cmd/aquas need build 138"}`, false},
		{"human-gate validate need", "human-gate", "Bash", `{"command":"go run ./tools/cmd/aquas validate need product/work/needs/138.json"}`, false},
		{"orchestrator validate result", "orchestrator", "Bash", `{"command":"go run ./tools/cmd/aquas validate result product/work/turns/20261130-230738/need138/result.json"}`, false},
		{"orchestrator write result", "orchestrator", "Write", `{"file_path":"product/work/turns/20261130-230738/need138/result.json","content":"{}"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := `{"hook_event_name":"PreToolUse","agent_type":"` + c.agent + `","tool_name":"` + c.tool + `","tool_input":` + c.input + `}`
			var out, errOut bytes.Buffer
			if got := run([]string{"hook", "-root", repoRoot, "-harness", "claude-code", "guard"}, strings.NewReader(in), &out, &errOut); got != 0 {
				t.Fatalf("guard(%s) exit = %d, want 0\nstderr: %s", in, got, errOut.String())
			}
			got := "allow"
			if strings.Contains(out.String(), `"permissionDecision":"deny"`) {
				got = "deny"
			}
			want := "allow"
			if c.deny {
				want = "deny"
			}
			if got != want {
				t.Errorf("guard(%s) = %q, want %q (salida %q)", in, got, want, out.String())
			}
		})
	}
}
