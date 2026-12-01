// Programa desechable: migra backlog.json y backlog-archive.json al formato nuevo.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

type old struct {
	ID         int      `json:"id"`
	Type       string   `json:"type"`
	Initiative string   `json:"initiative"`
	Feature    string   `json:"feature"`
	Slice      string   `json:"slice"`
	CreatedAt  string   `json:"created_at"`
	Priority   int      `json:"priority"`
	Status     string   `json:"status"`
	Paths      []string `json:"paths"`
}

type row struct {
	ID         int    `json:"id"`
	Type       string `json:"type"`
	Initiative string `json:"initiative"`
	Feature    string `json:"feature"`
	Slice      string `json:"slice"`
	Turn       string `json:"turn"`
	Status     string `json:"status"`
}

var rank = map[string]int{"bug": 0, "inbox": 1, "certification": 2, "slice": 3}
var turnRe = regexp.MustCompile(`^product/work/turns/(\d{8}-\d{6})/turn\.json$`)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func convert(o old, open bool) row {
	r := row{ID: o.ID, Type: o.Type, Initiative: o.Initiative, Feature: o.Feature, Slice: o.Slice, Status: o.Status}
	if o.Type == "inbox" || o.Type == "bug" {
		for _, p := range o.Paths {
			if m := turnRe.FindStringSubmatch(p); m != nil {
				r.Turn = m[1]
			}
		}
		if r.Turn == "" {
			must(fmt.Errorf("fila %d sin ruta de turno", o.ID))
		}
		if open && r.Status == "paused" {
			r.Status = "pending"
		}
	}
	return r
}

func migrate(name string, open bool) {
	data, err := os.ReadFile(name)
	must(err)
	var olds []old
	must(json.Unmarshal(data, &olds))
	if open {
		slices.SortStableFunc(olds, func(a, b old) int {
			switch {
			case rank[a.Type] != rank[b.Type]:
				return rank[a.Type] - rank[b.Type]
			case a.Priority != b.Priority:
				return a.Priority - b.Priority
			case a.CreatedAt != b.CreatedAt:
				return strings.Compare(a.CreatedAt, b.CreatedAt)
			}
			return a.ID - b.ID
		})
	}
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, o := range olds {
		line, err := json.Marshal(convert(o, open))
		must(err)
		b.WriteString("  ")
		b.Write(line)
		if i < len(olds)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	must(os.WriteFile(name, b.Bytes(), 0o644))
}

func main() {
	migrate("product/work/backlog.json", true)
	migrate("product/work/backlog-archive.json", false)
}
