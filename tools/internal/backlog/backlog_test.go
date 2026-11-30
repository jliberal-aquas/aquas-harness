package backlog

import (
	"errors"
	"slices"
	"testing"
)

// row arma una fila abierta mínima para las pruebas del núcleo.
func row(id int, typ, feat, status string) Item {
	return Item{ID: id, Type: typ, Initiative: "i", Feature: feat, Status: status}
}

// newState arma un estado con las features dadas y sus dependencias.
func newState(open []Item, deps map[string][]string) *state {
	s := &state{open: open, features: map[string]feature{}}
	for f, d := range deps {
		s.features[f] = feature{path: featurePath("i", f), dependsOn: d}
	}
	return s
}

// certify agrega al archivo una certification terminada de la feature.
func certify(s *state, id int, feat string) {
	s.archive = append(s.archive, row(id, typeCertification, feat, statusDone))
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
		row(2, typeCertification, "a", statusPending),
		row(3, typeInbox, "", statusPaused),
		row(4, typeBug, "a", statusPending),
		row(5, typeBug, "a", statusPaused),
		row(6, typeSlice, "a", statusPaused),
		row(7, typeInbox, "", statusPending),
	}, map[string][]string{"a": nil})
	want := []int{4, 5, 3, 7, 2, 1, 6}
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

// TestPauseRejectsInboxAndBug comprueba que un inbox o un bug en curso no se pausan y que un slice o una certification sí.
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
	for _, typ := range []string{typeSlice, typeCertification} {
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
	if _, err := s.done(2); err != nil {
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

// TestDoneCreatesCertification comprueba la certification automática al final del backlog y sus paths.
func TestDoneCreatesCertification(t *testing.T) {
	deps := map[string][]string{"a": nil, "b": {"a"}, "c": {"b"}, "d": {"a"}}
	t.Run("ultimo slice", func(t *testing.T) {
		s := newState([]Item{row(1, typeSlice, "a", statusInProgress), row(2, typeSlice, "d", statusPending)}, deps)
		certify(s, 10, "b")
		certify(s, 11, "c")
		made, err := s.done(1)
		if err != nil {
			t.Fatal(err)
		}
		if made == nil || len(s.open) != 2 || s.open[1].ID != made.ID {
			t.Fatalf("made=%v open=%+v, want una certification al final", made, s.open)
		}
		wantPaths := []string{featurePath("i", "a"), featurePath("i", "b"), featurePath("i", "c")}
		if made.Type != typeCertification || made.Feature != "a" || made.Slice != "" || made.Turn != "" || made.Status != statusPending || made.ID != 12 {
			t.Errorf("certification = %+v", made)
		}
		if got := s.paths(*made); !slices.Equal(got, wantPaths) {
			t.Errorf("paths = %v, want %v", got, wantPaths)
		}
	})
	t.Run("quedan slices", func(t *testing.T) {
		s := newState([]Item{
			row(1, typeSlice, "a", statusInProgress),
			row(2, typeSlice, "a", statusPending),
		}, deps)
		made, err := s.done(1)
		if err != nil {
			t.Fatal(err)
		}
		if made != nil || len(s.open) != 1 || s.open[0].Type != typeSlice {
			t.Errorf("made=%v open=%+v, want solo el slice 2", made, s.open)
		}
	})
	t.Run("bug recertifica", func(t *testing.T) {
		s := newState([]Item{row(5, typeBug, "a", statusInProgress)}, deps)
		certify(s, 10, "a")
		made, err := s.done(5)
		if err != nil {
			t.Fatal(err)
		}
		if made == nil || made.Type != typeCertification || made.Feature != "a" {
			t.Errorf("made=%v, want certification de a", made)
		}
	})
	t.Run("certification no crea otra", func(t *testing.T) {
		s := newState([]Item{row(1, typeCertification, "a", statusInProgress)}, deps)
		made, err := s.done(1)
		if err != nil {
			t.Fatal(err)
		}
		if made != nil || len(s.open) != 0 || !s.certified("a") {
			t.Errorf("made=%v open=%+v certified=%v, want nada y certificada", made, s.open, s.certified("a"))
		}
	})
}

// TestAddAppendsSliceAndBugOnly comprueba que add agrega al final solo slice y bug, y que el bug exige turn.
func TestAddAppendsSliceAndBugOnly(t *testing.T) {
	s := newState([]Item{row(3, typeInbox, "", statusPending)}, map[string][]string{"a": nil})
	s.archive = []Item{row(7, typeSlice, "a", statusDone)}
	for _, typ := range []string{typeCertification, "otro"} {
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

// TestDerivedPaths comprueba las rutas que se deducen de cada tipo de fila.
func TestDerivedPaths(t *testing.T) {
	s := newState(nil, map[string][]string{"a": nil, "b": {"a"}})
	certify(s, 1, "b")
	turn := "product/work/turns/20261129-000000/turn.json"
	tests := []struct {
		name string
		it   Item
		want []string
	}{
		{"inbox", Item{Type: typeInbox, Turn: "20261129-000000"}, []string{turn}},
		{"slice", Item{Type: typeSlice, Initiative: "i", Feature: "a", Slice: "S1"}, []string{featurePath("i", "a")}},
		{"bug", Item{Type: typeBug, Initiative: "i", Feature: "a", Slice: "S1", Turn: "20261129-000000"}, []string{featurePath("i", "a"), turn}},
		{"certification", Item{Type: typeCertification, Initiative: "i", Feature: "a"}, []string{featurePath("i", "a"), featurePath("i", "b")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := s.paths(tt.it); !slices.Equal(got, tt.want) {
				t.Errorf("paths(%s) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

// TestCancelAndNotFound comprueba que cancelar archiva y que un id inexistente se rechaza.
func TestCancelAndNotFound(t *testing.T) {
	s := newState([]Item{row(1, typeSlice, "a", statusPending)}, map[string][]string{"a": nil})
	if _, err := s.cancel(2); !errors.Is(err, errNotFound) {
		t.Errorf("cancel(2) = %v, want errNotFound", err)
	}
	if _, err := s.cancel(1); err != nil {
		t.Fatal(err)
	}
	if len(s.open) != 0 || len(s.archive) != 1 || s.archive[0].Status != statusCancelled {
		t.Errorf("open=%+v archive=%+v", s.open, s.archive)
	}
	if _, err := s.done(1); !errors.Is(err, errNotFound) {
		t.Errorf("done(1) archivada = %v, want errNotFound", err)
	}
}

// TestCancelLastOpenCreatesCertification comprueba que cancelar el único slice abierto, con otro ya terminado, crea la certification.
func TestCancelLastOpenCreatesCertification(t *testing.T) {
	s := newState([]Item{row(2, typeSlice, "a", statusPending)}, map[string][]string{"a": nil})
	s.archive = []Item{row(1, typeSlice, "a", statusDone)}
	made, err := s.cancel(2)
	if err != nil {
		t.Fatal(err)
	}
	if made == nil || len(s.open) != 1 || s.open[0].ID != made.ID {
		t.Fatalf("made=%v open=%+v, want una certification", made, s.open)
	}
	if made.Type != typeCertification || made.Feature != "a" || made.Status != statusPending || made.ID != 3 {
		t.Errorf("certification = %+v", made)
	}
	if want := []string{featurePath("i", "a")}; !slices.Equal(s.paths(*made), want) {
		t.Errorf("paths = %v, want %v", s.paths(*made), want)
	}
	if got := s.archive[len(s.archive)-1]; got.ID != 2 || got.Status != statusCancelled {
		t.Errorf("archivada = %+v, want fila 2 cancelled", got)
	}
}

// TestCancelWithoutDoneOrWithOpenRowsNoCertification comprueba los casos donde cancelar no crea certification.
func TestCancelWithoutDoneOrWithOpenRowsNoCertification(t *testing.T) {
	deps := map[string][]string{"a": nil}
	cases := []struct {
		name    string
		open    []Item
		archive []Item
		id      int
	}{
		{"queda otra fila abierta", []Item{row(2, typeSlice, "a", statusPending), row(3, typeSlice, "a", statusPending)}, []Item{row(1, typeSlice, "a", statusDone)}, 2},
		{"ningun slice done", []Item{row(2, typeSlice, "a", statusPending)}, []Item{row(1, typeSlice, "a", statusCancelled)}, 2},
		{"fila certification", []Item{row(2, typeCertification, "a", statusPending)}, []Item{row(1, typeSlice, "a", statusDone)}, 2},
		{"fila inbox", []Item{row(2, typeInbox, "", statusPending)}, []Item{row(1, typeSlice, "a", statusDone)}, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newState(c.open, deps)
			s.archive = c.archive
			n := len(c.open)
			made, err := s.cancel(c.id)
			if err != nil {
				t.Fatal(err)
			}
			if made != nil || len(s.open) != n-1 {
				t.Errorf("made=%v open=%+v, want sin certification", made, s.open)
			}
		})
	}
}
