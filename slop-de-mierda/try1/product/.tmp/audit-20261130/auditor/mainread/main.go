// Auditor: herramientas de lectura/edición usadas por el hilo principal, con el agente activo y si la llamada dio error.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fs, _ := filepath.Glob(filepath.Join(os.Args[1], "D--Sillicon-Saint-AQUAS-Projects-aquas-harness*", "*.jsonl"))
	for _, f := range fs {
		sid := filepath.Base(f)[:8]
		agent := "-"
		pending := map[string]string{}
		fh, _ := os.Open(f)
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<30)
		for sc.Scan() {
			var e struct {
				Type         string `json:"type"`
				AgentSetting string `json:"agentSetting"`
				IsSidechain  bool   `json:"isSidechain"`
				Timestamp    string `json:"timestamp"`
				Message      struct {
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(sc.Bytes(), &e) != nil {
				continue
			}
			if e.Type == "agent-setting" {
				agent = e.AgentSetting
				continue
			}
			if e.IsSidechain {
				continue
			}
			var bs []struct {
				Type      string          `json:"type"`
				ID        string          `json:"id"`
				Name      string          `json:"name"`
				ToolUseID string          `json:"tool_use_id"`
				IsError   bool            `json:"is_error"`
				Input     json.RawMessage `json:"input"`
			}
			if json.Unmarshal(e.Message.Content, &bs) != nil {
				continue
			}
			for _, b := range bs {
				if b.Type == "tool_use" {
					switch b.Name {
					case "Read", "Edit", "Grep", "Glob", "NotebookEdit", "MultiEdit":
						in := string(b.Input)
						if len(in) > 110 {
							in = in[:110]
						}
						pending[b.ID] = fmt.Sprintf("%s\t%s\tagent=%s\t%s\t%s", e.Timestamp, sid, agent, b.Name, strings.ReplaceAll(in, "\n", " "))
					}
				}
				if b.Type == "tool_result" {
					if p, ok := pending[b.ToolUseID]; ok {
						fmt.Printf("%s\terr=%v\n", p, b.IsError)
						delete(pending, b.ToolUseID)
					}
				}
			}
		}
		fh.Close()
	}
}
