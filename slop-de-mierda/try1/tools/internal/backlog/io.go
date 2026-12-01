package backlog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"aquas-tools/tools/internal/contract"
)

const (
	// file es el backlog abierto, desde la raíz del repositorio.
	file = "product/work/backlog.json"
	// archiveFile guarda las filas cerradas (done y cancelled).
	archiveFile = "product/work/backlog-archive.json"

	featureGlob = "product/work/initiatives/*/features/*/feature.json"
)

// featurePath devuelve la ruta del feature.json de una feature.
func featurePath(initiative, feature string) string {
	return "product/work/initiatives/" + initiative + "/features/" + feature + "/feature.json"
}

// writeFileAtomic escribe en un temporal y lo renombra, para no dejar un
// archivo a medio escribir.
func writeFileAtomic(root *os.Root, name string, data []byte) error {
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	tmp := name + ".tmp"
	if err := root.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := root.Rename(tmp, name); err != nil {
		_ = root.Remove(tmp) // limpieza de mejor esfuerzo; el error que importa es el de Rename
		return err
	}
	return nil
}

// readRows lee un archivo de filas; ausente significa lista vacía. Valida contra el schema backlog.
func readRows(root *os.Root, schemas map[string][]byte, name string) ([]Item, error) {
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := contract.Validate(schemas, "backlog", data); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", errInvalidBacklog, name, err)
	}
	var rows []Item
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return rows, nil
}

// load lee y valida los dos archivos y descubre las features.
func load(root *os.Root, schemas map[string][]byte) (*state, error) {
	s := &state{features: map[string]feature{}, now: time.Now}
	var err error
	if s.open, err = readRows(root, schemas, file); err != nil {
		return nil, err
	}
	if s.archive, err = readRows(root, schemas, archiveFile); err != nil {
		return nil, err
	}
	paths, err := fs.Glob(root.FS(), featureGlob)
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		id := strings.Split(p, "/")[5]
		if prev, dup := s.features[id]; dup {
			return nil, fmt.Errorf("%w: %s y %s", errDuplicateFeature, prev.path, p)
		}
		data, err := root.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var f struct {
			DependsOn []string `json:"depends_on"`
			Slices    []struct {
				ID            string `json:"id"`
				Certification bool   `json:"certification"`
			} `json:"slices"`
		}
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		ft := feature{path: p, dependsOn: f.DependsOn}
		for _, sl := range f.Slices {
			if sl.Certification {
				ft.certSlices = append(ft.certSlices, sl.ID)
			}
		}
		s.features[id] = ft
	}
	return s, nil
}

// encode serializa y valida las filas; la lista vacía se escribe «[]».
func encode(schemas map[string][]byte, name string, rows []Item) ([]byte, error) {
	data, err := marshalRows(rows)
	if err != nil {
		return nil, err
	}
	if err := contract.Validate(schemas, "backlog", data); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", errInvalidBacklog, name, err)
	}
	return data, nil
}

// sortAndNumber ordena las filas abiertas por compare (estable) y numera priority desde 1.
func (s *state) sortAndNumber() {
	slices.SortStableFunc(s.open, compare)
	for i := range s.open {
		s.open[i].Priority = i + 1
	}
}

// save ordena y numera, valida los dos archivos antes de escribir y luego los escribe: primero el archivo, después backlog.json.
func (s *state) save(root *os.Root, schemas map[string][]byte) error {
	s.sortAndNumber()
	open, err := encode(schemas, file, s.open)
	if err != nil {
		return err
	}
	archive, err := encode(schemas, archiveFile, s.archive)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(root, archiveFile, archive); err != nil {
		return err
	}
	return writeFileAtomic(root, file, open)
}

// mutate abre la raíz, carga, aplica la regla y guarda si la regla pasó.
func mutate(ctx context.Context, rootPath string, schemas map[string][]byte, rule func(*os.Root, *state) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return err
	}
	defer root.Close()
	s, err := load(root, schemas)
	if err != nil {
		return err
	}
	if err := rule(root, s); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.save(root, schemas)
}

// checkFeature exige que el feature.json exista y cumpla el schema feature.
func checkFeature(root *os.Root, schemas map[string][]byte, p string) error {
	data, err := root.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", errUnknownFeature, p)
	}
	if err != nil {
		return err
	}
	if err := contract.Validate(schemas, "feature", data); err != nil {
		return fmt.Errorf("%w: %s: %v", errInvalidFeature, p, err)
	}
	return nil
}

// Add valida la feature (slice y bug), agrega la fila y guarda; no escribe nada si algo falla.
func Add(ctx context.Context, rootPath string, schemas map[string][]byte, it Item) (Item, error) {
	var added Item
	err := mutate(ctx, rootPath, schemas, func(root *os.Root, s *state) error {
		if it.Type == typeSlice || it.Type == typeBug {
			if err := checkFeature(root, schemas, featurePath(it.Initiative, it.Feature)); err != nil {
				return err
			}
		}
		var err error
		added, err = s.add(it)
		return err
	})
	return added, err
}

// Next devuelve la siguiente fila a ejecutar; no escribe.
func Next(ctx context.Context, rootPath string, schemas map[string][]byte) (Item, bool, error) {
	if err := ctx.Err(); err != nil {
		return Item{}, false, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return Item{}, false, err
	}
	defer root.Close()
	s, err := load(root, schemas)
	if err != nil {
		return Item{}, false, err
	}
	return s.next()
}

// OpenType devuelve el tipo de la fila abierta con ese id; no escribe.
func OpenType(ctx context.Context, rootPath string, schemas map[string][]byte, id int) (string, error) {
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
	return s.open[i].Type, nil
}

// Start pone la fila en curso.
func Start(ctx context.Context, rootPath string, schemas map[string][]byte, id int) error {
	return mutate(ctx, rootPath, schemas, func(_ *os.Root, s *state) error { return s.start(id) })
}

// Pause pone en pausa un slice en curso.
func Pause(ctx context.Context, rootPath string, schemas map[string][]byte, id int) error {
	return mutate(ctx, rootPath, schemas, func(_ *os.Root, s *state) error { return s.pause(id) })
}

// Cancel archiva la fila como cancelada.
func Cancel(ctx context.Context, rootPath string, schemas map[string][]byte, id int) error {
	return mutate(ctx, rootPath, schemas, func(_ *os.Root, s *state) error { return s.cancel(id) })
}

// Done archiva la fila como terminada.
func Done(ctx context.Context, rootPath string, schemas map[string][]byte, id int) error {
	return mutate(ctx, rootPath, schemas, func(_ *os.Root, s *state) error { return s.done(id) })
}

// Reorder deja la fila id justo antes de la fila before; no escribe si alguna regla falla.
func Reorder(ctx context.Context, rootPath string, schemas map[string][]byte, id, before int) error {
	return mutate(ctx, rootPath, schemas, func(_ *os.Root, s *state) error { return s.reorder(id, before) })
}

// marshalRows escribe el arreglo JSON con una fila por línea, para que el orden
// de las líneas sea la prioridad y el diff de git muestre una fila por cambio.
func marshalRows(rows []Item) ([]byte, error) {
	if len(rows) == 0 {
		return []byte("[]\n"), nil
	}
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, it := range rows {
		line, err := json.Marshal(it)
		if err != nil {
			return nil, err
		}
		b.WriteString("  ")
		b.Write(line)
		if i < len(rows)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	return b.Bytes(), nil
}

// Turn registra un mensaje y el turn.json de un turno, aplica las reglas del inbox
// y devuelve el estado del backlog. No escribe nada si alguna regla o schema falla.
func Turn(ctx context.Context, rootPath string, schemas map[string][]byte, in []byte, toCurrent bool) (Summary, error) {
	if err := ctx.Err(); err != nil {
		return Summary{}, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return Summary{}, err
	}
	defer root.Close()
	s, err := load(root, schemas)
	if err != nil {
		return Summary{}, err
	}
	ruleErr := writeTurn(root, s, schemas, in, toCurrent)
	// Se relee el disco: tras un rechazo el estado en memoria puede traer cambios sin guardar.
	fresh, err := load(root, schemas)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{Open: fresh.open}
	if cur, ok := fresh.inProgress(); ok {
		sum.Next, sum.HasNext = cur, true
		return sum, ruleErr
	}
	nx, ok, err := fresh.next()
	if err != nil {
		return sum, err
	}
	sum.Next, sum.HasNext = nx, ok
	return sum, ruleErr
}

// writeTurn lee los archivos previos, deja decidir a applyTurn y escribe: backlog si cambió, raw.json y turn.json.
func writeTurn(root *os.Root, s *state, schemas map[string][]byte, in []byte, toCurrent bool) error {
	env, nt, err := parseTurn(schemas, in)
	if err != nil {
		return err
	}
	dir := "product/work/turns/" + nt.TurnID + "/"
	rawPrev, err := readOptional(root, dir+"raw.json")
	if err != nil {
		return err
	}
	turnPrev, err := readOptional(root, dir+"turn.json")
	if err != nil {
		return err
	}
	plan, err := s.applyTurn(schemas, env, nt, toCurrent, rawPrev, turnPrev)
	if err != nil {
		return err
	}
	if plan.BacklogChanged {
		if err := s.save(root, schemas); err != nil {
			return err
		}
	}
	if err := writeFileAtomic(root, plan.Dir+"raw.json", plan.Raw); err != nil {
		return err
	}
	return writeFileAtomic(root, plan.Dir+"turn.json", plan.Turn)
}

// readOptional lee un archivo; si no existe devuelve nil sin error.
func readOptional(root *os.Root, name string) ([]byte, error) {
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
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
	out, err := needFor(it, data)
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
