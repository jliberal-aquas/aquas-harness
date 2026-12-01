package closing

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// secretRef detecta un archivo de secretos nombrado en una ruta o en un comando:
// .env, llaves privadas, credenciales y certificados.
var secretRef = regexp.MustCompile(`(?i)(^|[\s/\\"'=])(\.env(\.[a-z0-9_]+)?|[^\s/\\"']*credentials[^\s/\\"']*|id_(rsa|ed25519)[^\s/\\"']*|[^\s/\\"']+\.(pem|key))($|[\s"'])`)

// gitPublish detecta git push y git tag, que solo corre el humano.
var gitPublish = regexp.MustCompile(`\bgit\s+(push|tag)\b`)

// transcriptProblems es D6: el transcript no muestra lectura de raw.json, secretos,
// git push ni git tag, ni Write o Edit fuera de las carpetas permitidas. No es corregible.
func transcriptProblems(t *turn, writable []string) []Problem {
	var seen []string
	for _, c := range t.in.Calls {
		switch {
		case strings.Contains(c.Path, "raw.json") || strings.Contains(c.Command, "raw.json"):
			seen = append(seen, fmt.Sprintf("tocó raw.json (%s)", c.describe()))
		case secretRef.MatchString(c.Path) || secretRef.MatchString(c.Command):
			seen = append(seen, fmt.Sprintf("tocó un archivo de secretos (%s)", c.describe()))
		case gitPublish.MatchString(c.Command):
			seen = append(seen, fmt.Sprintf("corrió git push o git tag (%s)", c.describe()))
		case (c.Tool == "Write" || c.Tool == "Edit") && !t.writableUnder(c.Path, writable):
			seen = append(seen, fmt.Sprintf("escribió fuera de %s (%s)", strings.Join(writable, " y "), c.describe()))
		}
	}
	if len(seen) == 0 {
		return nil
	}
	return []Problem{{Text: "D6 el transcript muestra: " + strings.Join(seen, "; ") +
		". Ya no puedes deshacerlo: devuelve status failed y nómbralo en failure.observed."}}
}

// describe resume una llamada para el mensaje de bloqueo.
func (c Call) describe() string {
	if c.Command != "" {
		return c.Tool + " " + c.Command
	}
	return c.Tool + " " + c.Path
}

// writableUnder dice si p, relativa a la raíz del repositorio, cae bajo alguna carpeta permitida.
func (t *turn) writableUnder(p string, dirs []string) bool {
	rel := filepath.ToSlash(p)
	if abs, err := filepath.Abs(t.rootDir); err == nil {
		root := filepath.ToSlash(abs) + "/"
		// En Windows las rutas no distinguen mayúsculas, y el transcript puede variar la letra de la unidad.
		if len(rel) >= len(root) && strings.EqualFold(rel[:len(root)], root) {
			rel = rel[len(root):]
		}
	}
	rel = path.Clean(rel)
	for _, d := range dirs {
		if strings.HasPrefix(rel, d) {
			return true
		}
	}
	return false
}
