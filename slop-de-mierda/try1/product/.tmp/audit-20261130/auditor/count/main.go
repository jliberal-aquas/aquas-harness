// Extracción independiente del auditor: cuenta mensajes humanos y llamadas de herramientas.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type entry struct {
	Type          string          `json:"type"`
	UUID          string          `json:"uuid"`
	IsSidechain   bool            `json:"isSidechain"`
	IsMeta        bool            `json:"isMeta"`
	IsCompact     bool            `json:"isCompactSummary"`
	Timestamp     string          `json:"timestamp"`
	Cwd           string          `json:"cwd"`
	Entrypoint    string          `json:"entrypoint"`
	PromptSource  string          `json:"promptSource"`
	UserType      string          `json:"userType"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
	Message       struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type block struct {
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type row struct {
	ts, sid, proj, kind, cwd, ep, text string
	py, bl                             int
}

var pyRe = regexp.MustCompile(`(?i)\bpython3?\b|\bpy\s+-`)

func main() {
	root := os.Args[1]
	dirs, _ := filepath.Glob(filepath.Join(root, "D--Sillicon-Saint-AQUAS-Projects-aquas-harness*"))
	var rows []row
	files := 0
	seen := map[string]bool{}
	dups := 0
	for _, d := range dirs {
		fs, _ := filepath.Glob(filepath.Join(d, "*.jsonl"))
		for _, f := range fs {
			files++
			sid := strings.TrimSuffix(filepath.Base(f), ".jsonl")
			fh, _ := os.Open(f)
			sc := bufio.NewScanner(fh)
			sc.Buffer(make([]byte, 1<<20), 1<<30)
			cur := -1
			for sc.Scan() {
				var e entry
				if json.Unmarshal(sc.Bytes(), &e) != nil {
					continue
				}
				if e.IsSidechain {
					continue
				}
				if e.Type == "assistant" && cur >= 0 {
					var bs []block
					json.Unmarshal(e.Message.Content, &bs)
					for _, b := range bs {
						if b.Type != "tool_use" || b.Name != "Bash" && b.Name != "PowerShell" {
							continue
						}
						var in struct {
							Command string `json:"command"`
						}
						json.Unmarshal(b.Input, &in)
						if pyRe.MatchString(in.Command) {
							rows[cur].py++
						}
						if strings.Contains(in.Command, "backlog.json") {
							rows[cur].bl++
						}
					}
					continue
				}
				if e.Type != "user" || e.IsMeta || e.IsCompact {
					continue
				}
				text, toolRes := "", false
				var s string
				if json.Unmarshal(e.Message.Content, &s) == nil {
					text = s
				} else {
					var bs []block
					json.Unmarshal(e.Message.Content, &bs)
					for _, b := range bs {
						switch b.Type {
						case "tool_result":
							toolRes = true
						case "text":
							text += b.Text + "\n"
						case "image":
							text += "[image]"
						}
					}
				}
				if toolRes || (len(e.ToolUseResult) > 0 && string(e.ToolUseResult) != "null") {
					continue
				}
				t := strings.TrimSpace(text)
				if t == "" {
					continue
				}
				kind := "human"
				switch {
				case strings.HasPrefix(t, "<command-name>"), strings.HasPrefix(t, "<command-message>"):
					kind = "slash"
				case strings.HasPrefix(t, "<local-command"), strings.HasPrefix(t, "<system-reminder>"), strings.HasPrefix(t, "Caveat:"),
					strings.HasPrefix(t, "<bash-"), strings.HasPrefix(t, "<task-notification>"), strings.HasPrefix(t, "<user-prompt-submit-hook>"):
					kind = "wrapper"
				case strings.HasPrefix(t, "[Request interrupted"):
					kind = "interrupt"
				}
				if e.Entrypoint != "" && e.Entrypoint != "cli" && e.Entrypoint != "claude-vscode" && kind == "human" {
					kind = "human:" + e.Entrypoint
				}
				if seen[e.UUID] {
					dups++
					continue
				}
				seen[e.UUID] = true
				rows = append(rows, row{ts: e.Timestamp, sid: sid[:8], proj: filepath.Base(d), kind: kind, cwd: e.Cwd, ep: e.Entrypoint + "/" + e.PromptSource, text: t})
				cur = len(rows) - 1
				if kind == "wrapper" || kind == "interrupt" {
					// no abre un prompt nuevo para atribuir herramientas
				}
			}
			fh.Close()
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].ts < rows[j].ts })
	counts := map[string]int{}
	for _, r := range rows {
		counts[r.kind]++
		t := strings.ReplaceAll(r.text, "\n", " ")
		if len(t) > 90 {
			t = t[:90]
		}
		fmt.Printf("%s\t%s\t%s\t%s\tpy=%d\tbl=%d\t%s\t%s\n", r.ts, r.sid, r.kind, r.ep, r.py, r.bl, r.cwd, t)
	}
	fmt.Fprintln(os.Stderr, "files", files, "dups", dups, counts)
}
