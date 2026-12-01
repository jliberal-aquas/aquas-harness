// Auditor: busca mensajes humanos que solo existan como queue-operation o attachment queued_command.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func norm(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 60 {
		s = s[:60]
	}
	return s
}

func main() {
	fs, _ := filepath.Glob(filepath.Join(os.Args[1], "D--Sillicon-Saint-AQUAS-Projects-aquas-harness*", "*.jsonl"))
	for _, f := range fs {
		sid := filepath.Base(f)[:8]
		user := map[string]int{}
		type q struct{ ts, text, src string }
		var qs []q
		fh, _ := os.Open(f)
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<30)
		for sc.Scan() {
			var e map[string]any
			if json.Unmarshal(sc.Bytes(), &e) != nil {
				continue
			}
			ts, _ := e["timestamp"].(string)
			switch e["type"] {
			case "queue-operation":
				if e["operation"] == "enqueue" {
					if c, ok := e["content"].(string); ok {
						qs = append(qs, q{ts, c, "enqueue"})
					}
				}
			case "attachment":
				a, _ := e["attachment"].(map[string]any)
				if a != nil && a["type"] == "queued_command" {
					if sc, _ := e["isSidechain"].(bool); sc {
						continue
					}
					p, _ := a["prompt"].(string)
					if p == "" {
						b, _ := json.Marshal(a["prompt"])
						p = string(b)
					}
					qs = append(qs, q{ts, p, "attach:" + fmt.Sprint(a["commandMode"])})
				}
			case "user":
				if sc, _ := e["isSidechain"].(bool); sc {
					continue
				}
				m, _ := e["message"].(map[string]any)
				switch c := m["content"].(type) {
				case string:
					user[norm(c)]++
				case []any:
					for _, b := range c {
						bm, _ := b.(map[string]any)
						if bm["type"] == "text" {
							t, _ := bm["text"].(string)
							user[norm(t)]++
						}
					}
				}
			}
		}
		fh.Close()
		for _, x := range qs {
			n := norm(x.text)
			if strings.HasPrefix(n, "<task-notification>") || strings.Contains(n, "task-notification") {
				continue
			}
			if user[n] == 0 {
				fmt.Printf("SOLO-COLA\t%s\t%s\t%s\t%s\n", sid, x.ts, x.src, n)
			}
		}
	}
}
