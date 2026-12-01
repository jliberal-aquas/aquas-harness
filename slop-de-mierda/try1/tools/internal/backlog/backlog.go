// Package backlog ordena y hace cumplir el backlog de AQUAS Driven Development:
// un solo ítem en curso, orden por tipo y luego por posición de la línea, salto
// por dependencias sin certificar y slice de certificación al final de cada feature.
package backlog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"
)

// Item es una fila de backlog.json o backlog-archive.json. Turn es el turn_id
// y lo llevan inbox y bug; el campo que no aplica al tipo va vacío. Priority
// solo existe en backlog.json; Path lo calcula add y next lo imprime.
type Item struct {
	ID         int    `json:"id"`
	Type       string `json:"type"`
	Initiative string `json:"initiative"`
	Feature    string `json:"feature"`
	Slice      string `json:"slice"`
	Turn       string `json:"turn"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	Priority   int    `json:"priority,omitempty"`
	Path       string `json:"path"`
}

const (
	typeBug   = "bug"
	typeInbox = "inbox"
	typeSlice = "slice"

	statusPending    = "pending"
	statusInProgress = "in_progress"
	statusPaused     = "paused"
	statusDone       = "done"
	statusCancelled  = "cancelled"
)

// typeRank fija el orden entre tipos: bug, inbox, slice.
var typeRank = map[string]int{typeBug: 0, typeInbox: 1, typeSlice: 2}

// timeLayout es la hora UTC con segundos de created_at y updated_at.
const timeLayout = "2006-01-02T15:04:05Z"

// feature es lo que el núcleo necesita de un feature.json.
type feature struct {
	path      string // ruta desde la raíz, con «/»
	dependsOn []string
	// certSlices son los ids de sus slices con certification: true, en el orden del archivo.
	certSlices []string
}

// state es el backlog en memoria.
type state struct {
	open     []Item             // backlog.json
	archive  []Item             // backlog-archive.json
	features map[string]feature // por id de feature
	now      func() time.Time   // reloj inyectable
}

// stamp devuelve la hora actual en UTC con el formato de created_at y updated_at.
func (s *state) stamp() string {
	return s.now().UTC().Format(timeLayout)
}

// ErrRejected es la base de todo rechazo por regla; main sale con 1 ante ella.
var ErrRejected = errors.New("rechazado")

// Errores centinela de cada regla; todos envuelven ErrRejected.
var (
	errNotFound         = fmt.Errorf("%w: no hay fila abierta con ese id", ErrRejected)
	errBusy             = fmt.Errorf("%w: ya hay un ítem en curso", ErrRejected)
	errOutOfOrder       = fmt.Errorf("%w: no es el siguiente ítem del backlog", ErrRejected)
	errNotPausable      = fmt.Errorf("%w: un inbox o un bug no se pausa", ErrRejected)
	errNotInProgress    = fmt.Errorf("%w: la fila no está en curso", ErrRejected)
	errNotReorderable   = fmt.Errorf("%w: reorder exige dos filas distintas de la misma initiative y del mismo tipo, y ninguna inbox", ErrRejected)
	errNotAddable       = fmt.Errorf("%w: add solo agrega slice, bug e inbox", ErrRejected)
	errBugNeedsTurn     = fmt.Errorf("%w: un bug exige -turn con el turno donde se vio el error", ErrRejected)
	errInboxNeedsTurn   = fmt.Errorf("%w: un inbox exige -turn con el turno donde llegó la necesidad", ErrRejected)
	errUnknownFeature   = fmt.Errorf("%w: la feature no tiene feature.json", ErrRejected)
	errDuplicateFeature = fmt.Errorf("%w: dos initiatives tienen una feature con el mismo id", ErrRejected)
	errInvalidFeature   = fmt.Errorf("%w: feature.json no cumple el schema feature", ErrRejected)
	errInvalidBacklog   = fmt.Errorf("%w: el backlog no cumple el schema backlog", ErrRejected)
)

// compare ordena por tipo; dentro de un tipo manda la posición de la línea,
// que conserva la ordenación estable.
func compare(a, b Item) int {
	return cmp.Compare(typeRank[a.Type], typeRank[b.Type])
}

// find devuelve la posición de la fila abierta con ese id y si existe.
func (s *state) find(id int) (int, bool) {
	i := slices.IndexFunc(s.open, func(it Item) bool { return it.ID == id })
	return i, i >= 0
}

// inProgress devuelve la fila en curso, si hay una.
func (s *state) inProgress() (Item, bool) {
	i := slices.IndexFunc(s.open, func(it Item) bool { return it.Status == statusInProgress })
	if i < 0 {
		return Item{}, false
	}
	return s.open[i], true
}

// certified dice si el último slice de certificación de la feature está done en el
// archivo y la feature no tiene filas abiertas.
func (s *state) certified(f string) bool {
	cs := s.features[f].certSlices
	if len(cs) == 0 {
		return false
	}
	last := cs[len(cs)-1]
	done := slices.ContainsFunc(s.archive, func(it Item) bool {
		return it.Type == typeSlice && it.Feature == f && it.Slice == last && it.Status == statusDone
	})
	return done && !slices.ContainsFunc(s.open, func(it Item) bool { return it.Feature == f })
}

// blocked dice si un slice o bug espera a una feature de la que depende sin certificar,
// o si es un slice de certificación y su feature aún tiene otra fila abierta.
func (s *state) blocked(it Item) (bool, error) {
	if it.Type != typeSlice && it.Type != typeBug {
		return false, nil
	}
	f, ok := s.features[it.Feature]
	if !ok {
		return false, fmt.Errorf("%w: %s", errUnknownFeature, it.Feature)
	}
	if it.Type == typeSlice && slices.Contains(f.certSlices, it.Slice) &&
		slices.ContainsFunc(s.open, func(o Item) bool { return o.Feature == it.Feature && o.ID != it.ID }) {
		return true, nil
	}
	for _, d := range f.dependsOn {
		if !s.certified(d) {
			return true, nil
		}
	}
	return false, nil
}

// next devuelve la primera fila pendiente o pausada en orden que no esté bloqueada.
func (s *state) next() (Item, bool, error) {
	var cands []Item
	for _, it := range s.open {
		if it.Status == statusPending || it.Status == statusPaused {
			cands = append(cands, it)
		}
	}
	slices.SortStableFunc(cands, compare)
	for _, it := range cands {
		b, err := s.blocked(it)
		if err != nil {
			return Item{}, false, err
		}
		if !b {
			return it, true, nil
		}
	}
	return Item{}, false, nil
}

// start pone en curso la fila que devuelve next, venga de pending o de paused.
func (s *state) start(id int) error {
	i, ok := s.find(id)
	if !ok {
		return fmt.Errorf("%w: %d", errNotFound, id)
	}
	if cur, ok := s.inProgress(); ok {
		return fmt.Errorf("%w: fila %d (en curso: %d)", errBusy, id, cur.ID)
	}
	nx, ok, err := s.next()
	if err != nil {
		return err
	}
	if !ok || nx.ID != id {
		return fmt.Errorf("%w: el siguiente es %d, no %d", errOutOfOrder, nx.ID, id)
	}
	s.open[i].Status = statusInProgress
	s.open[i].UpdatedAt = s.stamp()
	return nil
}

// pause deja en pausa un slice en curso y libera el lugar;
// el inbox y el bug no se pausan.
func (s *state) pause(id int) error {
	i, ok := s.find(id)
	if !ok {
		return fmt.Errorf("%w: %d", errNotFound, id)
	}
	if s.open[i].Type == typeInbox || s.open[i].Type == typeBug {
		return fmt.Errorf("%w: %d", errNotPausable, id)
	}
	if s.open[i].Status != statusInProgress {
		return fmt.Errorf("%w: %d", errNotInProgress, id)
	}
	s.open[i].Status = statusPaused
	s.open[i].UpdatedAt = s.stamp()
	return nil
}

// archiveRow quita la fila de open, le pone el estado final y la hora, la deja sin
// priority y la agrega al archivo.
func (s *state) archiveRow(i int, status string) {
	it := s.open[i]
	it.Status = status
	it.UpdatedAt = s.stamp()
	it.Priority = 0
	s.open = slices.Delete(s.open, i, i+1)
	s.archive = append(s.archive, it)
}

// cancel archiva cualquier fila abierta como cancelada.
func (s *state) cancel(id int) error {
	i, ok := s.find(id)
	if !ok {
		return fmt.Errorf("%w: %d", errNotFound, id)
	}
	s.archiveRow(i, statusCancelled)
	return nil
}

// done archiva la fila en curso como terminada.
func (s *state) done(id int) error {
	i, ok := s.find(id)
	if !ok {
		return fmt.Errorf("%w: %d", errNotFound, id)
	}
	if s.open[i].Status != statusInProgress {
		return fmt.Errorf("%w: %d", errNotInProgress, id)
	}
	s.archiveRow(i, statusDone)
	return nil
}

// add agrega al final una fila pendiente: slice, bug o inbox (bug e inbox exigen turn),
// con sus fechas y su path.
func (s *state) add(it Item) (Item, error) {
	if it.Type != typeSlice && it.Type != typeBug && it.Type != typeInbox {
		return Item{}, errNotAddable
	}
	if it.Type == typeInbox && it.Turn == "" {
		return Item{}, errInboxNeedsTurn
	}
	if it.Type == typeBug && it.Turn == "" {
		return Item{}, errBugNeedsTurn
	}
	it.ID = s.newID()
	it.Status = statusPending
	it.CreatedAt = s.stamp()
	it.UpdatedAt = it.CreatedAt
	switch it.Type {
	case typeInbox:
		it.Path = "product/work/turns/" + it.Turn + "/raw.json"
	case typeBug:
		it.Path = "product/work/turns/" + it.Turn + "/turn.json"
	default:
		it.Path = featurePath(it.Initiative, it.Feature)
	}
	s.open = append(s.open, it)
	return it, nil
}

// newID es 1 más el mayor id entre filas abiertas y archivadas.
func (s *state) newID() int {
	m := 0
	for _, it := range slices.Concat(s.open, s.archive) {
		m = max(m, it.ID)
	}
	return m + 1
}

// reorder mueve la línea id justo antes de la línea before. Exige dos filas abiertas
// distintas, de la misma initiative y del mismo tipo, y que ninguna sea inbox.
func (s *state) reorder(id, before int) error {
	i, ok := s.find(id)
	if !ok {
		return fmt.Errorf("%w: %d", errNotFound, id)
	}
	j, ok := s.find(before)
	if !ok {
		return fmt.Errorf("%w: %d", errNotFound, before)
	}
	a, b := s.open[i], s.open[j]
	if i == j || a.Type == typeInbox || a.Type != b.Type || a.Initiative != b.Initiative {
		return fmt.Errorf("%w: %d antes de %d", errNotReorderable, id, before)
	}
	s.open = slices.Delete(s.open, i, i+1)
	j, _ = s.find(before)
	a.UpdatedAt = s.stamp()
	s.open = slices.Insert(s.open, j, a)
	return nil
}
