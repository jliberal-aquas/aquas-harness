// usermsgs extrae, en orden, los mensajes escritos por el humano en las sesiones principales.
// Uso: go run usermsgs.go <carpeta-de-proyecto>... > user-messages.md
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

type msg struct{ ts, sess, text string }

func main() {
	var out []msg
	for _, dir := range os.Args[1:] {
		files, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
		for _, f := range files {
			fh, err := os.Open(f)
			if err != nil {
				continue
			}
			sc := bufio.NewScanner(fh)
			sc.Buffer(make([]byte, 64<<20), 64<<20)
			for sc.Scan() {
				var l struct {
					Type      string `json:"type"`
					IsMeta    bool   `json:"isMeta"`
					Timestamp string `json:"timestamp"`
					Message   struct {
						Content json.RawMessage `json:"content"`
					} `json:"message"`
				}
				if json.Unmarshal(sc.Bytes(), &l) != nil || l.Type != "user" || l.IsMeta {
					continue
				}
				text := ""
				var s string
				if json.Unmarshal(l.Message.Content, &s) == nil {
					text = s
				} else {
					var parts []struct{ Type, Text string }
					if json.Unmarshal(l.Message.Content, &parts) == nil {
						for _, p := range parts {
							if p.Type == "text" {
								text += p.Text
							}
						}
					}
				}
				t := strings.TrimSpace(text)
				// Fuera: avisos del sistema, salidas de comandos y notificaciones de tareas.
				if t == "" || strings.HasPrefix(t, "<") || strings.HasPrefix(t, "[Request interrupted") || strings.HasPrefix(t, "Caveat:") {
					continue
				}
				out = append(out, msg{l.Timestamp, filepath.Base(f)[:8], t})
			}
			fh.Close()
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ts < out[j].ts })
	for i, m := range out {
		fmt.Printf("## U%d · %s · sesión %s\n%s\n\n", i+1, m.ts[:19], m.sess, m.text)
	}
}
