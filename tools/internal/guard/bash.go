package guard

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

// outsideForbidden son los caracteres que se niegan fuera de comillas simples: operadores, expansiones y escapes.
const outsideForbidden = ";&|<>(){}$`*?[]~#!\\\n"

// heredocTag es un delimitador de heredoc simple.
var heredocTag = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// checkBash niega el comando si no es una sola orden simple que empiece con una entrada de la lista bash del rol.
func checkBash(role string, allowed []string, command string) Decision {
	words, err := splitCommand(command)
	if err != nil {
		return deny("%s no puede ejecutar este comando (%v); sus comandos permitidos son: %s", role, err, list(allowed))
	}
	for _, entry := range allowed {
		if prefix := strings.Fields(entry); len(prefix) > 0 && slices.Equal(words[:min(len(prefix), len(words))], prefix) {
			return Decision{Allow: true}
		}
	}
	return deny("%s no puede ejecutar %q; sus comandos permitidos son: %s", role, firstWords(words), list(allowed))
}

// firstWords resume el comando para el motivo.
func firstWords(words []string) string {
	return strings.Join(words[:min(3, len(words))], " ")
}

// splitCommand parte el comando en palabras. Acepta como única excepción un heredoc final con delimitador entre comillas simples.
func splitCommand(command string) ([]string, error) {
	head, err := stripHeredoc(command)
	if err != nil {
		return nil, err
	}
	return splitWords(head)
}

// stripHeredoc devuelve la línea de la orden sin su heredoc final <<'TAG'; sin heredoc devuelve el comando tal cual.
// El cuerpo es literal, pero ninguna línea suya puede ser TAG: el shell cerraría ahí y ejecutaría el resto.
func stripHeredoc(command string) (string, error) {
	command = strings.TrimSuffix(command, "\n")
	if !strings.Contains(command, "\n") {
		return command, nil
	}
	lines := strings.Split(command, "\n")
	tag := lines[len(lines)-1]
	if !heredocTag.MatchString(tag) {
		return "", errors.New("salto de línea fuera de un heredoc <<'TAG' que cierre en la última línea")
	}
	head, ok := strings.CutSuffix(lines[0], " <<'"+tag+"'")
	if !ok {
		return "", errors.New("salto de línea fuera de un heredoc <<'TAG' que cierre en la última línea")
	}
	if slices.Contains(lines[1:len(lines)-1], tag) {
		return "", errors.New("el heredoc se cierra antes de la última línea")
	}
	return head, nil
}

// splitWords parte una línea en palabras con comillas simples (literales) y dobles, y niega la sintaxis de shell, también \ dentro de dobles.
func splitWords(s string) ([]string, error) {
	var words []string
	var cur strings.Builder
	inWord := false
	var quote rune
	for _, r := range s {
		switch {
		case quote == '\'':
			if r == '\'' {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case quote == '"':
			switch r {
			case '"':
				quote = 0
			case '$', '`', '\\':
				return nil, errors.New("«" + string(r) + "» dentro de comillas dobles")
			default:
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case strings.ContainsRune(outsideForbidden, r):
			return nil, errors.New("sintaxis de shell no permitida: " + show(r))
		case r == ' ' || r == '\t':
			if inWord {
				words, cur, inWord = append(words, cur.String()), strings.Builder{}, false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, errors.New("comilla sin cerrar")
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words, nil
}

// show nombra un carácter prohibido para el motivo.
func show(r rune) string {
	if r == '\n' {
		return "salto de línea"
	}
	return "«" + string(r) + "»"
}
