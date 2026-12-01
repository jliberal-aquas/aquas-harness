package backlog

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNeedFor comprueba que needFor elige el slice de la fila, copia sus campos con feature_path y
// slice_id (sin slice_id en la certificación) y rechaza un slice que la feature no tiene.
func TestNeedFor(t *testing.T) {
	path := featurePath("u", "f")
	tests := []struct {
		name        string
		slice       string
		wantHas     []string
		wantMissing []string
		wantErr     bool
	}{
		{"slice normal", "S1", []string{`"slice_id": "S1"`, `"feature_path": "` + path + `"`, `"goal": "g"`}, nil, false},
		{"certificación", "S2", []string{`"feature_path": "` + path + `"`}, []string{"slice_id"}, false},
		{"slice inexistente", "S9", nil, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := needFor(Item{Path: path, Slice: tt.slice}, []byte(goodFeature))
			if (err != nil) != tt.wantErr {
				t.Fatalf("needFor(%s) error = %v, wantErr %v", tt.slice, err, tt.wantErr)
			}
			for _, w := range tt.wantHas {
				if !strings.Contains(string(got), w) {
					t.Errorf("needFor(%s) = %s, want que contenga %s", tt.slice, got, w)
				}
			}
			for _, w := range tt.wantMissing {
				if strings.Contains(string(got), w) {
					t.Errorf("needFor(%s) = %s, want sin %s", tt.slice, got, w)
				}
			}
		})
	}
}

// TestEncodeNeed comprueba la forma del need: sangría de dos espacios, sin escapar <, > ni &, y salto final.
func TestEncodeNeed(t *testing.T) {
	got, err := encodeNeed(needDoc{TurnPath: "t", Goal: "a <&>", ScopeIn: []string{"x"}, ScopeOut: []string{}, AcceptanceCriteria: []byte(`[]`), FeaturePath: "p"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"turn_path\": \"t\",\n  \"goal\": \"a <&>\",\n  \"scope_in\": [\n    \"x\"\n  ],\n  \"scope_out\": [],\n  \"acceptance_criteria\": [],\n  \"feature_path\": \"p\"\n}\n"
	if string(got) != want {
		t.Errorf("encodeNeed = %q, want %q", got, want)
	}
}

// TestBuildNeed comprueba que BuildNeed escribe el need de la fila en curso y que una fila pendiente o
// inexistente se rechaza con ErrRejected sin escribir nada.
func TestBuildNeed(t *testing.T) {
	schemas := canonSchemas(t)
	ctx := context.Background()
	tests := []struct {
		name      string
		id        int
		wantErr   bool
		wantWrite bool
	}{
		{"fila en curso", 1, false, true},
		{"fila pendiente", 2, true, false},
		{"fila inexistente", 99, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeFeature(t, root, "u", "f", goodFeature)
			writeBacklog(t, root, `[`+seedRow(1, "S1", "in_progress", 1)+`,`+seedRow(2, "S2", "pending", 2)+`]`)
			name, err := BuildNeed(ctx, root, schemas, tt.id)
			if tt.wantErr && !errors.Is(err, ErrRejected) {
				t.Fatalf("BuildNeed(%d) error = %v, want ErrRejected", tt.id, err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("BuildNeed(%d) error = %v", tt.id, err)
			}
			_, statErr := os.Stat(filepath.Join(root, "product", "work", "needs", strconv.Itoa(tt.id)+".json"))
			if wrote := statErr == nil; tt.wantWrite != wrote || (tt.wantWrite && name != "product/work/needs/1.json") {
				t.Errorf("BuildNeed(%d) = %q, escribió %v, want escribió %v", tt.id, name, wrote, tt.wantWrite)
			}
		})
	}
}
