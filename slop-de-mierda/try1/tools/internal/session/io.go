package session

import (
	"encoding/json"
	"fmt"
	"os"
)

// settingsFile es la configuración, relativa a la raíz del repositorio, que fija el campo root.
const settingsFile = ".aquas-governance/config/settings.json"

// ReadRoot lee el campo root de la configuración del repositorio en repo; sin él es error.
func ReadRoot(repo string) (string, error) {
	r, err := os.OpenRoot(repo)
	if err != nil {
		return "", fmt.Errorf("abriendo %s: %w", repo, err)
	}
	defer r.Close()
	data, err := r.ReadFile(settingsFile)
	if err != nil {
		return "", fmt.Errorf("leyendo la configuración: %w", err)
	}
	var s struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return "", fmt.Errorf("%s: %w", settingsFile, err)
	}
	if s.Root == "" {
		return "", fmt.Errorf("falta «root» en %s", settingsFile)
	}
	return s.Root, nil
}
