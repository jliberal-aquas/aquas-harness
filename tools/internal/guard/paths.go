package guard

import (
	"path"
	"runtime"
	"strings"
)

// ambiguous dice si algún tramo de la ruta (o glob) puede abrir en Windows un archivo distinto del que nombra:
// termina en espacio o punto (Windows los quita), lleva «:» fuera de la letra de unidad (flujo ::$DATA) o lleva «~» con un dígito (nombre corto 8.3).
// No se normalizan esas variantes: se niegan.
func ambiguous(p string) bool {
	for i, s := range segments(fold(p)) {
		switch {
		case s == "." || s == "..":
		case i == 0 && len(s) == 2 && s[1] == ':': // letra de unidad
		case strings.HasSuffix(s, " ") || strings.HasSuffix(s, "."):
			return true
		case strings.Contains(s, ":"):
			return true
		case hasShortName(s):
			return true
		}
	}
	return false
}

// hasShortName dice si el tramo contiene «~» seguido de un dígito, como BACKLO~1.JSO.
func hasShortName(s string) bool {
	for i, r := range s {
		if r == '~' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
			return true
		}
	}
	return false
}

// ambiguousReason es el motivo de una negación por nombre ambiguo; lo que el rol sí puede usar va en rest.
func ambiguousReason(role, verb, what string, rest ...string) Decision {
	use := "puede usar cualquier ruta con nombres normales"
	if len(rest) > 0 {
		use = rest[0]
	}
	return deny("%s no puede %s %q: el nombre es ambiguo en Windows (tramo con espacio o punto final, «:» fuera de la unidad o «~» con dígito); %s", role, verb, what, use)
}

// fold unifica «\» y «/» y, en Windows, las mayúsculas, para que la comparación no dependa de cómo escribió la ruta el agente.
func fold(s string) string {
	s = strings.ReplaceAll(s, `\`, "/")
	if runtime.GOOS == "windows" {
		s = strings.ToLower(s)
	}
	return s
}

// segments parte una ruta o un glob en tramos, sin tramos vacíos.
func segments(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == '/' })
}

// matchSegments compara un glob con una ruta tramo a tramo: * es un tramo (como path.Match) y ** son cero o más tramos.
func matchSegments(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if matchSegments(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], segs[0])
	return err == nil && ok && matchSegments(pat[1:], segs[1:])
}

// matchAny dice qué glob de la lista coincide con la ruta ya normalizada; vacío si ninguno.
func matchAny(globs []string, p string) string {
	segs := segments(p)
	for _, g := range globs {
		if matchSegments(segments(fold(g)), segs) {
			return g
		}
	}
	return ""
}

// matchInside dice qué glob coincide con la ruta o con alguna carpeta que la contiene; vacío si ninguno.
func matchInside(globs []string, p string) string {
	segs := segments(p)
	for _, g := range globs {
		pat := segments(fold(g))
		for i := 1; i <= len(segs); i++ {
			if matchSegments(pat, segs[:i]) {
				return g
			}
		}
	}
	return ""
}

// location es una ruta ya normalizada contra el root: abs siempre, rel solo si está dentro.
type location struct {
	abs, rel string
	inside   bool
}

// locate normaliza una ruta (con «/» o «\», absoluta o relativa al root, sin distinguir mayúsculas en Windows).
func (p Policy) locate(raw string) location {
	root := path.Clean(fold(p.root))
	s := fold(raw)
	if !strings.HasPrefix(s, "/") && !(len(s) >= 2 && s[1] == ':') {
		s = root + "/" + s
	}
	abs := path.Clean(s)
	if abs == root {
		return location{abs: abs, rel: "", inside: true}
	}
	if rel, ok := strings.CutPrefix(abs, root+"/"); ok {
		return location{abs: abs, rel: rel, inside: true}
	}
	return location{abs: abs}
}

// key es la ruta que se compara con los globs: la relativa al root dentro de él; la absoluta fuera.
func (l location) key() string {
	if l.inside {
		return l.rel
	}
	return l.abs
}

// checkWrite revisa una ruta de Write o Edit: fuera del root niega; aquas_only niega a todos; luego manda la lista write del rol.
func (p Policy) checkWrite(role string, write []string, raw string) Decision {
	l := p.locate(raw)
	if raw == "" || !l.inside {
		return deny("%s no puede escribir %q: queda fuera de la carpeta del proyecto; solo puede escribir: %s", role, raw, list(write))
	}
	if ambiguous(l.rel) {
		return ambiguousReason(role, "escribir", raw, "puede escribir: "+list(write))
	}
	if g := matchAny(p.aquasOnly, l.rel); g != "" {
		return deny("%s no puede escribir %q: solo lo escribe aquas (%s); puede escribir: %s", role, raw, g, list(write))
	}
	if matchAny(write, l.rel) == "" {
		return deny("%s no puede escribir %q; puede escribir: %s", role, raw, list(write))
	}
	return Decision{Allow: true}
}

// secretReason es el motivo de una negación por secreto.
func secretReason(role, what, glob string) Decision {
	return deny("%s no puede leer %s: coincide con la entrada %q de secrets; puede leer cualquier otro archivo del proyecto", role, what, glob)
}

// checkRead niega Read de una ruta que coincide con secrets o está dentro de una carpeta que coincide.
func (p Policy) checkRead(role, raw string) Decision {
	key := p.locate(raw).key()
	if ambiguous(key) {
		return ambiguousReason(role, "leer", raw)
	}
	if g := matchInside(p.secrets, key); g != "" {
		return secretReason(role, raw, g)
	}
	return Decision{Allow: true}
}

// checkGrep niega Grep si su path o su glob coincide con secrets, o si su path es una carpeta que contiene un secreto a cualquier profundidad.
// Sin path, Grep busca en el directorio de trabajo; el adaptador lo pone en Path y, si no hay, se usa el root.
func (p Policy) checkGrep(role, raw, glob string) Decision {
	l := p.locate(raw)
	if raw == "" {
		l = p.locate(".")
	}
	if ambiguous(l.key()) || ambiguous(glob) {
		return ambiguousReason(role, "buscar en", raw+" "+glob)
	}
	if g := matchInside(p.secrets, l.key()); g != "" {
		return secretReason(role, "path "+raw, g)
	}
	if glob != "" {
		if g := matchInside(p.secrets, fold(glob)); g != "" {
			return secretReason(role, "glob "+glob, g)
		}
	}
	found, err := p.secretUnder(l.abs)
	switch {
	case found:
		return deny("%s no puede buscar en %q: contiene un archivo o carpeta de secrets; puede buscar en cualquier carpeta sin secretos", role, raw)
	case err != nil:
		return deny("%s no puede buscar en %q: no se pudo recorrer para comprobar secrets (%v); puede buscar en cualquier carpeta sin secretos", role, raw, err)
	}
	return Decision{Allow: true}
}
