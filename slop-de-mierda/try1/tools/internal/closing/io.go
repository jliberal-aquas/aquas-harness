package closing

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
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

// sealName es el sello que deja aquas hook cuando el chequeo de cierre pasa sin problemas.
const sealName = "closing-check.json"

// seal es el contenido del sello: el hash del result.json que el chequeo revisó.
type seal struct {
	ResultSHA256 string `json:"result_sha256"`
}

// WriteSeal escribe en dir (carpeta del need, relativa a root) el sello con el sha256 de su result.json.
func WriteSeal(rootPath, dir string) error {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return fmt.Errorf("abriendo la raíz %q: %w", rootPath, err)
	}
	defer root.Close()
	sum, err := resultHash(root, dir)
	if err != nil {
		return err
	}
	out, err := json.Marshal(seal{ResultSHA256: sum})
	if err != nil {
		return err
	}
	if err := root.WriteFile(dir+"/"+sealName, out, 0o644); err != nil {
		return fmt.Errorf("escribiendo el sello: %w", err)
	}
	return nil
}

// VerifySeal comprueba que el chequeo de cierre del need id haya corrido y que su
// result.json no cambió después: exige el sello con el sha256 del result.json actual.
func VerifySeal(rootPath string, id int) error {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return fmt.Errorf("abriendo la raíz %q: %w", rootPath, err)
	}
	defer root.Close()
	data, err := root.ReadFile(fmt.Sprintf("product/work/needs/%d.json", id))
	if err != nil {
		return fmt.Errorf("leyendo el need %d: %w", id, err)
	}
	var n struct {
		TurnPath string `json:"turn_path"`
	}
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("leyendo el need %d: %w", id, err)
	}
	if n.TurnPath == "" {
		return fmt.Errorf("el need %d no trae turn_path", id)
	}
	dir := fmt.Sprintf("%s/need%d", path.Dir(n.TurnPath), id)
	raw, err := root.ReadFile(dir + "/" + sealName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("leyendo el sello %s: %w", dir+"/"+sealName, err)
	}
	if err != nil {
		return fmt.Errorf("el chequeo de cierre del orchestrator no corrió para el need %d: falta %s; revisa el hook en el transcript del orchestrator y vuelve a lanzarlo", id, dir+"/"+sealName)
	}
	var got seal
	if err := json.Unmarshal(raw, &got); err != nil {
		return fmt.Errorf("el sello %s no es legible: %w", dir+"/"+sealName, err)
	}
	sum, err := resultHash(root, dir)
	if err != nil {
		return err
	}
	if sum != got.ResultSHA256 {
		return fmt.Errorf("%s cambió después del chequeo de cierre del need %d; vuelve a lanzar al orchestrator", dir+"/result.json", id)
	}
	return nil
}

// resultHash devuelve el sha256 en hexadecimal del result.json de dir.
func resultHash(root *os.Root, dir string) (string, error) {
	b, err := root.ReadFile(dir + "/result.json")
	if err != nil {
		return "", fmt.Errorf("leyendo %s/result.json: %w", dir, err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}
