// Auditor: lista las llamadas Bash del hilo principal que nombran python o backlog.json, con el comando completo.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var py = regexp.MustCompile(`\bpython`)
var pyInv = regexp.MustCompile(`(^|[;&|(]\s*|\s)(python3?|py)(\.exe)?\s+(-|\S+\.py|<<)`)
var bl = regexp.MustCompile(`backlog(-archive)?\.json`)

func main() {
	fs, _ := filepath.Glob(filepath.Join(os.Args[1], "D--Sillicon-Saint-AQUAS-Projects-aquas-harness*", "*.jsonl"))
	seen := map[string]bool{}
	for _, f := range fs {
		sid := filepath.Base(f)[:8]
		fh, _ := os.Open(f)
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<30)
		for sc.Scan() {
			var e struct {
				Type        string `json:"type"`
				IsSidechain bool   `json:"isSidechain"`
				Timestamp   string `json:"timestamp"`
				Message     struct {
					Content []struct {
						Type  string `json:"type"`
						ID    string `json:"id"`
						Name  string `json:"name"`
						Input struct {
							Command string `json:"command"`
						} `json:"input"`
					} `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(sc.Bytes(), &e) != nil || e.Type != "assistant" || e.IsSidechain {
				continue
			}
			for _, b := range e.Message.Content {
				if b.Type != "tool_use" || b.Name != "Bash" || seen[b.ID] {
					continue
				}
				seen[b.ID] = true
				c := strings.ReplaceAll(b.Input.Command, "\n", " ")
				trunc := "command=" + c
				if len(trunc) > 200 {
					trunc = trunc[:200]
				}
				fmt.Printf("%s\t%s\tpy=%v\tpyInv=%v\tpyTrunc=%v\tbl=%v\tblTrunc=%v\t%s\n", e.Timestamp, sid,
					py.MatchString(c), pyInv.MatchString(c), py.MatchString(trunc), bl.MatchString(c), bl.MatchString(trunc), c)
			}
		}
		fh.Close()
	}
}
