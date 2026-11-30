// Package session decide si una sesión del arnés está abierta en la carpeta que fija el
// campo root de la configuración. No conoce el formato de ningún arnés.
package session

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// CheckRoot devuelve un problema si cwd no es la carpeta root; en Windows ignora
// mayúsculas y acepta «/» o «\». Con rutas iguales no devuelve nada.
func CheckRoot(root, cwd string) []string {
	if samePath(root, cwd) {
		return nil
	}
	return []string{fmt.Sprintf("Sesión abierta en %s, fuera de la raíz %s: aquí no cargan .claude/settings.json, el human-gate ni sus hooks. Cierra esta sesión y ábrela en %s.", cwd, root, root)}
}

// samePath compara dos rutas ya limpias; en Windows no distingue mayúsculas.
func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
