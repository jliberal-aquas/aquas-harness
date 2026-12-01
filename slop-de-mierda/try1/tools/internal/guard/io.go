package guard

import (
	"errors"
	"io/fs"
	"path/filepath"
)

// errFound corta el recorrido del disco en cuanto aparece un secreto.
var errFound = errors.New("secreto encontrado")

// secretUnder recorre la carpeta abs (ruta con «/») y dice si algo dentro coincide con secrets; es el único acceso a disco del guardián.
// Una ruta que no existe no tiene nada que leer.
func (p Policy) secretUnder(abs string) (bool, error) {
	err := filepath.WalkDir(filepath.FromSlash(abs), func(name string, _ fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipAll
			}
			return err
		}
		if matchInside(p.secrets, p.locate(name).key()) != "" {
			return errFound
		}
		return nil
	})
	if errors.Is(err, errFound) {
		return true, nil
	}
	return false, err
}
