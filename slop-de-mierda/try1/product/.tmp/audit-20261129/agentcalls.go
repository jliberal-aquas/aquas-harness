// agentcalls cuenta llamadas al modelo y tokens por agente en las transcripciones de Claude Code.
// Uso: go run agentcalls.go <carpeta-de-proyecto>...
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
	In int `json:"input_tokens"`
	CW int `json:"cache_creation_input_tokens"`
	CR int `json:"cache_read_input_tokens"`
	Out int `json:"output_tokens"`
}

type line struct {
	Type    string `json:"type"`
	Message struct {
		ID      string            `json:"id"`
		Usage   *usage            `json:"usage"`
		Content []json.RawMessage `json:"content"`
	} `json:"message"`
}

type meta struct {
	AgentType   string `json:"agentType"`
	Description string `json:"description"`
	Model       string `json:"model"`
	SpawnDepth  int    `json:"spawnDepth"`
}

type agent struct {
	file, kind, desc, model string
	depth, calls, tools   int
	ctx, cost             float64
}

// cost pondera como Opus: entrada 1, escritura de caché 1.25, lectura de caché 0.1, salida 5.
func cost(u usage) float64 {
	return float64(u.In) + 1.25*float64(u.CW) + 0.1*float64(u.CR) + 5*float64(u.Out)
}

func scan(path string) (calls, tools int, ctx, c float64) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	last := map[string]usage{}
	ntools := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<20), 64<<20)
	for sc.Scan() {
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Type != "assistant" || l.Message.Usage == nil {
			continue
		}
		last[l.Message.ID] = *l.Message.Usage
		n := 0
		for _, raw := range l.Message.Content {
			if strings.Contains(string(raw[:min(len(raw), 40)]), `"tool_use"`) {
				n++
			}
		}
		if n > ntools[l.Message.ID] {
			ntools[l.Message.ID] = n
		}
	}
	for id, u := range last {
		calls++
		tools += ntools[id]
		ctx += float64(u.In + u.CW + u.CR)
		c += cost(u)
	}
	return
}

func main() {
	var agents []agent
	for _, dir := range os.Args[1:] {
		mains, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
		for _, m := range mains {
			n, t, x, c := scan(m)
			agents = append(agents, agent{file: filepath.Base(m)[:8], kind: "main (human-gate/principal)", calls: n, tools: t, ctx: x, cost: c})
		}
		subs, _ := filepath.Glob(filepath.Join(dir, "*", "subagents", "*.jsonl"))
		for _, s := range subs {
			var md meta
			if b, err := os.ReadFile(strings.TrimSuffix(s, ".jsonl") + ".meta.json"); err == nil {
				_ = json.Unmarshal(b, &md)
			}
			if md.AgentType == "" {
				md.AgentType = "(sin meta)"
			}
			n, t, x, c := scan(s)
			sess := filepath.Base(filepath.Dir(filepath.Dir(s)))[:8]
			agents = append(agents, agent{file: sess, kind: md.AgentType, desc: md.Description, model: md.Model, depth: md.SpawnDepth, calls: n, tools: t, ctx: x, cost: c})
		}
	}
	type agg struct {
		n, calls, max, tools int
		ctx, cost             float64
	}
	by := map[string]*agg{}
	var total float64
	for _, a := range agents {
		g := by[a.kind]
		if g == nil {
			g = &agg{}
			by[a.kind] = g
		}
		g.n++
		g.calls += a.calls
		g.tools += a.tools
		g.ctx += a.ctx
		g.cost += a.cost
		g.max = max(g.max, a.calls)
		total += a.cost
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return by[keys[i]].cost > by[keys[j]].cost })
	fmt.Println("rol | instancias | llamadas | llamadas/instancia | máx | contexto medio/llamada | % costo")
	for _, k := range keys {
		g := by[k]
		fmt.Printf("%s | %d | %d | %.0f | %d | %.0fK | %.0f%%\n", k, g.n, g.calls, float64(g.calls)/float64(g.n), g.max, g.ctx/float64(max(g.calls, 1))/1000, 100*g.cost/total)
	}
	sort.Slice(agents, func(i, j int) bool { return agents[i].calls > agents[j].calls })
	fmt.Println("\n15 instancias con más llamadas:")
	for _, a := range agents[:min(15, len(agents))] {
		fmt.Printf("%s %s d%d %s llamadas=%d ctx=%.0fK %.1f%% :: %s\n", a.file, a.kind, a.depth, a.model, a.calls, a.ctx/float64(max(a.calls, 1))/1000, 100*a.cost/total, a.desc)
	}
}
