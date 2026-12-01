// Package adapter traduce el formato de cada arnés al de closing y de vuelta.
// No contiene reglas: solo lee la entrada del arnés y escribe su respuesta.
package adapter

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"aquas-tools/tools/internal/closing"
)

// harnessAdapter es el par de funciones de un arnés: leer su entrada y escribir su respuesta.
type harnessAdapter struct {
	read  func(ctx context.Context, r io.Reader) (closing.Input, string, error)
	write func(w io.Writer, event string, v closing.Verdict) error
	// readPrompt lee el cwd de una sesión que recibe un mensaje; writePrompt bloquea ese mensaje con los problemas.
	readPrompt  func(r io.Reader) (string, error)
	writePrompt func(w io.Writer, problems []string) error
}

// adapters es la tabla de adaptadores, una fila por arnés soportado (igual que canon.harnesses).
var adapters = map[string]harnessAdapter{
	"claude-code": {read: readClaudeCode, write: writeClaudeCode, readPrompt: readClaudeCodePrompt, writePrompt: writeClaudeCodePrompt},
}

// lookup devuelve el adaptador del arnés o un error que lista los soportados.
func lookup(harness string) (harnessAdapter, error) {
	a, ok := adapters[harness]
	if !ok {
		return harnessAdapter{}, fmt.Errorf("el arnés %q no tiene adaptador (soportados: %s)",
			harness, strings.Join(slices.Sorted(maps.Keys(adapters)), ", "))
	}
	return a, nil
}

// Read lee la entrada del evento de cierre del arnés y la devuelve en formato neutral,
// junto con el nombre del evento del arnés que Write necesita para responder.
func Read(ctx context.Context, harness string, r io.Reader) (closing.Input, string, error) {
	a, err := lookup(harness)
	if err != nil {
		return closing.Input{}, "", err
	}
	return a.read(ctx, r)
}

// Write escribe la respuesta del arnés al evento dado: un bloqueo si hay problemas y nada si no.
func Write(harness, event string, w io.Writer, v closing.Verdict) error {
	a, err := lookup(harness)
	if err != nil {
		return err
	}
	return a.write(w, event, v)
}

// ReadPrompt lee la carpeta de trabajo (cwd) de la sesión que recibe un mensaje del humano.
func ReadPrompt(harness string, r io.Reader) (string, error) {
	a, err := lookup(harness)
	if err != nil {
		return "", err
	}
	return a.readPrompt(r)
}

// WritePrompt bloquea el mensaje del humano con los problemas, o no escribe nada si no hay.
func WritePrompt(harness string, w io.Writer, problems []string) error {
	a, err := lookup(harness)
	if err != nil {
		return err
	}
	return a.writePrompt(w, problems)
}
