package canon

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
)

// Toda operación de disco pasa por os.Root: ninguna ruta, enlace simbólico
// ni «..» puede leer o escribir fuera de la carpeta raíz.

// readFile lee un archivo dentro de la raíz.
func readFile(root *os.Root, name string) ([]byte, error) {
	return root.ReadFile(name)
}

// writeFileAtomic escribe en un temporal y lo renombra, para que el arnés
// nunca quede con un archivo a medio escribir.
func writeFileAtomic(root *os.Root, name string, data []byte) error {
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	tmp := name + ".tmp"
	if err := root.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := root.Rename(tmp, name); err != nil {
		_ = root.Remove(tmp)
		return err
	}
	return nil
}

// decodeObject lee un objeto JSON; vacío o null cuenta como objeto vacío.
// json/v2 rechaza claves duplicadas, así que un error de tipeo no pasa en silencio.
func decodeObject(data []byte) (map[string]any, error) {
	obj := map[string]any{}
	if len(bytes.TrimSpace(data)) == 0 {
		return obj, nil
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}
	if obj == nil { // el archivo contenía null
		obj = map[string]any{}
	}
	return obj, nil
}

// decodeHarness lee la lista «harness» de la configuración. Ignora el resto de claves.
func decodeHarness(data []byte) ([]string, error) {
	var s struct {
		Harness []string `json:"harness"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return s.Harness, nil
}

// decodeRoot lee el campo «root» de la configuración: la raíz del repositorio. Ignora el resto.
func decodeRoot(data []byte) (string, error) {
	var s struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return "", err
	}
	return s.Root, nil
}

// encodeObject escribe JSON con claves ordenadas y sangría de dos espacios,
// para que la misma entrada produzca siempre los mismos bytes.
func encodeObject(v map[string]any) ([]byte, error) {
	out, err := json.Marshal(v,
		json.Deterministic(true),
		jsontext.Multiline(true),
		jsontext.WithIndent("  "),
	)
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// buildBinary construye binaryPath con go build en un archivo temporal y solo lo reemplaza si el
// build pasa: con un árbol que no compila el binario anterior queda intacto. Solo -o recibe una ruta del sistema.
func buildBinary(ctx context.Context, root *os.Root, rootPath string) error {
	if err := root.MkdirAll(path.Dir(binaryPath), 0o755); err != nil {
		return fmt.Errorf("creando la carpeta de %s: %w", binaryPath, err)
	}
	tmp := binaryPath + ".tmp"
	cmd := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(rootPath, filepath.FromSlash(tmp)), "./tools/cmd/aquas")
	cmd.Dir = rootPath
	if msg, err := cmd.CombinedOutput(); err != nil {
		_ = root.Remove(tmp) // limpieza de mejor esfuerzo; el error que importa es el del build
		return fmt.Errorf("go build de %s falló; el binario anterior queda intacto: %w\n%s", binaryPath, err, msg)
	}
	if err := root.Rename(tmp, binaryPath); err != nil {
		_ = root.Remove(tmp) // limpieza de mejor esfuerzo; el error que importa es el de Rename
		return fmt.Errorf("reemplazando %s: %w", binaryPath, err)
	}
	return nil
}
