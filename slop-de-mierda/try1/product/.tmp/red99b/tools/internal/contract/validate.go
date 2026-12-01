// Package contract valida con código los contratos JSON que se pasan los
// agentes (turn, need, plan, task, result, answer, raw, initiative, feature, backlog) contra sus JSON Schema.
// El modelo no decide si una salida es válida: lo decide este paquete.
package contract

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Dir es la carpeta de los schemas dentro de la sección config de cada capa.
const Dir = "config/contracts/"

// suffix termina el nombre de todo schema: «<tipo>.schema.json».
const suffix = ".schema.json"

// baseURL es el $id común de los schemas; permite que se citen entre sí
// («need.schema.json#/$defs/...») sin leer nada de la red ni del disco.
const baseURL = "https://schemas.aquas.local/contracts/"

// ErrUnknownType indica que no hay schema para el tipo pedido.
var ErrUnknownType = errors.New("tipo de contrato desconocido")

// Types devuelve, ordenados, los tipos de contrato que traen los schemas.
func Types(schemas map[string][]byte) []string {
	var types []string
	for name := range schemas {
		if t, ok := strings.CutSuffix(name, suffix); ok {
			types = append(types, t)
		}
	}
	slices.Sort(types)
	return types
}

// Validate comprueba que doc cumpla el schema del tipo typ. schemas va por
// nombre de archivo («need.schema.json»). El error dice qué campo falla y por qué.
func Validate(schemas map[string][]byte, typ string, doc []byte) error {
	name := typ + suffix
	if _, ok := schemas[name]; !ok {
		return fmt.Errorf("%w %q (conocidos: %s)", ErrUnknownType, typ, strings.Join(Types(schemas), ", "))
	}
	c := jsonschema.NewCompiler()
	for _, n := range slices.Sorted(maps.Keys(schemas)) {
		v, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemas[n]))
		if err != nil {
			return fmt.Errorf("schema %s: JSON inválido: %w", n, err)
		}
		if err := c.AddResource(baseURL+n, v); err != nil {
			return fmt.Errorf("schema %s: %w", n, err)
		}
	}
	sch, err := c.Compile(baseURL + name)
	if err != nil {
		return fmt.Errorf("schema %s no compila: %w", name, err)
	}
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(bytes.TrimPrefix(doc, []byte("\xEF\xBB\xBF"))))
	if err != nil {
		return fmt.Errorf("el documento no es JSON válido: %w", err)
	}
	if err := sch.Validate(v); err != nil {
		return fmt.Errorf("no cumple %s: %w", name, err)
	}
	return nil
}
