// Command aquas es la única herramienta del gobierno AQUAS. Cada capacidad es
// un subcomando y su lógica vive en internal/<capacidad>.
//
// Uso:
//
//	aquas compile [-root carpeta] [-check]   compila el canon en cada arnés declarado
//	aquas docs check [-root carpeta]         revisa la documentación de capacidades en docs/
//	aquas validate [-root carpeta] <tipo> <archivo>
//	                                         valida un contrato JSON contra su schema
//
// Códigos de salida: 0 bien; 1 hallazgos, desactualizado o contrato inválido;
// 2 no se pudo ejecutar.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"aquas-tools/tools/internal/canon"
	"aquas-tools/tools/internal/contract"
	"aquas-tools/tools/internal/docs"
)

// usage es la ayuda que se muestra ante un subcomando desconocido.
const usage = `uso:
  aquas compile [-root carpeta] [-check]
  aquas docs check [-root carpeta]
  aquas validate [-root carpeta] <tipo> <archivo>`

// main elige el subcomando y traduce su resultado a código de salida.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run despacha el subcomando; separado de main para no llamar os.Exit en medio.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	switch {
	case args[0] == "compile":
		return compile(args[1:], stdout, stderr)
	case args[0] == "docs" && len(args) > 1 && args[1] == "check":
		return docsCheck(args[2:], stdout, stderr)
	case args[0] == "validate":
		return validate(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "subcomando desconocido %q\n%s\n", strings.Join(args, " "), usage)
	return 2
}

// compile ejecuta canon.Run: escribe el arnés o, con -check, solo verifica.
func compile(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas compile", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del arnés (contiene .aquas-governance y .product-governance)")
	check := fs.Bool("check", false, "solo verifica que el arnés esté al día; no escribe nada y sale con 1 si hay diferencias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	stale, err := canon.Run(*root, *check, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if *check && stale {
		fmt.Fprintln(stderr, "el arnés está desactualizado: ejecuta aquas compile sin -check")
		return 1
	}
	return 0
}

// docsCheck ejecuta docs.Run y sale con 1 si hay hallazgos.
func docsCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas docs check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del repositorio (contiene docs/ y GLOSSARY.md)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	n, err := docs.Run(context.Background(), *root, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if n > 0 {
		return 1
	}
	return 0
}

// validate lee los schemas ya unidos de las capas y valida el archivo dado.
func validate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del arnés (de ahí se leen los schemas)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fmt.Fprintln(stderr, "uso: aquas validate [-root carpeta] <tipo> <archivo>")
		return 2
	}
	typ, file := fs.Arg(0), fs.Arg(1)

	merged, err := canon.Merged(*root)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	schemas := map[string][]byte{}
	for k, v := range merged {
		if name, ok := strings.CutPrefix(k, contract.Dir); ok {
			schemas[name] = v
		}
	}
	doc, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if err := contract.Validate(schemas, typ, doc); err != nil {
		fmt.Fprintf(stderr, "inválido %s: %v\n", file, err)
		if errors.Is(err, contract.ErrUnknownType) {
			return 2 // no es un contrato inválido: el tipo pedido no existe
		}
		return 1
	}
	fmt.Fprintf(stdout, "válido %s (%s)\n", file, typ)
	return 0
}
