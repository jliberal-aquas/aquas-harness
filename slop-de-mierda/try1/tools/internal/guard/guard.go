// Package guard decide si un agente puede usar una herramienta antes de que actúe.
// Trabaja con datos en memoria: el adaptador de cada arnés traduce la llamada y la respuesta.
package guard

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// atlasKey es la clave del atlas dentro del canon ya unido.
const atlasKey = "agents/atlas.json"

// settingsKey es la configuración del entorno dentro del canon ya unido; de ella sale el root.
const settingsKey = "config/settings.json"

// Call es una llamada a herramienta en formato neutral.
type Call struct {
	Role         string // agent_type del arnés; vacío si es la sesión principal
	Tool         string
	Command      string
	Path         string
	SubagentType string
	Glob         string // filtro glob de Grep
	Flow         bool   // herramienta de flujo del arnés (la marca el adaptador)
}

// Decision es la respuesta del guardián; Reason solo viene si se niega.
type Decision struct {
	Allow  bool
	Reason string
}

// Policy es lo que el guardián lee del atlas y de la configuración: el agente por defecto, el root y, por rol, sus listas.
type Policy struct {
	defaultAgent string
	root         string   // root de config/settings.json
	aquasOnly    []string // globs que ningún agente escribe
	secrets      []string // globs que ningún agente lee
	roles        map[string]roleRules
}

// roleRules son las listas cerradas de un rol.
type roleRules struct {
	Tools  []string `json:"tools"`
	Bash   []string `json:"bash"`
	Agents []string `json:"agents"`
	Write  []string `json:"write"`
}

// NewPolicy lee la política del atlas del canon unido; sin atlas legible no hay política.
func NewPolicy(merged map[string][]byte) (Policy, error) {
	data, ok := merged[atlasKey]
	if !ok {
		return Policy{}, fmt.Errorf("falta %s en el canon", atlasKey)
	}
	var a struct {
		DefaultAgent string               `json:"default_agent"`
		Roles        map[string]roleRules `json:"roles"`
		AquasOnly    []string             `json:"aquas_only"`
		Secrets      []string             `json:"secrets"`
	}
	if err := json.Unmarshal(data, &a); err != nil {
		return Policy{}, fmt.Errorf("%s: %w", atlasKey, err)
	}
	if _, ok := a.Roles[a.DefaultAgent]; !ok {
		return Policy{}, fmt.Errorf("%s: default_agent %q no es un rol", atlasKey, a.DefaultAgent)
	}
	var s struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(merged[settingsKey], &s); err != nil {
		return Policy{}, fmt.Errorf("%s: %w", settingsKey, err)
	}
	if s.Root == "" {
		return Policy{}, fmt.Errorf("%s: falta un root legible", settingsKey)
	}
	return Policy{defaultAgent: a.DefaultAgent, root: s.Root, aquasOnly: a.AquasOnly, secrets: a.Secrets, roles: a.Roles}, nil
}

// Check decide la llamada: rol fuera del roster niega todo; la herramienta de flujo pasa; Bash solo con un comando de su lista;
// una herramienta fuera de la lista del rol se niega; Agent se limita a los tipos del rol.
func Check(p Policy, c Call) Decision {
	role := c.Role
	if role == "" {
		role = p.defaultAgent
	}
	r, ok := p.roles[role]
	if !ok {
		return deny("el agente %q no pertenece al roster; los agentes permitidos son: %s", role, list(slices.Sorted(maps.Keys(p.roles))))
	}
	if c.Flow {
		return Decision{Allow: true}
	}
	if !slices.Contains(r.Tools, c.Tool) {
		return deny("%s no puede usar %s; sus herramientas son: %s", role, c.Tool, list(r.Tools))
	}
	if c.Tool == "Bash" {
		return checkBash(role, r.Bash, c.Command)
	}
	switch c.Tool {
	case "Write", "Edit":
		return p.checkWrite(role, r.Write, c.Path)
	case "Read":
		return p.checkRead(role, c.Path)
	case "Grep":
		return p.checkGrep(role, c.Path, c.Glob)
	}
	if c.Tool == "Agent" && !slices.Contains(r.Agents, c.SubagentType) {
		return deny("%s no puede lanzar el subagente %q; sus subagentes son: %s", role, c.SubagentType, list(r.Agents))
	}
	return Decision{Allow: true}
}

// deny arma una negación con su motivo.
func deny(format string, args ...any) Decision {
	return Decision{Reason: fmt.Sprintf(format, args...)}
}

// list une una lista para un motivo; una lista vacía dice «ninguno».
func list(items []string) string {
	if len(items) == 0 {
		return "ninguno"
	}
	return strings.Join(items, ", ")
}
