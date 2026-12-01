// principal cuenta, por sesión principal y día, qué herramientas usó en cada llamada.
// Uso: go run principal.go <AAAA-MM-DD> <archivo.jsonl>...
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	day := os.Args[1]
	for _, p := range os.Args[2:] {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		ids := map[string]bool{}
		n := map[string]int{}
		agent := ""
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64<<20), 64<<20)
		for sc.Scan() {
			var l struct {
				Type, Timestamp, AgentSetting string
				Message                      struct {
					ID      string            `json:"id"`
					Content []json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(sc.Bytes(), &l) != nil || !strings.HasPrefix(l.Timestamp, day) {
				continue
			}
			if l.AgentSetting != "" {
				agent = l.AgentSetting
			}
			if l.Type != "assistant" {
				continue
			}
			ids[l.Message.ID] = true
			for _, c := range l.Message.Content {
				var t struct{ Type, Name string }
				if json.Unmarshal(c, &t) == nil {
					if t.Type == "tool_use" {
						n[t.Name]++
					}
				}
			}
		}
		f.Close()
		if len(ids) == 0 {
			continue
		}
		ks := []string{}
		for k := range n {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool { return n[ks[i]] > n[ks[j]] })
		parts := []string{}
		for _, k := range ks {
			parts = append(parts, fmt.Sprintf("%s=%d", strings.TrimPrefix(k, "mcp__ccd_turn__"), n[k]))
		}
		fmt.Printf("%s agent=%q llamadas=%d :: %s\n", filepath.Base(p)[:8], agent, len(ids), strings.Join(parts, " "))
	}
}
