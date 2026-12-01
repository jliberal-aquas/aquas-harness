package backlog

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// t0 es la hora fija del reloj de las pruebas.
var t0 = time.Date(2026, 11, 30, 12, 40, 0, 0, time.UTC)

// stampOf devuelve la hora de t0 más d, con el formato de created_at.
func stampOf(d time.Duration) string { return t0.Add(d).Format(timeLayout) }

// row arma una fila abierta mínima para las pruebas del núcleo.
func row(id int, typ, feat, status string) Item {
	return Item{ID: id, Type: typ, Initiative: "i", Feature: feat, Status: status}
}

// newState arma un estado con las features dadas y sus dependencias.
func newState(open []Item, deps map[string][]string) *state {
	s := &state{open: open, features: map[string]feature{}, now: func() time.Time { return t0 }}
	for f, d := range deps {
		s.features[f] = feature{path: featurePath("i", f), dependsOn: d, certSlices: []string{"SC"}}
	}
	return s
}

// certify agrega al archivo el slice de certificación (SC) terminado de la feature.
func certify(s *state, id int, feat string) {
	it := row(id, typeSlice, feat, statusDone)
	it.Slice = "SC"
	s.archive = append(s.archive, it)
}

// certRow arma la fila abierta del slice de certificación (SC) de la feature.
func certRow(id int, feat, status string) Item {
	it := row(id, typeSlice, feat, status)
	it.Slice = "SC"
	return it
}

// ids devuelve los ids de las filas en el mismo orden.
func ids(rows []Item) []int {
	var out []int
	for _, it := range rows {
		out = append(out, it.ID)
	}
	return out
}

// TestNextOrdersByTypeThenLineIncludingPaused comprueba el orden: tipo y luego posición de la línea, con pending y paused.
func TestNextOrdersByTypeThenLineIncludingPaused(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", statusPending),
		row(2, typeSlice, "z", statusPending),
		row(3, typeInbox, "", statusPaused),
		row(4, typeBug, "a", statusPending),
		row(5, typeBug, "a", statusPaused),
		row(6, typeSlice, "a", statusPaused),
		row(7, typeInbox, "", statusPending),
	}, map[string][]string{"a": nil, "z": nil})
	want := []int{4, 5, 3, 7, 1, 2, 6}
	var got []int
	for len(s.open) > 0 {
		nx, ok, err := s.next()
		if err != nil || !ok {
			t.Fatalf("next() = %v, %v, %v", nx, ok, err)
		}
		got = append(got, nx.ID)
		s.open = slices.DeleteFunc(s.open, func(it Item) bool { return it.ID == nx.ID })
	}
	if !slices.Equal(got, want) {
		t.Errorf("orden = %v, want %v", got, want)
	}
}

// TestStartRejectsSecondInProgress comprueba que no hay dos ítems en curso.
func TestStartRejectsSecondInProgress(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", statusInProgress),
		row(2, typeSlice, "a", statusPending),
	}, map[string][]string{"a": nil})
	if err := s.start(2); !errors.Is(err, errBusy) {
		t.Errorf("start(2) = %v, want errBusy", err)
	}
	if err := s.start(1); !errors.Is(err, errBusy) {
		t.Errorf("start(1) en curso = %v, want errBusy", err)
	}
}

// TestPauseRejectsInboxAndBug comprueba que un inbox o un bug en curso no se pausan y que un slice sí.
func TestPauseRejectsInboxAndBug(t *testing.T) {
	for _, typ := range []string{typeInbox, typeBug} {
		s := newState([]Item{row(1, typ, "a", statusInProgress)}, map[string][]string{"a": nil})
		if err := s.pause(1); !errors.Is(err, errNotPausable) {
			t.Errorf("pause(%s) = %v, want errNotPausable", typ, err)
		}
		if s.open[0].Status != statusInProgress {
			t.Errorf("pause(%s) cambió el estado a %s", typ, s.open[0].Status)
		}
	}
	for _, typ := range []string{typeSlice} {
		s := newState([]Item{row(1, typ, "a", statusInProgress)}, map[string][]string{"a": nil})
		if err := s.pause(1); err != nil || s.open[0].Status != statusPaused {
			t.Errorf("pause(%s) = %v, estado %s, want paused", typ, err, s.open[0].Status)
		}
	}
	s := newState([]Item{row(1, typeSlice, "a", statusPending)}, map[string][]string{"a": nil})
	if err := s.pause(1); !errors.Is(err, errNotInProgress) {
		t.Errorf("pause de pending = %v, want errNotInProgress", err)
	}
	if err := s.pause(9); !errors.Is(err, errNotFound) {
		t.Errorf("pause(9) = %v, want errNotFound", err)
	}
}

// TestPauseKeepsPlaceInLine comprueba que pausar libera el lugar, que la fila pausada sigue en el orden y que se reanuda cuando es la siguiente.
func TestPauseKeepsPlaceInLine(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", statusInProgress),
		row(2, typeBug, "a", statusPending),
	}, map[string][]string{"a": nil})
	if err := s.pause(1); err != nil {
		t.Fatal(err)
	}
	if err := s.start(2); err != nil {
		t.Fatalf("start(2) tras pausar = %v", err)
	}
	if err := s.done(2); err != nil {
		t.Fatal(err)
	}
	if nx, ok, err := s.next(); err != nil || !ok || nx.ID != 1 {
		t.Fatalf("next() = %v %v %v, want la fila pausada 1", nx, ok, err)
	}
	if err := s.start(1); err != nil {
		t.Fatalf("reanudar fila pausada = %v", err)
	}
	if s.open[0].Status != statusInProgress {
		t.Errorf("fila 1 = %+v, want in_progress", s.open[0])
	}
}

// TestStartOnlyNext comprueba que start acepta solo el id que devuelve next, sea pending o paused.
func TestStartOnlyNext(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", statusPending),
		row(2, typeBug, "a", statusPending),
		row(3, typeSlice, "a", statusPaused),
	}, map[string][]string{"a": nil})
	if err := s.start(1); !errors.Is(err, errOutOfOrder) {
		t.Errorf("start(1) = %v, want errOutOfOrder", err)
	}
	if err := s.start(3); !errors.Is(err, errOutOfOrder) {
		t.Errorf("start(3) pausada fuera de orden = %v, want errOutOfOrder", err)
	}
	if err := s.start(9); !errors.Is(err, errNotFound) {
		t.Errorf("start(9) = %v, want errNotFound", err)
	}
	if err := s.start(2); err != nil {
		t.Errorf("start(2) = %v", err)
	}
	p := newState([]Item{row(1, typeSlice, "a", statusPaused)}, map[string][]string{"a": nil})
	if err := p.start(1); err != nil {
		t.Errorf("start(1) pausada y siguiente = %v", err)
	}
}

// TestNextSkipsUncertifiedDependency comprueba el salto por dependencias sin certificar.
func TestNextSkipsUncertifiedDependency(t *testing.T) {
	s := newState([]Item{row(1, typeSlice, "b", statusPending)},
		map[string][]string{"a": nil, "b": {"a"}})
	if _, ok, err := s.next(); ok || err != nil {
		t.Fatalf("sin certificar: next() ok=%v err=%v, want ninguna", ok, err)
	}
	certify(s, 10, "a")
	if nx, ok, err := s.next(); !ok || err != nil || nx.ID != 1 {
		t.Fatalf("certificada: next() = %v %v %v, want fila 1", nx, ok, err)
	}
	s.open = append(s.open, row(2, typeBug, "a", statusPending))
	if s.certified("a") {
		t.Errorf("a con fila abierta sigue certificada")
	}
	// el bug de a no depende de nada: sale primero; el slice de b queda detrás.
	if nx, ok, err := s.next(); !ok || err != nil || nx.ID != 2 {
		t.Fatalf("con bug abierto: next() = %v %v %v, want fila 2", nx, ok, err)
	}
	s.open = []Item{row(3, typeSlice, "zz", statusPending)}
	if _, _, err := s.next(); !errors.Is(err, errUnknownFeature) {
		t.Errorf("feature sin feature.json: err = %v, want errUnknownFeature", err)
	}
}

// TestDoneAndCancelCreateNoRow comprueba que done y cancel solo archivan, aunque sea la última fila de la feature.
func TestDoneAndCancelCreateNoRow(t *testing.T) {
	deps := map[string][]string{"a": nil}
	s := newState([]Item{row(1, typeSlice, "a", statusInProgress)}, deps)
	if err := s.done(1); err != nil {
		t.Fatal(err)
	}
	if len(s.open) != 0 || len(s.archive) != 1 || s.archive[0].Status != statusDone {
		t.Errorf("tras done: open=%+v archive=%+v, want solo la fila archivada", s.open, s.archive)
	}
	c := newState([]Item{row(2, typeSlice, "a", statusPending)}, deps)
	c.archive = []Item{row(1, typeSlice, "a", statusDone)}
	if err := c.cancel(2); err != nil {
		t.Fatal(err)
	}
	if len(c.open) != 0 || len(c.archive) != 2 || c.archive[1].Status != statusCancelled {
		t.Errorf("tras cancel: open=%+v archive=%+v, want solo la fila archivada", c.open, c.archive)
	}
}

// TestCertificationSliceWaitsForItsFeature comprueba que el slice de certificación espera mientras otra fila de su feature esté abierta.
func TestCertificationSliceWaitsForItsFeature(t *testing.T) {
	s := newState([]Item{certRow(1, "a", statusPending), row(2, typeSlice, "a", statusPending)}, map[string][]string{"a": nil})
	if nx, ok, err := s.next(); err != nil || !ok || nx.ID != 2 {
		t.Fatalf("next() = %v %v %v, want fila 2 antes de la certificación", nx, ok, err)
	}
	s.open = s.open[:1]
	if nx, ok, err := s.next(); err != nil || !ok || nx.ID != 1 {
		t.Fatalf("sola en la feature: next() = %v %v %v, want fila 1", nx, ok, err)
	}
	b := newState([]Item{certRow(1, "a", statusPending), row(2, typeBug, "a", statusPending)}, map[string][]string{"a": nil})
	if nx, ok, err := b.next(); err != nil || !ok || nx.ID != 2 {
		t.Fatalf("con bug abierto: next() = %v %v %v, want el bug 2", nx, ok, err)
	}
	if err := b.start(1); !errors.Is(err, errOutOfOrder) {
		t.Errorf("start(1) con otra fila abierta = %v, want errOutOfOrder", err)
	}
}

// TestCertifiedByCertificationSlice comprueba cuándo una feature cuenta como certificada.
func TestCertifiedByCertificationSlice(t *testing.T) {
	s := newState(nil, map[string][]string{"a": nil})
	if s.certified("a") {
		t.Errorf("sin slice de certificación terminado: certified = true")
	}
	s.archive = []Item{row(1, typeSlice, "a", statusDone)}
	if s.certified("a") {
		t.Errorf("con un slice común done: certified = true")
	}
	certify(s, 2, "a")
	if !s.certified("a") {
		t.Errorf("con su certificación done y sin filas abiertas: certified = false")
	}
	s.open = []Item{row(3, typeBug, "a", statusPending)}
	if s.certified("a") {
		t.Errorf("con una fila abierta: certified = true")
	}
	// segundo slice de certificación pendiente: el último ya no está done.
	s.open = nil
	ft := s.features["a"]
	ft.certSlices = []string{"SC", "SD"}
	s.features["a"] = ft
	if s.certified("a") {
		t.Errorf("con un segundo slice de certificación sin terminar: certified = true")
	}
	d := row(4, typeSlice, "a", statusDone)
	d.Slice = "SD"
	s.archive = append(s.archive, d)
	if !s.certified("a") {
		t.Errorf("con el segundo slice de certificación done: certified = false")
	}
}

// TestAddAppendsSliceAndBugOnly comprueba que add agrega al final solo slice y bug, y que el bug exige turn.
func TestAddAppendsSliceAndBugOnly(t *testing.T) {
	s := newState([]Item{row(3, typeInbox, "", statusPending)}, map[string][]string{"a": nil})
	s.archive = []Item{row(7, typeSlice, "a", statusDone)}
	for _, typ := range []string{"certification", "otro"} {
		if _, err := s.add(Item{Type: typ}); !errors.Is(err, errNotAddable) {
			t.Errorf("add %s = %v, want errNotAddable", typ, err)
		}
	}
	if _, err := s.add(Item{Type: typeBug, Initiative: "i", Feature: "a", Slice: "S1"}); !errors.Is(err, errBugNeedsTurn) {
		t.Errorf("add bug sin turn = %v, want errBugNeedsTurn", err)
	}
	got, err := s.add(Item{Type: typeSlice, Initiative: "i", Feature: "a", Slice: "S1"})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := s.add(Item{Type: typeBug, Initiative: "i", Feature: "a", Slice: "S1", Turn: "20261129-000000"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 8 || got.Status != statusPending || bug.ID != 9 || bug.Turn != "20261129-000000" {
		t.Errorf("add = %+v y %+v", got, bug)
	}
	if !slices.Equal(ids(s.open), []int{3, 8, 9}) {
		t.Errorf("orden = %v, want [3 8 9]", ids(s.open))
	}
}

// TestAddInbox comprueba que add agrega un inbox al final con su turn y que sin turn lo rechaza.
func TestAddInbox(t *testing.T) {
	s := newState([]Item{row(3, typeSlice, "a", statusPending)}, map[string][]string{"a": nil})
	if _, err := s.add(Item{Type: typeInbox}); !errors.Is(err, errInboxNeedsTurn) {
		t.Errorf("add inbox sin turn = %v, want errInboxNeedsTurn", err)
	}
	got, err := s.add(Item{Type: typeInbox, Turn: "20261129-000000"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 4 || got.Status != statusPending || got.Turn != "20261129-000000" || !slices.Equal(ids(s.open), []int{3, 4}) {
		t.Errorf("add inbox = %+v, orden %v, want id 4 pending al final", got, ids(s.open))
	}
}

// TestAddStampsPathAndDates comprueba que add pone created_at, updated_at y el path de cada tipo.
func TestAddStampsPathAndDates(t *testing.T) {
	turn := "20261129-000000"
	tests := []struct {
		name string
		it   Item
		want string
	}{
		{"inbox", Item{Type: typeInbox, Turn: turn}, "product/work/turns/" + turn + "/raw.json"},
		{"slice", Item{Type: typeSlice, Initiative: "i", Feature: "a", Slice: "S1"}, featurePath("i", "a")},
		{"bug", Item{Type: typeBug, Initiative: "i", Feature: "a", Slice: "S1", Turn: turn}, "product/work/turns/" + turn + "/turn.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newState(nil, map[string][]string{"a": nil})
			got, err := s.add(tt.it)
			if err != nil {
				t.Fatal(err)
			}
			if got.Path != tt.want || got.CreatedAt != "2026-11-30T12:40:00Z" || got.UpdatedAt != got.CreatedAt {
				t.Errorf("add(%s) = %+v, want path %q y ambas fechas 2026-11-30T12:40:00Z", tt.name, got, tt.want)
			}
			if s.open[0] != got {
				t.Errorf("la fila guardada %+v difiere de la devuelta %+v", s.open[0], got)
			}
		})
	}
}

// TestActionsTouchOnlyTheirUpdatedAt comprueba que start, pause, done y cancel cambian updated_at solo de la fila nombrada.
func TestActionsTouchOnlyTheirUpdatedAt(t *testing.T) {
	old := stampOf(-time.Hour)
	mk := func(id int, status string) Item {
		it := row(id, typeSlice, "a", status)
		it.CreatedAt, it.UpdatedAt = old, old
		return it
	}
	now := stampOf(0)
	deps := map[string][]string{"a": nil}
	tests := []struct {
		name string
		open []Item
		act  func(*state) error
	}{
		{"start", []Item{mk(1, statusPending), mk(2, statusPending)}, func(s *state) error { return s.start(1) }},
		{"pause", []Item{mk(1, statusInProgress), mk(2, statusPending)}, func(s *state) error { return s.pause(1) }},
		{"done", []Item{mk(1, statusInProgress), mk(2, statusPending)}, func(s *state) error { return s.done(1) }},
		{"cancel", []Item{mk(1, statusPending), mk(2, statusPending)}, func(s *state) error { return s.cancel(1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newState(tt.open, deps)
			if err := tt.act(s); err != nil {
				t.Fatal(err)
			}
			for _, it := range slices.Concat(s.open, s.archive) {
				want := old
				if it.ID == 1 {
					want = now
				}
				if it.UpdatedAt != want || it.CreatedAt != old {
					t.Errorf("%s: fila %d updated_at=%s created_at=%s, want %s y %s", tt.name, it.ID, it.UpdatedAt, it.CreatedAt, want, old)
				}
			}
		})
	}
}

// TestCancelAndNotFound comprueba que cancelar archiva y que un id inexistente se rechaza.
func TestCancelAndNotFound(t *testing.T) {
	s := newState([]Item{row(1, typeSlice, "a", statusPending)}, map[string][]string{"a": nil})
	if err := s.cancel(2); !errors.Is(err, errNotFound) {
		t.Errorf("cancel(2) = %v, want errNotFound", err)
	}
	if err := s.cancel(1); err != nil {
		t.Fatal(err)
	}
	if len(s.open) != 0 || len(s.archive) != 1 || s.archive[0].Status != statusCancelled {
		t.Errorf("open=%+v archive=%+v", s.open, s.archive)
	}
	if err := s.done(1); !errors.Is(err, errNotFound) {
		t.Errorf("done(1) archivada = %v, want errNotFound", err)
	}
}

// TestReorderWithinInitiative comprueba que reorder deja id justo antes de before,
// que next y priority reflejan el orden y que solo la fila movida cambia su updated_at.
func TestReorderWithinInitiative(t *testing.T) {
	old := stampOf(-time.Hour)
	mk := func(id int) Item {
		it := row(id, typeSlice, "a", statusPending)
		it.CreatedAt, it.UpdatedAt = old, old
		return it
	}
	s := newState([]Item{mk(1), mk(2), mk(3), mk(4)}, map[string][]string{"a": nil})
	if err := s.reorder(3, 1); err != nil {
		t.Fatal(err)
	}
	s.sortAndNumber()
	if got, want := ids(s.open), []int{3, 1, 2, 4}; !slices.Equal(got, want) {
		t.Errorf("reorder(3, 1): orden %v, want %v", got, want)
	}
	for i, it := range s.open {
		wantUpdated := old
		if it.ID == 3 {
			wantUpdated = stampOf(0)
		}
		if it.Priority != i+1 || it.UpdatedAt != wantUpdated {
			t.Errorf("fila %d priority=%d updated_at=%s, want %d y %s", it.ID, it.Priority, it.UpdatedAt, i+1, wantUpdated)
		}
	}
	nx, ok, err := s.next()
	if err != nil || !ok || nx.ID != 3 {
		t.Errorf("next() = %d, %v, %v; want 3", nx.ID, ok, err)
	}
	if err := s.reorder(3, 4); err != nil {
		t.Fatal(err)
	}
	if got, want := ids(s.open), []int{1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("reorder(3, 4): orden %v, want %v", got, want)
	}
}

// TestReorderRejectsAcrossInitiativesTypesAndInbox comprueba que reorder rechaza y no cambia nada.
func TestReorderRejectsAcrossInitiativesTypesAndInbox(t *testing.T) {
	other := row(2, typeSlice, "b", statusPending)
	other.Initiative = "j"
	tests := []struct {
		name       string
		open       []Item
		id, before int
	}{
		{"initiatives distintas", []Item{row(1, typeSlice, "a", statusPending), other}, 1, 2},
		{"tipos distintos", []Item{row(1, typeSlice, "a", statusPending), row(2, typeBug, "a", statusPending)}, 1, 2},
		{"inbox", []Item{row(1, typeInbox, "", statusPending), row(2, typeInbox, "", statusPending)}, 2, 1},
		{"id no abierto", []Item{row(1, typeSlice, "a", statusPending), row(2, typeSlice, "a", statusPending)}, 9, 1},
		{"before no abierto", []Item{row(1, typeSlice, "a", statusPending), row(2, typeSlice, "a", statusPending)}, 1, 9},
		{"mismo id", []Item{row(1, typeSlice, "a", statusPending), row(2, typeSlice, "a", statusPending)}, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newState(tt.open, map[string][]string{"a": nil, "b": nil})
			before := slices.Clone(tt.open)
			err := s.reorder(tt.id, tt.before)
			if !errors.Is(err, ErrRejected) {
				t.Errorf("reorder(%d, %d) = %v, want ErrRejected", tt.id, tt.before, err)
			}
			if !slices.Equal(s.open, before) {
				t.Errorf("reorder(%d, %d) cambió las filas: %v", tt.id, tt.before, s.open)
			}
		})
	}
}
