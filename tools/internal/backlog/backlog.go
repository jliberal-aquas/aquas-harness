// Package backlog ordena y hace cumplir el backlog de AQUAS Driven Development:
// un solo ítem en curso, orden por tipo y luego por posición de la línea, salto
// por dependencias sin certificar y fila certification automática.
package backlog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// Item es una fila de backlog.json o backlog-archive.json. Turn es el turn_id
// y lo llevan inbox y bug; el campo que no aplica al tipo va vacío.
type Item struct {
	ID         int    `json:"id"`
	Type       string `json:"type"`
	Initiative string `json:"initiative"`
	Feature    string `json:"feature"`
	Slice      string `json:"slice"`
	Turn       string `json:"turn"`
	Status     string `json:"status"`
}

// Ready es la fila siguiente con las rutas que necesita quien la ejecuta.
type Ready struct {
	Item
	Paths []string `json:"paths"`
}

const (
	typeBug           = "bug"
	typeInbox         = "inbox"
	typeCertification = "certification"
	typeSlice         = "slice"

	statusPending    = "pending"
	statusInProgress = "in_progress"
	statusPaused     = "paused"
	statusDone       = "done"
	statusCancelled  = "cancelled"
)

// typeRank fija el orden entre tipos: bug, inbox, certification, slice.
var typeRank = map[string]int{typeBug: 0, typeInbox: 1, typeCertification: 2, typeSlice: 3}

// feature es lo que el núcleo necesita de un feature.json.
type feature struct {
	path      string // ruta desde la raíz, con «/»
	dependsOn []string
}

// state es el backlog en memoria.
type state struct {
	open     []Item             // backlog.json
	archive  []Item             // backlog-archive.json
	features map[string]feature // por id de feature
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
	errNotAddable       = fmt.Errorf("%w: add solo agrega slice, bug e inbox; la certification la crea aquas backlog al cerrar el último slice o bug de una feature", ErrRejected)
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

// certified dice si la feature tiene una certification terminada y ninguna fila abierta.
func (s *state) certified(f string) bool {
	done := slices.ContainsFunc(s.archive, func(it Item) bool {
		return it.Type == typeCertification && it.Feature == f && it.Status == statusDone
	})
	return done && !slices.ContainsFunc(s.open, func(it Item) bool { return it.Feature == f })
}

// blocked dice si un slice o bug espera a una feature de la que depende sin certificar.
func (s *state) blocked(it Item) (bool, error) {
	if it.Type != typeSlice && it.Type != typeBug {
		return false, nil
	}
	f, ok := s.features[it.Feature]
	if !ok {
		return false, fmt.Errorf("%w: %s", errUnknownFeature, it.Feature)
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
	return nil
}

// pause deja en pausa un slice o una certification en curso y libera el lugar;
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
	return nil
}

// archiveRow quita la fila de open, le pone el estado final y la agrega al archivo.
func (s *state) archiveRow(i int, status string) Item {
	it := s.open[i]
	it.Status = status
	s.open = slices.Delete(s.open, i, i+1)
	s.archive = append(s.archive, it)
	return it
}

// cancel archiva cualquier fila abierta como cancelada y, si era el último slice
// o bug abierto de una feature con uno terminado, crea y devuelve la certification.
func (s *state) cancel(id int) (*Item, error) {
	i, ok := s.find(id)
	if !ok {
		return nil, fmt.Errorf("%w: %d", errNotFound, id)
	}
	return s.certifyIfLast(s.archiveRow(i, statusCancelled)), nil
}

// certifyIfLast crea la certification de la feature de it si it es slice o bug,
// no queda fila abierta de esa feature y el archivo trae un slice o bug terminado.
func (s *state) certifyIfLast(it Item) *Item {
	if it.Type != typeSlice && it.Type != typeBug {
		return nil
	}
	if slices.ContainsFunc(s.open, func(o Item) bool { return o.Feature == it.Feature }) {
		return nil
	}
	hasDone := slices.ContainsFunc(s.archive, func(a Item) bool {
		return (a.Type == typeSlice || a.Type == typeBug) && a.Feature == it.Feature && a.Status == statusDone
	})
	if !hasDone {
		return nil
	}
	c := Item{ID: s.newID(), Type: typeCertification, Initiative: it.Initiative, Feature: it.Feature, Status: statusPending}
	s.open = append(s.open, c)
	return &c
}

// done archiva la fila en curso y, si era el último slice o bug de su feature,
// crea y devuelve la fila certification.
func (s *state) done(id int) (*Item, error) {
	i, ok := s.find(id)
	if !ok {
		return nil, fmt.Errorf("%w: %d", errNotFound, id)
	}
	if s.open[i].Status != statusInProgress {
		return nil, fmt.Errorf("%w: %d", errNotInProgress, id)
	}
	return s.certifyIfLast(s.archiveRow(i, statusDone)), nil
}

// add agrega al final una fila pendiente: slice, bug o inbox (bug e inbox exigen turn).
// La certification la crean done y cancel.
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
	s.open = append(s.open, it)
	return it, nil
}

// paths deduce las rutas que necesita quien ejecuta la fila: inbox, su turn.json;
// slice, su feature.json; bug, feature.json y turn.json; certification, certificationPaths.
func (s *state) paths(it Item) []string {
	turn := "product/work/turns/" + it.Turn + "/turn.json"
	switch it.Type {
	case typeInbox:
		return []string{turn}
	case typeBug:
		return []string{featurePath(it.Initiative, it.Feature), turn}
	case typeCertification:
		return s.certificationPaths(it.Initiative, it.Feature)
	}
	return []string{featurePath(it.Initiative, it.Feature)}
}

// newID es 1 más el mayor id entre filas abiertas y archivadas.
func (s *state) newID() int {
	m := 0
	for _, it := range slices.Concat(s.open, s.archive) {
		m = max(m, it.ID)
	}
	return m + 1
}

// dependents devuelve, ordenadas, las features que dependen de f directa o transitivamente.
func (s *state) dependents(f string) []string {
	seen := map[string]bool{f: true}
	queue := []string{f}
	var out []string
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for id, ft := range s.features {
			if !seen[id] && slices.Contains(ft.dependsOn, cur) {
				seen[id] = true
				out = append(out, id)
				queue = append(queue, id)
			}
		}
	}
	slices.Sort(out)
	return out
}

// certificationPaths lista el feature.json de f y el de cada dependiente ya certificado.
func (s *state) certificationPaths(initiative, f string) []string {
	own := s.features[f].path
	if own == "" {
		own = featurePath(initiative, f)
	}
	paths := []string{own}
	for _, d := range s.dependents(f) {
		if s.certified(d) {
			paths = append(paths, s.features[d].path)
		}
	}
	return paths
}
