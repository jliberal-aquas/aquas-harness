package backlog

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const goodFeature = `{"goal":"g","design":"d","depends_on":[],"integration_tests":["go test ./..."],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}`

// canonSchemas lee los schemas reales del canon de gobierno.
func canonSchemas(t *testing.T) map[string][]byte {
	t.Helper()
	dir := filepath.Join("..", "..", "..", ".aquas-governance", "config", "contracts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = b
	}
	return out
}

// writeFeature escribe un feature.json en una raíz temporal.
func writeFeature(t *testing.T, root, initiative, id, doc string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(featurePath(initiative, id)))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

// readFile lee un archivo del backlog de la raíz temporal como filas.
func readFile(t *testing.T, root, name string) []Item {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	var rows []Item
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

// TestAddRejectsInvalidFeature comprueba que un feature.json inválido no deja rastro.
func TestAddRejectsInvalidFeature(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	writeFeature(t, root, "users", "users-read", `{"goal":"g","design":"d","depends_on":[],"slices":[]}`)
	it := Item{Type: "slice", Initiative: "users", Feature: "users-read", Slice: "S1", Priority: 1, Paths: []string{"t.json"}}
	if _, err := Add(context.Background(), root, schemas, it, "2026-11-29T03:10:00Z"); !errors.Is(err, errInvalidFeature) {
		t.Fatalf("Add con feature inválida = %v, want errInvalidFeature", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("backlog.json existe tras un rechazo: %v", err)
	}
	if _, err := Add(context.Background(), root, schemas, Item{Type: "slice", Initiative: "users", Feature: "nada", Slice: "S1", Priority: 1, Paths: []string{"t.json"}}, "now"); !errors.Is(err, errUnknownFeature) {
		t.Errorf("Add sin feature.json = %v, want errUnknownFeature", err)
	}
	writeFeature(t, root, "users", "users-read", goodFeature)
	got, err := Add(context.Background(), root, schemas, it, "2026-11-29T03:10:00Z")
	if err != nil {
		t.Fatalf("Add con feature válida = %v", err)
	}
	rows := readFile(t, root, file)
	if len(rows) != 1 || rows[0].ID != got.ID || rows[0].Paths[0] != featurePath("users", "users-read") {
		t.Errorf("backlog.json = %+v", rows)
	}
}

// TestDoneAndCancelArchive comprueba que done y cancel mueven la fila al archivo.
func TestDoneAndCancelArchive(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	writeFeature(t, root, "users", "users-read", goodFeature)
	writeFeature(t, root, "users", "users-write", goodFeature)
	for _, f := range []string{"users-read", "users-write"} {
		it := Item{Type: "slice", Initiative: "users", Feature: f, Slice: "S1", Priority: 1, Paths: []string{"t.json"}}
		if _, err := Add(context.Background(), root, schemas, it, "2026-11-29T03:10:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	if err := Start(context.Background(), root, schemas, 1); err != nil {
		t.Fatal(err)
	}
	made, err := Done(context.Background(), root, schemas, 1, "2026-11-29T04:00:00Z")
	if err != nil || made == nil || made.Type != typeCertification {
		t.Fatalf("Done = %v, %v, want certification", made, err)
	}
	if _, err := Cancel(context.Background(), root, schemas, 2, "2026-11-29T04:00:00Z"); err != nil {
		t.Fatal(err)
	}
	open := readFile(t, root, file)
	archive := readFile(t, root, archiveFile)
	if len(open) != 1 || open[0].Type != typeCertification {
		t.Errorf("backlog.json = %+v, want solo la certification", open)
	}
	if len(archive) != 2 || archive[0].Status != statusDone || archive[1].Status != statusCancelled {
		t.Errorf("backlog-archive.json = %+v, want done y cancelled", archive)
	}
	if _, ok, err := Next(context.Background(), root, schemas); err != nil || !ok {
		t.Errorf("Next = %v, %v", ok, err)
	}
}

// TestLoadRejectsHandEditedBacklog comprueba que una edición a mano inválida se rechaza.
func TestLoadRejectsHandEditedBacklog(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "product", "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	two := `[{"id":1,"type":"slice","initiative":"u","feature":"f","slice":"S1","created_at":"2026-11-29T03:10:00Z","priority":1,"status":"in_progress","paths":["p"]},{"id":2,"type":"slice","initiative":"u","feature":"f","slice":"S2","created_at":"2026-11-29T03:10:00Z","priority":1,"status":"in_progress","paths":["p"]}]`
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(file)), []byte(two), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Next(context.Background(), root, schemas); !errors.Is(err, errInvalidBacklog) {
		t.Errorf("Next con dos en curso = %v, want errInvalidBacklog", err)
	}
}

// TestLoadRejectsDuplicateFeature comprueba que dos initiatives no repitan un id de feature.
func TestLoadRejectsDuplicateFeature(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	writeFeature(t, root, "one", "same", goodFeature)
	writeFeature(t, root, "two", "same", goodFeature)
	if _, _, err := Next(context.Background(), root, schemas); !errors.Is(err, errDuplicateFeature) {
		t.Errorf("Next = %v, want errDuplicateFeature", err)
	}
}

// TestOpenType comprueba que OpenType devuelve el tipo de la fila abierta y errNotFound si no existe.
func TestOpenType(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	writeFeature(t, root, "users", "users-read", goodFeature)
	ctx := context.Background()
	rows := []Item{
		{Type: typeSlice, Initiative: "users", Feature: "users-read", Slice: "S1", Priority: 1, Paths: []string{"t.json"}},
		{Type: typeInbox, Priority: 2, Paths: []string{"i.md"}},
	}
	for _, it := range rows {
		if _, err := Add(ctx, root, schemas, it, "2026-11-29T03:10:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name    string
		id      int
		want    string
		wantErr error
	}{
		{"slice", 1, typeSlice, nil},
		{"inbox", 2, typeInbox, nil},
		{"id inexistente", 99, "", errNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := OpenType(ctx, root, schemas, tt.id)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("OpenType(%d) error = %v, want %v", tt.id, err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("OpenType(%d) = %q, %v, want %q", tt.id, got, err, tt.want)
			}
		})
	}
}
