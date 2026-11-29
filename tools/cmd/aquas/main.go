// Command aquas es la única herramienta del gobierno AQUAS. Cada capacidad es
// un subcomando y su lógica vive en internal/<capacidad>.
//
// Uso:
//
//	aquas compile [-root carpeta] [-check]   compila el canon en cada arnés declarado
//	aquas backlog <acción> [-root carpeta]   opera el backlog: add, next, start, pause, cancel, done
//	aquas docs check [-root carpeta]         revisa la documentación de capacidades en docs/
//	aquas validate [-root carpeta] <tipo> <archivo>
//	                                         valida un contrato JSON contra su schema
//
// Códigos de salida: 0 bien; 1 hallazgos, desactualizado, contrato inválido o fila rechazada;
// 2 no se pudo ejecutar.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"aquas-tools/tools/internal/backlog"
	"aquas-tools/tools/internal/canon"
	"aquas-tools/tools/internal/contract"
	"aquas-tools/tools/internal/docs"
)

// usage es la ayuda que se muestra ante un subcomando desconocido.
const usage = `uso:
  aquas backlog add [-root carpeta] -type <bug|inbox|slice> [-initiative id] [-feature id] [-slice id] -priority N [-path ruta]...
  aquas backlog next [-root carpeta]
  aquas backlog start [-root carpeta] <id>
  aquas backlog pause [-root carpeta] -reason <motivo> <id>
  aquas backlog cancel [-root carpeta] <id>
  aquas backlog done [-root carpeta] <id>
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
	case args[0] == "backlog" && len(args) > 1:
		return backlogCmd(args[1], args[2:], stdout, stderr)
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

	schemas, err := loadSchemas(*root)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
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

// loadSchemas lee los schemas ya unidos de las capas, por nombre de archivo.
func loadSchemas(root string) (map[string][]byte, error) {
	merged, err := canon.Merged(root)
	if err != nil {
		return nil, err
	}
	schemas := map[string][]byte{}
	for k, v := range merged {
		if name, ok := strings.CutPrefix(k, contract.Dir); ok {
			schemas[name] = v
		}
	}
	return schemas, nil
}

// pathList acumula las veces que se repite una opción -path.
type pathList []string

// String devuelve las rutas unidas, para la ayuda de flag.
func (p *pathList) String() string { return strings.Join(*p, ",") }

// Set agrega una ruta cada vez que flag encuentra -path.
func (p *pathList) Set(v string) error {
	*p = append(*p, v)
	return nil
}

// backlogCmd ejecuta una acción del backlog: 0 bien, 1 rechazada por regla, 2 no se pudo ejecutar.
func backlogCmd(action string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas backlog "+action, flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del repositorio (de ahí salen los schemas y product/work/)")
	var it backlog.Item
	var paths pathList
	var reason string
	switch action {
	case "add":
		fs.StringVar(&it.Type, "type", "", "tipo de fila: bug, inbox o slice")
		fs.StringVar(&it.Initiative, "initiative", "", "id de la initiative")
		fs.StringVar(&it.Feature, "feature", "", "id de la feature")
		fs.StringVar(&it.Slice, "slice", "", "id del slice (S1, S2...)")
		fs.IntVar(&it.Priority, "priority", 0, "prioridad: 1 es la más alta")
		fs.Var(&paths, "path", "ruta que necesita la fila (repetible)")
	case "pause":
		fs.StringVar(&reason, "reason", "", "motivo de la pausa")
	case "next", "start", "cancel", "done":
	default:
		fmt.Fprintf(stderr, "acción de backlog desconocida %q\n%s\n", action, usage)
		return 2
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	wantArgs := 0
	if action != "add" && action != "next" {
		wantArgs = 1
	}
	if fs.NArg() != wantArgs {
		fmt.Fprintf(stderr, "uso: aquas backlog %s: se esperan %d argumentos y llegaron %d\n", action, wantArgs, fs.NArg())
		return 2
	}
	var id int
	if wantArgs == 1 {
		n, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "id inválido %q\n", fs.Arg(0))
			return 2
		}
		id = n
	}
	schemas, err := loadSchemas(*root)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	it.Paths = paths
	if err := runBacklog(context.Background(), action, *root, schemas, it, id, reason, now, stdout); err != nil {
		if errors.Is(err, backlog.ErrRejected) {
			fmt.Fprintln(stderr, err) // el texto del error ya empieza con «rechazado:»
			return 1
		}
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	return 0
}

// runBacklog aplica la acción en el paquete backlog y escribe el resultado en stdout.
func runBacklog(ctx context.Context, action, root string, schemas map[string][]byte, it backlog.Item, id int, reason, now string, stdout io.Writer) error {
	switch action {
	case "add":
		added, err := backlog.Add(ctx, root, schemas, it, now)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d agregada (%s)\n", added.ID, added.Type)
	case "next":
		nx, ok, err := backlog.Next(ctx, root, schemas)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(stdout, "ninguna fila disponible")
			return nil
		}
		out, err := json.MarshalIndent(nx, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, string(out))
	case "start":
		if err := backlog.Start(ctx, root, schemas, id); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d en curso\n", id)
	case "pause":
		if err := backlog.Pause(ctx, root, schemas, id, reason); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d en pausa: %s\n", id, reason)
	case "cancel":
		if err := backlog.Cancel(ctx, root, schemas, id); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d cancelada y archivada\n", id)
	case "done":
		made, err := backlog.Done(ctx, root, schemas, id, now)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d terminada y archivada\n", id)
		if made != nil {
			fmt.Fprintf(stdout, "fila %d agregada (certification de %s)\n", made.ID, made.Feature)
		}
	}
	return nil
}
