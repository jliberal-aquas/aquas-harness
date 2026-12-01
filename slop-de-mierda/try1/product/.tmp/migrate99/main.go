// Programa desechable de la migracion de S5 (turn-gate): no se commitea en tools/.
// Se corre desde la raiz del repositorio: go run ./product/.tmp/migrate99
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const layout = "2006-01-02T15:04:05Z"

type Item struct {
	ID         int    `json:"id"`
	Type       string `json:"type"`
	Initiative string `json:"initiative"`
	Feature    string `json:"feature"`
	Slice      string `json:"slice"`
	Turn       string `json:"turn"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	Priority   int    `json:"priority,omitempty"`
	Path       string `json:"path"`
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// line es la identidad de una fila sin fechas, priority ni path.
func line(it Item) string {
	return fmt.Sprintf("%d|%s|%s|%s|%s|%s|%s", it.ID, it.Type, it.Initiative, it.Feature, it.Slice, it.Turn, it.Status)
}

// key: un slice se identifica por feature y slice; el resto por id.
func key(it Item, byID bool) string {
	if it.Type == "slice" && !byID {
		return "S|" + it.Feature + "|" + it.Slice
	}
	return "id|" + strconv.Itoa(it.ID)
}

func git(args ...string) ([]byte, error) {
	return exec.Command("git", args...).Output()
}

func readRows(path string) []Item {
	data, err := os.ReadFile(path)
	must(err)
	var rows []Item
	must(json.Unmarshal(data, &rows))
	return rows
}

type snapshot struct {
	when string
	rows []Item
}

func history(files []string) []snapshot {
	out, err := git(append([]string{"log", "--reverse", "--format=%H %cI", "--"}, files...)...)
	must(err)
	var snaps []snapshot
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(l)
		t, err := time.Parse(time.RFC3339, f[1])
		must(err)
		var all []Item
		for _, file := range files {
			data, err := git("show", f[0]+":"+file)
			if err != nil {
				continue
			}
			var rows []Item
			if json.Unmarshal(data, &rows) != nil {
				fmt.Fprintf(os.Stderr, "aviso: %s:%s no parsea, se omite\n", f[0][:7], file)
				continue
			}
			all = append(all, rows...)
		}
		snaps = append(snaps, snapshot{t.UTC().Format(layout), all})
	}
	return snaps
}

func pathOf(it Item) string {
	switch it.Type {
	case "inbox":
		return "product/work/turns/" + it.Turn + "/raw.json"
	case "bug":
		return "product/work/turns/" + it.Turn + "/turn.json"
	}
	return "product/work/initiatives/" + it.Initiative + "/features/" + it.Feature + "/feature.json"
}

func marshalRows(rows []Item) []byte {
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, it := range rows {
		l, err := json.Marshal(it)
		must(err)
		b.WriteString("  ")
		b.Write(l)
		if i < len(rows)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	return b.Bytes()
}

type featureFile struct {
	path string
	name string
	raw  string
	doc  struct {
		DependsOn        []string `json:"depends_on"`
		IntegrationTests []string `json:"integration_tests"`
		Slices           []struct {
			ID            string `json:"id"`
			TurnPath      string `json:"turn_path"`
			Certification bool   `json:"certification"`
		} `json:"slices"`
	}
	certID string
}

func encodeNoEscape(v any) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("    ", "  ")
	must(e.Encode(v))
	return strings.TrimRight(b.String(), "\n")
}

func main() {
	now := time.Now().UTC().Format(layout)
	files := []string{"product/work/backlog.json", "product/work/backlog-archive.json"}
	open := readRows(files[0])
	archive := readRows(files[1])
	snaps := history(files)

	// (a) feature.json
	paths, err := filepath.Glob("product/work/initiatives/*/features/*/feature.json")
	must(err)
	feats := map[string]*featureFile{}
	for _, p := range paths {
		ff := &featureFile{path: p}
		parts := strings.Split(filepath.ToSlash(p), "/")
		ff.name = parts[5]
		data, err := os.ReadFile(p)
		must(err)
		ff.raw = string(data)
		must(json.Unmarshal(data, &ff.doc))
		feats[ff.name] = ff
	}
	for _, ff := range feats {
		for _, s := range ff.doc.Slices {
			if s.Certification {
				ff.certID = s.ID
			}
		}
		last := ff.doc.Slices[len(ff.doc.Slices)-1]
		if ff.certID != "" {
			continue
		}
		if ff.name == "turn-gate" {
			ff.certID = "S6"
			old := `"goal": "Certificar la feature turn-gate`
			if strings.Count(ff.raw, old) != 1 {
				must(fmt.Errorf("turn-gate S6: no encuentro el goal"))
			}
			ff.raw = strings.Replace(ff.raw, old, "\"certification\": true,\r\n      "+old, 1)
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(last.ID, "S"))
		must(err)
		ff.certID = "S" + strconv.Itoa(n+1)
		scope := []string{filepath.ToSlash(ff.path)}
		var crit []map[string]string
		for i, t := range ff.doc.IntegrationTests {
			crit = append(crit, map[string]string{"id": "AC" + strconv.Itoa(i+1), "criterion": "Pasa " + t})
		}
		var s any
		goal := "Certificar la feature " + ff.name + ": el architect la revisa completa contra design, qa corre en modo adversarial sus integration_tests y el auditor cierra."
		outScope := []string{"Cambiar código, documentos o feature.json: cada fallo entra como bug del slice dueño del criterio roto"}
		if strings.Contains(ff.raw, "\n      \"id\": \""+last.ID+"\"") {
			s = struct {
				ID            string              `json:"id"`
				Certification bool                `json:"certification"`
				TurnPath      string              `json:"turn_path"`
				Goal          string              `json:"goal"`
				ScopeIn       []string            `json:"scope_in"`
				ScopeOut      []string            `json:"scope_out"`
				Criteria      []map[string]string `json:"acceptance_criteria"`
				Tests         []string            `json:"tests"`
			}{ff.certID, true, last.TurnPath, goal, scope, outScope, crit, ff.doc.IntegrationTests}
		} else {
			s = map[string]any{"id": ff.certID, "certification": true, "turn_path": last.TurnPath, "goal": goal,
				"scope_in": scope, "scope_out": outScope, "acceptance_criteria": crit, "tests": ff.doc.IntegrationTests}
		}
		block := strings.ReplaceAll(encodeNoEscape(s), "\n", "\r\n")
		tail := "\r\n  ]\r\n}"
		if !strings.HasSuffix(ff.raw, tail) {
			must(fmt.Errorf("%s: cola inesperada", ff.path))
		}
		ff.raw = strings.TrimSuffix(ff.raw, tail) + ",\r\n    " + block + tail
	}
	for _, ff := range feats {
		must(os.WriteFile(ff.path, []byte(ff.raw), 0o644))
	}

	// (b) certification archivadas -> slice
	converted := map[int]bool{}
	for i := range archive {
		if archive[i].Type == "certification" {
			archive[i].Type = "slice"
			archive[i].Slice = feats[archive[i].Feature].certID
			converted[archive[i].ID] = true
		}
	}

	// (c) fila pending del slice de certificacion tras la ultima fila abierta de cada feature
	nextID := 0
	for _, r := range append(slices.Clone(open), archive...) {
		nextID = max(nextID, r.ID)
	}
	lastIdx := map[string]int{}
	for i, r := range open {
		lastIdx[r.Feature] = i
	}
	var merged []Item
	inserted := map[int]bool{}
	for i, r := range open {
		merged = append(merged, r)
		if lastIdx[r.Feature] == i {
			nextID++
			merged = append(merged, Item{ID: nextID, Type: "slice", Initiative: r.Initiative, Feature: r.Feature,
				Slice: feats[r.Feature].certID, Status: "pending"})
			inserted[nextID] = true
		}
	}
	open = merged

	// (d) path, (e) fechas, (f) priority
	fill := func(rows []Item) {
		for i := range rows {
			it := &rows[i]
			it.Path = pathOf(*it)
			it.CreatedAt, it.UpdatedAt = now, now
			if inserted[it.ID] {
				continue
			}
			k := key(*it, converted[it.ID])
			created, updated, streak := "", "", false
			for _, sn := range snaps {
				same := false
				for _, h := range sn.rows {
					if key(h, converted[it.ID]) != k {
						continue
					}
					if created == "" {
						created = sn.when
						if h.CreatedAt != "" {
							if t, err := time.Parse(time.RFC3339, h.CreatedAt); err == nil {
								created = t.UTC().Format(layout)
							}
						}
					}
					if line(h) == line(*it) {
						same = true
					}
				}
				if same && !streak {
					streak, updated = true, sn.when
				} else if !same {
					streak = false
				}
			}
			if created != "" {
				it.CreatedAt = created
			}
			if streak {
				it.UpdatedAt = updated
			}
		}
	}
	fill(open)
	fill(archive)
	for i := range open {
		open[i].Priority = i + 1
	}
	for i := range archive {
		archive[i].Priority = 0
	}
	must(os.WriteFile(files[0], marshalRows(open), 0o644))
	must(os.WriteFile(files[1], marshalRows(archive), 0o644))
	fmt.Printf("migrado: %d abiertas, %d archivadas, ultimo id %d, hora %s\n", len(open), len(archive), nextID, now)
}
