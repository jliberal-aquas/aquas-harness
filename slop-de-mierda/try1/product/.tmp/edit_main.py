import sys
sys.path.insert(0, 'product/.tmp')
from edit import edit

edit('tools/cmd/aquas/main.go', [
(r'''//	aquas validate [-root carpeta] <tipo> <archivo>
//	                                         valida un contrato JSON contra su schema
//
// Códigos de salida: 0 bien; 1 hallazgos, desactualizado, contrato inválido o fila rechazada;
// 2 no se pudo ejecutar.''', r'''//	aquas validate [-root carpeta] <tipo> <archivo>
//	                                         valida un contrato JSON contra su schema
//	aquas hook [-root carpeta] -harness <arnés> -role <rol> <chequeo>
//	                                         corre un chequeo central para un hook del arnés
//
// Códigos de salida: 0 bien; 1 hallazgos, desactualizado, contrato inválido o fila rechazada;
// 2 no se pudo ejecutar. Excepción: hook sale con 1 cuando no puede ejecutarse, porque en
// Claude Code el código 2 en Stop impide terminar y un fallo del chequeo no debe atrapar al agente.'''),
(r'''	"aquas-tools/tools/internal/backlog"
''', r'''	"aquas-tools/tools/internal/adapter"
	"aquas-tools/tools/internal/backlog"
'''),
(r'''	"aquas-tools/tools/internal/canon"
''', r'''	"aquas-tools/tools/internal/canon"
	"aquas-tools/tools/internal/closing"
'''),
(r'''  aquas validate [-root carpeta] <tipo> <archivo>`''', r'''  aquas validate [-root carpeta] <tipo> <archivo>
  aquas hook [-root carpeta] -harness <arnés> -role <rol> <chequeo>`'''),
(r'''	case args[0] == "validate":
		return validate(args[1:], stdout, stderr)
	}''', r'''	case args[0] == "validate":
		return validate(args[1:], stdout, stderr)
	case args[0] == "hook":
		return hookCmd(args[1:], stdin, stdout, stderr)
	}'''),
(r'''// loadSchemas lee''', r'''// closingCheckName es el único chequeo central que aquas hook sabe correr.
const closingCheckName = "closing-check"

// hookCmd corre un chequeo central para el hook de un arnés: lee su entrada, corre
// closing.Check y escribe su respuesta. Si no puede ejecutarse sale con 1, nunca con 2.
func hookCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aquas hook", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "carpeta raíz del arnés (de ahí salen los schemas, el checklist y los turnos)")
	harnessName := fs.String("harness", "", "arnés que dispara el hook (claude-code)")
	role := fs.String("role", "", "rol del agente que intenta terminar")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if err := runHook(*root, *harnessName, *role, fs.Args(), stdin, stdout); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}

// runHook valida los argumentos y encadena adaptador, chequeo y adaptador.
func runHook(root, harnessName, role string, rest []string, stdin io.Reader, stdout io.Writer) error {
	if harnessName == "" || role == "" || len(rest) != 1 {
		return errors.New("uso: aquas hook [-root carpeta] -harness <arnés> -role <rol> <chequeo>")
	}
	if rest[0] != closingCheckName {
		return fmt.Errorf("chequeo desconocido %q (único: %s)", rest[0], closingCheckName)
	}
	in, err := adapter.Read(harnessName, stdin)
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
	v, err := closing.Check(root, in, cfg)
	if err != nil {
		return err
	}
	return adapter.Write(harnessName, stdout, v)
}

// loadSchemas lee'''),
])
