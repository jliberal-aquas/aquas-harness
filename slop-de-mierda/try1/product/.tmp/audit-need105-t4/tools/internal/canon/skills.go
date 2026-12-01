package canon

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// skillsAtlasKey es el atlas de skills ya unido: la única fuente de la cabecera
// de cada skill. Cada capa aporta solo las instrucciones (SKILL.md sin cabecera).
const skillsAtlasKey = string(kindSkills) + "/atlas.json"

// skillFile es el nombre del archivo de instrucciones de una skill en cada capa.
const skillFile = "SKILL.md"

// skillsAtlas es la lista de cabeceras de skills, por nombre.
type skillsAtlas struct {
	Skills map[string]skillHeader `json:"skills"`
}

// skillHeader es lo que va en la cabecera de un SKILL.md compilado.
type skillHeader struct {
	Description string `json:"description"`
	WhenToUse   string `json:"when_to_use"`
}

// joinsLayers dice si un archivo de skills se une entre capas: las instrucciones
// y el atlas se unen; los demás archivos de la skill se copian de una sola capa.
func joinsLayers(k kind, rel string) bool {
	return k == kindSkills && (rel == "atlas.json" || (path.Base(rel) == skillFile && path.Dir(rel) != "."))
}

// addSkillHeaders antepone la cabecera del atlas a cada SKILL.md ya unido. Una
// skill sin cabecera, o una cabecera sin skill, es error; reúne todos los problemas.
func addSkillHeaders(outs map[string]*output, built map[string][]byte) error {
	var skills []string // claves «skills/<nombre>/SKILL.md»
	for k, o := range outs {
		if o.kind == kindSkills && path.Base(o.rel) == skillFile && path.Dir(o.rel) != "." {
			skills = append(skills, k)
		}
	}
	slices.Sort(skills)

	var a skillsAtlas
	if data, ok := built[skillsAtlasKey]; ok {
		if err := json.Unmarshal(data, &a, json.RejectUnknownMembers(true)); err != nil {
			return fmt.Errorf("%s: %w", skillsAtlasKey, err)
		}
	}
	var errs []error
	for _, k := range skills {
		name := path.Dir(outs[k].rel)
		h, ok := a.Skills[name]
		switch {
		case !ok:
			errs = append(errs, fmt.Errorf("la skill %q no tiene cabecera en %s", name, skillsAtlasKey))
		case strings.TrimSpace(h.Description) == "":
			errs = append(errs, fmt.Errorf("%s: la skill %q no tiene description", skillsAtlasKey, name))
		default:
			var b bytes.Buffer
			fmt.Fprintf(&b, "---\nname: %s\ndescription: %s\n", name, yamlString(h.Description))
			if h.WhenToUse != "" {
				fmt.Fprintf(&b, "when_to_use: %s\n", yamlString(h.WhenToUse))
			}
			b.WriteString("---\n\n")
			b.Write(built[k])
			built[k] = b.Bytes()
		}
	}
	for _, name := range slices.Sorted(maps.Keys(a.Skills)) {
		if _, ok := outs[path.Join(string(kindSkills), name, skillFile)]; !ok {
			errs = append(errs, fmt.Errorf("%s: la skill %q no existe en ninguna capa", skillsAtlasKey, name))
		}
	}
	return errors.Join(errs...)
}
