package backlog

import (
	"bytes"
	"encoding/json"
	"fmt"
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

// needFor elige el slice de la fila en feature.json y arma su need con feature_path y slice_id (sin
// slice_id si el slice es de certificación). Trabaja con datos en memoria.
func needFor(it Item, featureData []byte) ([]byte, error) {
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
	if err := json.Unmarshal(featureData, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", it.Path, err)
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
		return encodeNeed(n)
	}
	return nil, fmt.Errorf("%w: %s no tiene el slice %s", ErrRejected, it.Path, it.Slice)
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
