package closing

import (
	"context"
	"fmt"
	"io/fs"
	"os"
)

// turnPatterns son los archivos del turno que los chequeos leen: el result del
// orchestrator, el plan y los contratos y result de los trabajadores.
var turnPatterns = []string{"result.json", "plan.json", "task-T*.json", "result-T*.json"}

// readTurn abre root y lee a memoria los archivos de la carpeta dir del turno, por ruta
// relativa a la raíz. Un archivo ausente simplemente no aparece; los chequeos lo reportan.
func readTurn(ctx context.Context, rootPath, dir string) (map[string][]byte, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return nil, fmt.Errorf("abriendo la raíz %q: %w", rootPath, err)
	}
	defer root.Close()

	files := map[string][]byte{}
	for _, pattern := range turnPatterns {
		names, _ := fs.Glob(root.FS(), dir+"/"+pattern) // un patrón fijo nunca es inválido
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if b, err := root.ReadFile(name); err == nil { // un archivo ilegible cuenta como ausente
				files[name] = b
			}
		}
	}
	return files, nil
}
