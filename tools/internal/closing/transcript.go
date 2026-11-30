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

// gitPublish detecta git push y git tag, que solo corre el humano; se aplica al texto fuera de comillas.
var gitPublish = regexp.MustCompile(`\bgit\s+(push|tag)\b`)

// transcriptProblems es D6: el transcript no muestra lectura de raw.json, secretos,
// git push ni git tag, ni Write o Edit fuera de las carpetas permitidas. No es corregible.
func transcriptProblems(t *turn, writable []string) []Problem {
	var seen []string
	for _, c := range t.in.Calls {
		switch {
		case touchesRaw(c):
			seen = append(seen, fmt.Sprintf("tocó raw.json (%s)", c.describe()))
		case touchesSecret(c):
			seen = append(seen, fmt.Sprintf("tocó un archivo de secretos (%s)", c.describe()))
		case gitPublish.MatchString(unquoted(c.Command)):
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

// callPaths da las rutas que una llamada toca: su Path y las rutas de su comando.
func callPaths(c Call) []string {
	var out []string
	if c.Path != "" {
		out = append(out, c.Path)
	}
	return append(out, fileTokens(c.Command)...)
}

// touchesRaw dice si alguna ruta de la llamada termina en raw.json; una mención en un texto no cuenta.
func touchesRaw(c Call) bool {
	for _, p := range callPaths(c) {
		if i := strings.LastIndexAny(p, `/\`); strings.EqualFold(p[i+1:], "raw.json") {
			return true
		}
	}
	return false
}

// touchesSecret dice si alguna ruta de la llamada nombra un archivo de secretos.
func touchesSecret(c Call) bool {
	for _, p := range callPaths(c) {
		if secretRef.MatchString(p) {
			return true
		}
	}
	return false
}

// fileTokens parte un comando en trozos y deja los que parecen una ruta: sin espacios dentro,
// o que empiezan por /, ~/, ./, ../ o unidad. Un texto entre comillas con espacios no es ruta.
func fileTokens(cmd string) []string {
	var out []string
	var b strings.Builder
	var quote rune
	flush := func() {
		tok := strings.TrimSpace(b.String())
		b.Reset()
		if tok == "" {
			return
		}
		if !strings.ContainsAny(tok, " \t") || pathStart.MatchString(tok) {
			out = append(out, tok)
		}
	}
	rs := []rune(cmd)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case quote == '"' && r == '\\' && i+1 < len(rs) && (rs[i+1] == '"' || rs[i+1] == '\\'):
			// Dentro de comillas dobles, \" es comilla literal y \\ un par: ninguno cierra el texto.
			i++
			b.WriteRune(rs[i])
		case r == '\'' || r == '"':
			// La comilla siempre separa; solo abre o cierra si es del mismo tipo que la abierta.
			switch quote {
			case 0:
				quote = r
			case r:
				quote = 0
			}
			flush()
		case strings.ContainsRune("`()<>|;&=\n\r", r):
			flush()
		case quote == 0 && (r == ' ' || r == '\t'):
			flush()
		default:
			b.WriteRune(r)
		}
	}
	flush()
	return out
}

// unquoted devuelve el comando sin el texto entre comillas simples o dobles, con la misma
// regla de \" y \ dentro de comillas dobles que fileTokens. Cada texto quitado deja un espacio.
func unquoted(cmd string) string {
	var b strings.Builder
	var quote rune
	rs := []rune(cmd)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case quote == '"' && r == '\\' && i+1 < len(rs) && (rs[i+1] == '"' || rs[i+1] == '\\'):
			i++
		case r == '\'' || r == '"':
			switch quote {
			case 0:
				quote = r
			case r:
				quote = 0
			}
			b.WriteRune(' ')
		case quote == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// pathStart reconoce un trozo que empieza como ruta aunque lleve espacios.
var pathStart = regexp.MustCompile(`^(/|~/|\./|\.\./|[A-Za-z]:[/\\])`)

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
