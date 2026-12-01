// Command aquas es la única herramienta del gobierno AQUAS. Cada capacidad es
// un subcomando y su lógica vive en internal/<capacidad>.
//
// Uso:
//
//	aquas compile [-root carpeta] [-check]   compila el canon en cada arnés declarado
//	aquas backlog <acción> [-root carpeta]   opera el backlog: add, next, start, pause, reorder, cancel, done
//	aquas turn [-root carpeta] [-to-current] registra un turno (sobre por stdin) y devuelve el backlog y el siguiente ítem
//	aquas docs check [-root carpeta]         revisa la documentación de capacidades en docs/
//	aquas validate [-root carpeta] <tipo> <archivo>
//	                                         valida un contrato JSON contra su schema
//	aquas hook [-root carpeta] -harness <arnés> [-role <rol>] <chequeo>
//	                                         corre un chequeo central (closing-check con -role, session-root, guard) para un hook del arnés
//
// Códigos de salida: 0 bien; 1 hallazgos, desactualizado, contrato inválido o fila rechazada;
// 2 no se pudo ejecutar. Excepción: hook sale con 1 cuando no puede ejecutarse, porque en
// Claude Code el código 2 en Stop impide terminar y un fallo del chequeo no debe atrapar al agente.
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

	"aquas-tools/tools/internal/adapter"
	"aquas-tools/tools/internal/backlog"
	"aquas-tools/tools/internal/canon"
	"aquas-tools/tools/internal/closing"
	"aquas-tools/tools/internal/contract"
	"aquas-tools/tools/internal/docs"
	"aquas-tools/tools/internal/guard"
	"aquas-tools/tools/internal/session"
)

// usage es la ayuda que se muestra ante un subcomando desconocido.
const usage = `uso:
  aquas backlog add [-root carpeta] -type <bug|slice> -initiative id -feature id -slice id [-turn id]
  aquas backlog add [-root carpeta] -type inbox -turn id
  aquas backlog next [-root carpeta]
  aquas backlog start [-root carpeta] <id>
  aquas backlog pause [-root carpeta] <id>
  aquas backlog reorder [-root carpeta] -before <id2> <id>
  aquas backlog cancel [-root carpeta] <id>
  aquas backlog done [-root carpeta] <id>
  aquas turn [-root carpeta] [-to-current]   (el sobre {"message", "turn"} entra por stdin)
  aquas compile [-root carpeta] [-check]
  aquas docs check [-root carpeta]
  aquas validate [-root carpeta] <tipo> <archivo>
  aquas hook [-root carpeta] -harness <arnés> [-role <rol>] <closing-check|session-root|guard>`

// main elige el subcomando y traduce su resultado a código de salida.
func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run despacha el subcomando; separado de main para no llamar os.Exit en medio.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	switch {
	case args[0] == "backlog" && len(args) > 1:
		return backlogCmd(args[1], args[2:], stdout, stderr)
	case args[0] == "turn":
		return turnCmd(args[1:], stdin, stdout, stderr)
	case args[0] == "compile":
		return compile(args[1:], stdout, stderr)
	case args[0] == "docs" && len(args) > 1 && args[1] == "check":
		return docsCheck(args[2:], stdout, stderr)
	case args[0] == "validate":
		return validate(args[1:], stdout, stderr)
	case args[0] == "hook":
		return hookCmd(args[1:], stdin, stdout, stderr)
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
	n, err := docs.Run(context.Background(), *root, true, stdout)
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

// Chequeos centrales que aquas hook sabe correr.
const (
	closingCheckName     = "closing-check"
	sessionRootCheckName = "session-root"
	guardCheckName       = "guard"
)

// hookCmd corre un chequeo central para el hook de un arnés: lee su entrada, despacha
// por nombre de chequeo y escribe su respuesta. Si no puede ejecutarse sale con 1, nunca con 2.
func hookCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas hook", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del arnés (de ahí salen los schemas, el checklist y los turnos)")
	harnessName := fs.String("harness", "", "arnés que dispara el hook (claude-code)")
	role := fs.String("role", "", "rol del agente que intenta terminar (solo closing-check)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if err := runHook(context.Background(), *root, *harnessName, *role, fs.Args(), stdin, stdout); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}

// runHook valida los argumentos y despacha al chequeo pedido; -role solo vale para closing-check.
func runHook(ctx context.Context, root, harnessName, role string, rest []string, stdin io.Reader, stdout io.Writer) error {
	const hookUsage = "uso: aquas hook [-root carpeta] -harness <arnés> [-role <rol>] <chequeo>"
	if harnessName == "" || len(rest) != 1 {
		return errors.New(hookUsage)
	}
	switch rest[0] {
	case closingCheckName:
		if role == "" {
			return fmt.Errorf("%s: %s exige -role", hookUsage, closingCheckName)
		}
		return closingHook(ctx, root, harnessName, role, stdin, stdout)
	case sessionRootCheckName:
		if role != "" {
			return fmt.Errorf("%s: %s no usa -role", hookUsage, sessionRootCheckName)
		}
		return sessionRootHook(root, harnessName, stdin, stdout)
	case guardCheckName:
		if role != "" {
			return fmt.Errorf("%s: %s no usa -role", hookUsage, guardCheckName)
		}
		return guardHook(root, harnessName, stdin, stdout)
	}
	return fmt.Errorf("chequeo desconocido %q (soportados: %s, %s, %s)", rest[0], closingCheckName, sessionRootCheckName, guardCheckName)
}

// sessionRootHook bloquea el mensaje si la sesión no está abierta en el root de la configuración.
func sessionRootHook(root, harnessName string, stdin io.Reader, stdout io.Writer) error {
	cwd, err := adapter.ReadPrompt(harnessName, stdin)
	if err != nil {
		return err
	}
	want, err := session.ReadRoot(root)
	if err != nil {
		return err
	}
	return adapter.WritePrompt(harnessName, stdout, session.CheckRoot(want, cwd))
}

// closingHook encadena adaptador, closing.Check y adaptador, y deja el sello si el cierre pasa.
func closingHook(ctx context.Context, root, harnessName, role string, stdin io.Reader, stdout io.Writer) error {
	in, event, err := adapter.Read(ctx, harnessName, stdin)
	if err != nil {
		return err
	}
	in.Role = role
	merged, err := canon.Merged(root)
	if err != nil {
		return err
	}
	cfg, err := closing.NewConfig(merged)
	if err != nil {
		return err
	}
	v, err := closing.Check(ctx, root, in, cfg)
	if err != nil {
		return err
	}
	if len(v.Problems) == 0 && v.Dir != "" {
		// El sello prueba que el chequeo corrió; aquas backlog done lo exige.
		if err := closing.WriteSeal(root, v.Dir); err != nil {
			return err
		}
	}
	return adapter.Write(harnessName, event, stdout, v)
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

// backlogCmd ejecuta una acción del backlog: 0 bien, 1 rechazada por regla, 2 no se pudo ejecutar.
func backlogCmd(action string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas backlog "+action, flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del repositorio (de ahí salen los schemas y product/work/)")
	var it backlog.Item
	var before int
	switch action {
	case "add":
		fs.StringVar(&it.Type, "type", "", "tipo de fila: slice, bug o inbox")
		fs.StringVar(&it.Initiative, "initiative", "", "id de la initiative")
		fs.StringVar(&it.Feature, "feature", "", "id de la feature")
		fs.StringVar(&it.Slice, "slice", "", "id del slice (S1, S2...)")
		fs.StringVar(&it.Turn, "turn", "", "turn_id del turno donde se vio el error (bug e inbox)")
	case "reorder":
		fs.IntVar(&before, "before", 0, "id de la fila antes de la cual queda la fila")
	case "next", "start", "pause", "cancel", "done":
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
	if err := runBacklog(context.Background(), action, *root, schemas, it, id, before, stdout); err != nil {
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
func runBacklog(ctx context.Context, action, root string, schemas map[string][]byte, it backlog.Item, id, before int, stdout io.Writer) error {
	switch action {
	case "add":
		added, err := backlog.Add(ctx, root, schemas, it)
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
		if err := backlog.Pause(ctx, root, schemas, id); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d en pausa\n", id)
	case "reorder":
		if err := backlog.Reorder(ctx, root, schemas, id, before); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d antes de la fila %d\n", id, before)
	case "cancel":
		if err := backlog.Cancel(ctx, root, schemas, id); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d cancelada y archivada\n", id)
	case "done":
		typ, err := backlog.OpenType(ctx, root, schemas, id)
		if err != nil {
			return err
		}
		// Solo slice y bug pasan por el orchestrator; un inbox no tiene need ni sello.
		if typ != "inbox" {
			if err := closing.VerifySeal(root, id); err != nil {
				return fmt.Errorf("%w: %w", backlog.ErrRejected, err)
			}
		}
		if err := backlog.Done(ctx, root, schemas, id); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "fila %d terminada y archivada\n", id)
	}
	return nil
}

// turnCmd lee el sobre de stdin, registra el turno e imprime el backlog abierto y el siguiente ítem.
// Sale 1 si una regla o un schema lo rechaza (la salida igual trae el estado) y 2 si no pudo ejecutarse.
func turnCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas turn", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del repositorio (de ahí salen los schemas y product/work/)")
	toCurrent := fs.Bool("to-current", false, "el mensaje trae un error del slice o bug en curso: no crea inbox")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	in, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	schemas, err := loadSchemas(*root)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	sum, err := backlog.Turn(context.Background(), *root, schemas, in, *toCurrent)
	if err != nil && sum.Open == nil && !sum.HasNext && !errors.Is(err, backlog.ErrRejected) {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	printSummary(stdout, sum)
	if err != nil {
		if errors.Is(err, backlog.ErrRejected) {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	return 0
}

// printSummary escribe una fila abierta por línea y luego «siguiente:» con la fila a atacar o «ninguno».
func printSummary(w io.Writer, sum backlog.Summary) {
	for _, it := range sum.Open {
		line, _ := json.Marshal(it) // Item solo tiene campos simples: no falla
		fmt.Fprintln(w, string(line))
	}
	if !sum.HasNext {
		fmt.Fprintln(w, "siguiente: ninguno")
		return
	}
	line, _ := json.Marshal(sum.Next) // Item solo tiene campos simples: no falla
	fmt.Fprintln(w, "siguiente: "+string(line))
}

// guardHook lee la llamada a herramienta, la decide con la política del atlas y escribe el deny si lo hay.
// Ante cualquier error no escribe decisión: sale 1 y el hook compilado con onFailure block bloquea la llamada.
func guardHook(root, harnessName string, stdin io.Reader, stdout io.Writer) error {
	call, err := adapter.ReadTool(harnessName, stdin)
	if err != nil {
		return err
	}
	merged, err := canon.Merged(root)
	if err != nil {
		return err
	}
	policy, err := guard.NewPolicy(merged)
	if err != nil {
		return err
	}
	return adapter.WriteTool(harnessName, stdout, guard.Check(policy, call))
}
