package backlog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"aquas-tools/tools/internal/contract"
)

// errNoSlice: need build solo arma el need de un slice o un bug, que son los que tienen slice en una feature.
var errNoSlice = fmt.Errorf("%w: la fila no tiene un slice de feature.json", ErrRejected)

// needDoc es el need de una fila, con los campos en el orden en que lo armaba el human-gate a mano.
type needDoc struct {
	TurnPath           string          `json:"turn_path"`
	Goal               string          `json:"goal"`
	ScopeIn            []string        `json:"scope_in"`
	ScopeOut           []string        `json:"scope_out"`
	AcceptanceCriteria json.RawMessage `json:"acceptance_criteria"`
	FeaturePath        string          `json:"feature_path"`
	SliceID            string          `json:"slice_id,omitempty"`
}

// BuildNeed arma product/work/needs/<id>.json como copia del slice de la fila en curso, con feature_path y
// slice_id (sin slice_id si el slice es de certificación), lo valida contra el schema need y devuelve su ruta.
// Con una fila que no está en curso no escribe nada.
func BuildNeed(ctx context.Context, rootPath string, schemas map[string][]byte, id int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return "", err
	}
	defer root.Close()
	s, err := load(root, schemas)
	if err != nil {
		return "", err
	}
	i, ok := s.find(id)
	if !ok {
		return "", errNotFound
	}
	it := s.open[i]
	if it.Status != statusInProgress {
		return "", errNotInProgress
	}
	if it.Path == "" || it.Slice == "" {
		return "", errNoSlice
	}
	data, err := root.ReadFile(it.Path)
	if err != nil {
		return "", err
	}
	var f struct {
		Slices []struct {
			ID                 string          `json:"id"`
			Certification      bool            `json:"certification"`
			TurnPath           string          `json:"turn_path"`
			Goal               string          `json:"goal"`
			ScopeIn            []string        `json:"scope_in"`
			ScopeOut           []string        `json:"scope_out"`
			AcceptanceCriteria json.RawMessage `json:"acceptance_criteria"`
		} `json:"slices"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return "", fmt.Errorf("%s: %w", it.Path, err)
	}
	for _, sl := range f.Slices {
		if sl.ID != it.Slice {
			continue
		}
		n := needDoc{TurnPath: sl.TurnPath, Goal: sl.Goal, ScopeIn: sl.ScopeIn, ScopeOut: sl.ScopeOut, AcceptanceCriteria: sl.AcceptanceCriteria, FeaturePath: it.Path}
		if n.ScopeOut == nil {
			n.ScopeOut = []string{}
		}
		if !sl.Certification {
			n.SliceID = sl.ID
		}
		out, err := encodeNeed(n)
		if err != nil {
			return "", err
		}
		if err := contract.Validate(schemas, "need", out); err != nil {
			return "", fmt.Errorf("%w: need de la fila %d: %v", ErrRejected, id, err)
		}
		name := fmt.Sprintf("product/work/needs/%d.json", id)
		if err := writeFileAtomic(root, name, out); err != nil {
			return "", err
		}
		return name, nil
	}
	return "", fmt.Errorf("%w: %s no tiene el slice %s", ErrRejected, it.Path, it.Slice)
}

// encodeNeed escribe el need con sangría de dos espacios y sin escapar <, > ni &, como el que se arma a mano.
func encodeNeed(n needDoc) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
