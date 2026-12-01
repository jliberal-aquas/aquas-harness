// day mide, para un día UTC, cada agente de las transcripciones: llamadas, tools, errores de tool y tokens.
// Uso: go run day.go <AAAA-MM-DD> <carpeta-de-proyecto>...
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

type usage struct {
	In  int `json:"input_tokens"`
	CW  int `json:"cache_creation_input_tokens"`
	CR  int `json:"cache_read_input_tokens"`
	Out int `json:"output_tokens"`
}

type row struct {
	sess, role, desc                     string
	calls, tools, errs                   int
	start, in, cw, cr, out               int
	toolN                                map[string]int
}

func scan(path, day string) row {
	r := row{toolN: map[string]int{}}
	f, err := os.Open(path)
	if err != nil {
		return r
	}
	defer f.Close()
	last := map[string]usage{}
	first, firstTS := "", "~"
	tools := map[string][]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<20), 64<<20)
	for sc.Scan() {
		b := sc.Bytes()
		var l struct {
			Type, Timestamp string
			Message         struct {
				ID      string            `json:"id"`
				Usage   *usage            `json:"usage"`
				Content []json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(b, &l) != nil || !strings.HasPrefix(l.Timestamp, day) {
			continue
		}
		if l.Type == "user" {
			r.errs += strings.Count(string(b), `"is_error":true`)
			continue
		}
		if l.Type != "assistant" || l.Message.Usage == nil {
			continue
		}
		last[l.Message.ID] = *l.Message.Usage
		if l.Timestamp < firstTS {
			firstTS, first = l.Timestamp, l.Message.ID
		}
		for _, c := range l.Message.Content {
			var t struct{ Type, Name string }
			if json.Unmarshal(c, &t) == nil && t.Type == "tool_use" {
				tools[l.Message.ID] = append(tools[l.Message.ID], t.Name)
			}
		}
	}
	for id, u := range last {
		r.calls++
		r.in += u.In
		r.cw += u.CW
		r.cr += u.CR
		r.out += u.Out
		for _, n := range tools[id] {
			r.tools++
			r.toolN[n]++
		}
	}
	if u, ok := last[first]; ok {
		r.start = u.In + u.CW + u.CR
	}
	return r
}

// usd usa los precios por millón de Opus 5.5 que se pasen por entorno; sin ellos, solo tokens.
func main() {
	day := os.Args[1]
	var rows []row
	for _, dir := range os.Args[2:] {
		mains, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
		for _, m := range mains {
			r := scan(m, day)
			r.sess, r.role = filepath.Base(m)[:8], "PRINCIPAL"
			rows = append(rows, r)
		}
		subs, _ := filepath.Glob(filepath.Join(dir, "*", "subagents", "*.jsonl"))
		for _, s := range subs {
			var md struct{ AgentType, Description string }
			if b, err := os.ReadFile(strings.TrimSuffix(s, ".jsonl") + ".meta.json"); err == nil {
				_ = json.Unmarshal(b, &md)
			}
			r := scan(s, day)
			r.sess = filepath.Base(filepath.Dir(filepath.Dir(s)))[:8]
			r.role, r.desc = md.AgentType, md.Description
			if r.role == "" {
				r.role = "(sin meta)"
			}
			rows = append(rows, r)
		}
	}
	type agg struct{ n, calls, tools, errs, in, cw, cr, out int }
	by := map[string]*agg{}
	var T agg
	toolsAll, errsBy := map[string]int{}, map[string]int{}
	for _, r := range rows {
		if r.calls == 0 {
			continue
		}
		g := by[r.role]
		if g == nil {
			g = &agg{}
			by[r.role] = g
		}
		for _, p := range []*agg{g, &T} {
			p.n++
			p.calls += r.calls
			p.tools += r.tools
			p.errs += r.errs
			p.in += r.in
			p.cw += r.cw
			p.cr += r.cr
			p.out += r.out
		}
		for k, v := range r.toolN {
			toolsAll[k] += v
		}
		errsBy[r.role] += r.errs
	}
	fmt.Printf("DÍA %s · instancias=%d llamadas=%d tools=%d errores_tool=%d · entrada=%d salida=%d cache_w=%d cache_r=%d\n\n", day, T.n, T.calls, T.tools, T.errs, T.in, T.out, T.cw, T.cr)
	keys := []string{}
	for k := range by {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return by[keys[i]].cr > by[keys[j]].cr })
	fmt.Println("rol | instancias | llamadas | llamadas/inst | errores tool | salida | cache_w | cache_r | % cache_r")
	for _, k := range keys {
		g := by[k]
		fmt.Printf("%s | %d | %d | %.0f | %d | %d | %d | %d | %.0f%%\n", k, g.n, g.calls, float64(g.calls)/float64(g.n), g.errs, g.out, g.cw, g.cr, 100*float64(g.cr)/float64(T.cr))
	}
	fmt.Println("\nherramientas más llamadas:")
	tk := []string{}
	for k := range toolsAll {
		tk = append(tk, k)
	}
	sort.Slice(tk, func(i, j int) bool { return toolsAll[tk[i]] > toolsAll[tk[j]] })
	for _, k := range tk[:min(10, len(tk))] {
		fmt.Printf("  %s %d\n", k, toolsAll[k])
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].calls > rows[j].calls })
	fmt.Println("\n12 instancias con más llamadas:")
	for _, r := range rows[:min(12, len(rows))] {
		fmt.Printf("  %s %s llamadas=%d errores=%d arranque=%dK cache_r=%dK :: %s\n", r.sess, r.role, r.calls, r.errs, r.start/1000, r.cr/1000, r.desc)
	}
}
