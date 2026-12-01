package backlog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const goodFeature = `{"goal":"g","design":"d","depends_on":[],"integration_tests":["go test ./..."],"slices":[{"id":"S1","turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]},{"id":"S2","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["TestX"]}]}`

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
	it := Item{Type: "slice", Initiative: "users", Feature: "users-read", Slice: "S1"}
	if _, err := Add(context.Background(), root, schemas, it); !errors.Is(err, errInvalidFeature) {
		t.Fatalf("Add con feature inválida = %v, want errInvalidFeature", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("backlog.json existe tras un rechazo: %v", err)
	}
	if _, err := Add(context.Background(), root, schemas, Item{Type: "slice", Initiative: "users", Feature: "nada", Slice: "S1"}); !errors.Is(err, errUnknownFeature) {
		t.Errorf("Add sin feature.json = %v, want errUnknownFeature", err)
	}
	writeFeature(t, root, "users", "users-read", goodFeature)
	got, err := Add(context.Background(), root, schemas, it)
	if err != nil {
		t.Fatalf("Add con feature válida = %v", err)
	}
	rows := readFile(t, root, file)
	if len(rows) != 1 || rows[0].ID != got.ID || rows[0].Slice != "S1" {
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
		it := Item{Type: "slice", Initiative: "users", Feature: f, Slice: "S1"}
		if _, err := Add(context.Background(), root, schemas, it); err != nil {
			t.Fatal(err)
		}
	}
	if err := Start(context.Background(), root, schemas, 1); err != nil {
		t.Fatal(err)
	}
	if err := Done(context.Background(), root, schemas, 1); err != nil {
		t.Fatal(err)
	}
	if err := Cancel(context.Background(), root, schemas, 2); err != nil {
		t.Fatal(err)
	}
	open := readFile(t, root, file)
	archive := readFile(t, root, archiveFile)
	if len(open) != 0 {
		t.Errorf("backlog.json = %+v, want vacío", open)
	}
	if len(archive) != 2 || archive[0].Status != statusDone || archive[1].Status != statusCancelled {
		t.Errorf("backlog-archive.json = %+v, want done y cancelled", archive)
	}
	if _, ok, err := Next(context.Background(), root, schemas); err != nil || ok {
		t.Errorf("Next = %v, %v, want ninguna fila", ok, err)
	}
}

// TestLoadRejectsHandEditedBacklog comprueba que una edición a mano inválida se rechaza.
func TestLoadRejectsHandEditedBacklog(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "product", "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	two := `[` + seedRow(1, "S1", "in_progress", 1) + `,` + seedRow(2, "S2", "in_progress", 2) + `]`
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
	writeBacklog(t, root, `[`+seedRow(1, "S1", "pending", 1)+`,`+seedInbox(2, "20261129-000000", 2)+`]`)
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

// seedRow devuelve el JSON de una fila slice de la feature u/f con fechas y path válidos.
func seedRow(id int, slice, status string, priority int) string {
	return fmt.Sprintf(`{"id":%d,"type":"slice","initiative":"u","feature":"f","slice":"%s","turn":"","status":"%s","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-11-30T12:00:00Z","priority":%d,"path":"product/work/initiatives/u/features/f/feature.json"}`, id, slice, status, priority)
}

// seedInbox devuelve el JSON de una fila inbox con fechas y path válidos.
func seedInbox(id int, turn string, priority int) string {
	return fmt.Sprintf(`{"id":%d,"type":"inbox","initiative":"","feature":"","slice":"","turn":"%s","status":"pending","created_at":"2026-11-30T12:00:00Z","updated_at":"2026-11-30T12:00:00Z","priority":%d,"path":"product/work/turns/%s/raw.json"}`, id, turn, priority, turn)
}

// writeBacklog escribe backlog.json en una raíz temporal con el texto dado.
func writeBacklog(t *testing.T, root, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestEncodeOneRowPerLine comprueba que encode escribe un arreglo JSON con una fila por línea.
func TestEncodeOneRowPerLine(t *testing.T) {
	schemas := canonSchemas(t)
	rows := []Item{
		{ID: 1, Type: typeSlice, Initiative: "u", Feature: "f", Slice: "S1", Status: statusPending, CreatedAt: "2026-11-30T12:00:00Z", UpdatedAt: "2026-11-30T12:00:00Z", Priority: 1, Path: "product/work/initiatives/u/features/f/feature.json"},
		{ID: 2, Type: typeInbox, Turn: "20261129-000000", Status: statusPending, CreatedAt: "2026-11-30T12:00:00Z", UpdatedAt: "2026-11-30T12:00:00Z", Priority: 2, Path: "product/work/turns/20261129-000000/raw.json"},
	}
	got, err := encode(schemas, file, rows)
	if err != nil {
		t.Fatal(err)
	}
	want := "[\n  " + seedRow(1, "S1", "pending", 1) + ",\n  " + seedInbox(2, "20261129-000000", 2) + "\n]\n"
	if string(got) != want {
		t.Errorf("encode = %q, want %q", got, want)
	}
	empty, err := encode(schemas, file, nil)
	if err != nil || string(empty) != "[]\n" {
		t.Errorf("encode(nil) = %q, %v, want \"[]\\n\"", empty, err)
	}
}

// validRow arma una fila válida del tipo dado para las pruebas del schema.
func validRow(typ, status string) Item {
	it := Item{ID: 1, Type: typ, Status: status, CreatedAt: "2026-11-30T12:00:00Z", UpdatedAt: "2026-11-30T12:00:00Z", Priority: 1}
	switch typ {
	case typeInbox:
		it.Turn = "20261129-000000"
		it.Path = "product/work/turns/20261129-000000/raw.json"
	case typeBug:
		it.Initiative, it.Feature, it.Slice, it.Turn = "u", "f", "S1", "20261129-000000"
		it.Path = "product/work/turns/20261129-000000/turn.json"
	default:
		it.Initiative, it.Feature, it.Slice = "u", "f", "S1"
		it.Path = "product/work/initiatives/u/features/f/feature.json"
	}
	return it
}

// TestSchemaRejectsPausedInboxAndBug comprueba las reglas del schema backlog: paused, type, path, fechas y priority.
func TestSchemaRejectsPausedInboxAndBug(t *testing.T) {
	schemas := canonSchemas(t)
	with := func(it Item, f func(*Item)) Item { f(&it); return it }
	tests := []struct {
		name string
		row  Item
		ok   bool
	}{
		{"inbox paused", validRow(typeInbox, statusPaused), false},
		{"bug paused", validRow(typeBug, statusPaused), false},
		{"bug pending", validRow(typeBug, statusPending), true},
		{"bug sin turn", with(validRow(typeBug, statusPending), func(i *Item) { i.Turn = "" }), false},
		{"slice paused", validRow(typeSlice, statusPaused), true},
		{"type certification", with(validRow(typeSlice, statusPending), func(i *Item) { i.Type = "certification" }), false},
		{"slice con path de inbox", with(validRow(typeSlice, statusPending), func(i *Item) { i.Path = "product/work/turns/20261129-000000/raw.json" }), false},
		{"inbox con path de bug", with(validRow(typeInbox, statusPending), func(i *Item) { i.Path = "product/work/turns/20261129-000000/turn.json" }), false},
		{"bug con path de slice", with(validRow(typeBug, statusPending), func(i *Item) { i.Path = "product/work/initiatives/u/features/f/feature.json" }), false},
		{"fecha sin Z", with(validRow(typeSlice, statusPending), func(i *Item) { i.CreatedAt = "2026-11-30T12:00:00" }), false},
		{"fecha con offset", with(validRow(typeSlice, statusPending), func(i *Item) { i.UpdatedAt = "2026-11-30T12:00:00+00:00" }), false},
		{"abierta sin priority", with(validRow(typeSlice, statusPending), func(i *Item) { i.Priority = 0 }), false},
		{"archivada con priority", validRow(typeSlice, statusDone), false},
		{"archivada sin priority", with(validRow(typeSlice, statusDone), func(i *Item) { i.Priority = 0 }), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := encode(schemas, file, []Item{tt.row})
			if (err == nil) != tt.ok {
				t.Errorf("encode(%s) = %v, want ok=%v", tt.name, err, tt.ok)
			}
		})
	}
}

// TestSaveSortsAndNumbersPriority comprueba que save ordena por tipo y posición y numera priority desde 1.
func TestSaveSortsAndNumbersPriority(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "product", "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	mk := func(id int, typ string) Item {
		it := validRow(typ, statusPending)
		it.ID, it.Priority = id, 0
		return it
	}
	s := &state{open: []Item{mk(1, typeSlice), mk(2, typeInbox), mk(3, typeSlice), mk(4, typeBug), mk(5, typeInbox)}}
	if err := s.save(r, schemas); err != nil {
		t.Fatal(err)
	}
	rows := readFile(t, root, file)
	var gotIDs []int
	for i, it := range rows {
		gotIDs = append(gotIDs, it.ID)
		if it.Priority != i+1 {
			t.Errorf("fila %d en la línea %d tiene priority %d, want %d", it.ID, i+1, it.Priority, i+1)
		}
	}
	if want := []int{4, 2, 5, 1, 3}; !slices.Equal(gotIDs, want) {
		t.Errorf("orden = %v, want %v", gotIDs, want)
	}
}

// TestArchivedRowsHaveNoPriority comprueba que una fila archivada pierde priority y la numeración de las abiertas se cierra.
func TestArchivedRowsHaveNoPriority(t *testing.T) {
	schemas := canonSchemas(t)
	root := t.TempDir()
	writeFeature(t, root, "u", "f", goodFeature)
	writeBacklog(t, root, `[`+seedRow(1, "S1", "in_progress", 1)+`,`+seedRow(2, "S2", "pending", 2)+`]`)
	if err := Done(context.Background(), root, schemas, 1); err != nil {
		t.Fatal(err)
	}
	archive := readFile(t, root, archiveFile)
	if len(archive) != 1 || archive[0].Priority != 0 {
		t.Errorf("backlog-archive.json = %+v, want una fila sin priority", archive)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(archiveFile)))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("priority")) {
		t.Errorf("backlog-archive.json contiene priority:\n%s", data)
	}
	open := readFile(t, root, file)
	if len(open) != 1 || open[0].ID != 2 || open[0].Priority != 1 {
		t.Errorf("backlog.json = %+v, want la fila 2 con priority 1", open)
	}
}
