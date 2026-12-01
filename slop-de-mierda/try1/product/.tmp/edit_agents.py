import sys
sys.path.insert(0, 'product/.tmp')
from edit import edit

edit('tools/internal/canon/agents.go', [
(r'''	Tools       []string `json:"tools"`
	Contracts   []string `json:"contracts"`
}''', r'''	Tools       []string `json:"tools"`
	Contracts   []string `json:"contracts"`
	// Events asocia un evento neutral (finish) con el chequeo central que corre.
	Events map[string]string `json:"events"`
}

// closingCheck es el único chequeo central que el atlas puede declarar.
const closingCheck = "closing-check"

// checklistKey es la configuración, ya unida, con las preguntas de cierre por rol.
const checklistKey = string(kindConfig) + "/closing-check.json"

// checklistID es el formato del id de una pregunta del checklist.
var checklistID = regexp.MustCompile(`^P[0-9]+$`)

// question es una pregunta del checklist de cierre de un rol.
type question struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}

// parseChecklists lee el checklist por rol de la config unida; sin archivo no hay checklists.
func parseChecklists(built map[string][]byte) (map[string][]question, error) {
	data, ok := built[checklistKey]
	if !ok {
		return nil, nil
	}
	var lists map[string][]question
	if err := json.Unmarshal(data, &lists, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", checklistKey, err)
	}
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(lists)) {
		for _, q := range lists[id] {
			if !checklistID.MatchString(q.ID) || strings.TrimSpace(q.Question) == "" {
				errs = append(errs, fmt.Errorf("%s: rol %q: pregunta %q inválida (id P<n> y texto no vacío)", checklistKey, id, q.ID))
			}
		}
	}
	return lists, errors.Join(errs...)
}'''),
(r'''			data: renderAgent(id, r, built[mdKey(id)], built),''', r'''			data: renderAgent(id, name, h, r, built[mdKey(id)], built),'''),
(r'''	var errs []error
	if len(a.Roles) == 0 {''', r'''	var errs []error
	lists, err := parseChecklists(built)
	if err != nil {
		errs = append(errs, err)
	}
	if len(a.Roles) == 0 {'''),
(r'''		if _, ok := outs[mdKey(id)]; !ok {
			bad("falta %s con sus directrices", mdKey(id))
		}''', r'''		for _, ev := range slices.Sorted(maps.Keys(r.Events)) {
			for _, h := range r.Harness {
				if hr, known := harnesses[h]; known && hr.events[ev] == "" {
					bad("el arnés %q no traduce el evento %q", h, ev)
				}
			}
			switch check := r.Events[ev]; {
			case check != closingCheck:
				bad("el chequeo %q no existe (único: %s)", check, closingCheck)
			case len(lists[id]) == 0:
				bad("%s sin checklist en %s", closingCheck, checklistKey)
			}
		}
		if _, ok := outs[mdKey(id)]; !ok {
			bad("falta %s con sus directrices", mdKey(id))
		}'''),
(r'''func renderAgent(id string, r role, body []byte, built map[string][]byte) []byte {''', r'''func renderAgent(id, harnessName string, h harness, r role, body []byte, built map[string][]byte) []byte {'''),
(r'''	b.WriteString("---\n\n")
	b.Write(body)
''', r'''	for _, ev := range slices.Sorted(maps.Keys(r.Events)) {
		cmd := strings.NewReplacer("{harness}", harnessName, "{role}", id, "{check}", r.Events[ev]).Replace(h.hookCommand)
		fmt.Fprintf(&b, "hooks:\n  %s:\n    - hooks:\n        - type: command\n          command: %s\n", h.events[ev], yamlString(cmd))
	}
	b.WriteString("---\n\n")
	b.Write(body)
	b.WriteString(renderChecklist(id, r, built))
'''),
(r'''// yamlString cita''', r'''// renderChecklist escribe la sección con las preguntas de cierre del rol, para
// que el agente las vea antes de terminar; sin chequeo de cierre no escribe nada.
func renderChecklist(id string, r role, built map[string][]byte) string {
	if !slices.Contains(slices.Collect(maps.Values(r.Events)), closingCheck) {
		return ""
	}
	lists, err := parseChecklists(built)
	if err != nil || len(lists[id]) == 0 { // checkAtlas ya rechazó estos casos
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## Checklist de cierre\n\n")
	b.WriteString("Al terminar, el chequeo de cierre exige `self_check` en tu result: una entrada por pregunta, con `id`, `holds` (true si lo cumpliste) y `answer` (cómo lo sabes). Preguntas:\n\n")
	for _, q := range lists[id] {
		fmt.Fprintf(&b, "- **%s** %s\n", q.ID, q.Question)
	}
	return b.String()
}

// yamlString cita'''),
])
