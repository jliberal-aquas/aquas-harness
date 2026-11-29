package backlog

import (
	"errors"
	"slices"
	"testing"
)

// row arma una fila abierta mínima para las pruebas del núcleo.
func row(id int, typ, feat string, prio int, created, status string) Item {
	return Item{ID: id, Type: typ, Initiative: "i", Feature: feat, Priority: prio, CreatedAt: created, Status: status, Paths: []string{"p"}}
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
	s.archive = append(s.archive, row(id, typeCertification, feat, 1, "2026-01-01T00:00:00Z", statusDone))
}

// TestNextOrder comprueba el orden: tipo, priority y created_at.
func TestNextOrder(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", 1, "2026-01-01T00:00:00Z", statusPending),
		row(2, typeCertification, "a", 1, "2026-01-01T00:00:00Z", statusPending),
		row(3, typeInbox, "", 1, "2026-01-01T00:00:00Z", statusPending),
		row(4, typeBug, "a", 5, "2026-01-01T00:00:00Z", statusPending),
		row(5, typeBug, "a", 2, "2026-01-03T00:00:00Z", statusPending),
		row(6, typeBug, "a", 2, "2026-01-02T00:00:00Z", statusPending),
		row(7, typeSlice, "a", 3, "2026-01-01T00:00:00Z", statusPending),
		row(8, typeSlice, "a", 1, "2026-01-02T00:00:00Z", statusPending),
	}, map[string][]string{"a": nil})
	want := []int{6, 5, 4, 3, 2, 1, 8, 7}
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
		row(1, typeSlice, "a", 1, "2026-01-01T00:00:00Z", statusInProgress),
		row(2, typeSlice, "a", 1, "2026-01-02T00:00:00Z", statusPending),
	}, map[string][]string{"a": nil})
	if err := s.start(2); !errors.Is(err, errBusy) {
		t.Errorf("start(2) = %v, want errBusy", err)
	}
	if err := s.start(1); !errors.Is(err, errBusy) {
		t.Errorf("start(1) en curso = %v, want errBusy", err)
	}
}

// TestPauseRequiresReason comprueba que pausar sin motivo se rechaza.
func TestPauseRequiresReason(t *testing.T) {
	for _, reason := range []string{"", "  "} {
		s := newState([]Item{row(1, typeSlice, "a", 1, "2026-01-01T00:00:00Z", statusInProgress)}, map[string][]string{"a": nil})
		if err := s.pause(1, reason); !errors.Is(err, errNoReason) {
			t.Errorf("pause(1, %q) = %v, want errNoReason", reason, err)
		}
		if s.open[0].Status != statusInProgress {
			t.Errorf("pause(1, %q) cambió el estado a %s", reason, s.open[0].Status)
		}
	}
}

// TestPauseFreesSlot comprueba que pausar libera el lugar y que la fila se reanuda.
func TestPauseFreesSlot(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", 1, "2026-01-01T00:00:00Z", statusInProgress),
		row(2, typeBug, "a", 1, "2026-01-02T00:00:00Z", statusPending),
	}, map[string][]string{"a": nil})
	if err := s.pause(1, "bug 2"); err != nil {
		t.Fatal(err)
	}
	if s.open[0].Status != statusPaused || s.open[0].PauseReason != "bug 2" {
		t.Errorf("fila 1 = %+v, want paused con motivo", s.open[0])
	}
	if err := s.start(2); err != nil {
		t.Fatalf("start(2) tras pausar = %v", err)
	}
	if _, err := s.done(2, "x"); err != nil {
		t.Fatal(err)
	}
	if err := s.start(1); err != nil {
		t.Fatalf("reanudar fila pausada = %v", err)
	}
	if s.open[0].Status != statusInProgress || s.open[0].PauseReason != "" {
		t.Errorf("fila 1 = %+v, want in_progress sin motivo", s.open[0])
	}
}

// TestStartOutOfOrder comprueba que solo arranca el siguiente en el orden.
func TestStartOutOfOrder(t *testing.T) {
	s := newState([]Item{
		row(1, typeSlice, "a", 1, "2026-01-01T00:00:00Z", statusPending),
		row(2, typeBug, "a", 1, "2026-01-02T00:00:00Z", statusPending),
	}, map[string][]string{"a": nil})
	if err := s.start(1); !errors.Is(err, errOutOfOrder) {
		t.Errorf("start(1) = %v, want errOutOfOrder", err)
	}
	if err := s.start(9); !errors.Is(err, errNotFound) {
		t.Errorf("start(9) = %v, want errNotFound", err)
	}
	if err := s.start(2); err != nil {
		t.Errorf("start(2) = %v", err)
	}
}

// TestNextSkipsUncertifiedDependency comprueba el salto por dependencias sin certificar.
func TestNextSkipsUncertifiedDependency(t *testing.T) {
	s := newState([]Item{row(1, typeSlice, "b", 1, "2026-01-01T00:00:00Z", statusPending)},
		map[string][]string{"a": nil, "b": {"a"}})
	if _, ok, err := s.next(); ok || err != nil {
		t.Fatalf("sin certificar: next() ok=%v err=%v, want ninguna", ok, err)
	}
	certify(s, 10, "a")
	if nx, ok, err := s.next(); !ok || err != nil || nx.ID != 1 {
		t.Fatalf("certificada: next() = %v %v %v, want fila 1", nx, ok, err)
	}
	s.open = append(s.open, row(2, typeBug, "a", 1, "2026-01-02T00:00:00Z", statusPending))
	if s.certified("a") {
		t.Errorf("a con fila abierta sigue certificada")
	}
	// el bug de a no depende de nada: sale primero; el slice de b queda detrás.
	if nx, ok, err := s.next(); !ok || err != nil || nx.ID != 2 {
		t.Fatalf("con bug abierto: next() = %v %v %v, want fila 2", nx, ok, err)
	}
	s.open = []Item{row(3, typeSlice, "zz", 1, "2026-01-01T00:00:00Z", statusPending)}
	if _, _, err := s.next(); !errors.Is(err, errUnknownFeature) {
		t.Errorf("feature sin feature.json: err = %v, want errUnknownFeature", err)
	}
}

// TestDoneCreatesCertification comprueba la certification automática y sus paths.
func TestDoneCreatesCertification(t *testing.T) {
	deps := map[string][]string{"a": nil, "b": {"a"}, "c": {"b"}, "d": {"a"}}
	t.Run("ultimo slice", func(t *testing.T) {
		s := newState([]Item{row(1, typeSlice, "a", 3, "2026-01-01T00:00:00Z", statusInProgress)}, deps)
		certify(s, 10, "b")
		certify(s, 11, "c")
		made, err := s.done(1, "2026-02-01T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
		if made == nil || len(s.open) != 1 || s.open[0].ID != made.ID {
			t.Fatalf("made=%v open=%+v, want una certification", made, s.open)
		}
		wantPaths := []string{featurePath("i", "a"), featurePath("i", "b"), featurePath("i", "c")}
		if made.Type != typeCertification || made.Feature != "a" || made.Slice != "" || made.Priority != 3 || made.Status != statusPending || made.CreatedAt != "2026-02-01T00:00:00Z" || made.ID != 12 {
			t.Errorf("certification = %+v", made)
		}
		if !slices.Equal(made.Paths, wantPaths) {
			t.Errorf("paths = %v, want %v", made.Paths, wantPaths)
		}
	})
	t.Run("quedan slices", func(t *testing.T) {
		s := newState([]Item{
			row(1, typeSlice, "a", 1, "2026-01-01T00:00:00Z", statusInProgress),
			row(2, typeSlice, "a", 1, "2026-01-02T00:00:00Z", statusPending),
		}, deps)
		made, err := s.done(1, "x")
		if err != nil {
			t.Fatal(err)
		}
		if made != nil || len(s.open) != 1 || s.open[0].Type != typeSlice {
			t.Errorf("made=%v open=%+v, want solo el slice 2", made, s.open)
		}
	})
	t.Run("bug recertifica", func(t *testing.T) {
		s := newState([]Item{row(5, typeBug, "a", 1, "2026-01-01T00:00:00Z", statusInProgress)}, deps)
		certify(s, 10, "a")
		made, err := s.done(5, "2026-02-01T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
		if made == nil || made.Type != typeCertification || made.Feature != "a" {
			t.Errorf("made=%v, want certification de a", made)
		}
	})
	t.Run("certification no crea otra", func(t *testing.T) {
		s := newState([]Item{row(1, typeCertification, "a", 1, "2026-01-01T00:00:00Z", statusInProgress)}, deps)
		made, err := s.done(1, "x")
		if err != nil {
			t.Fatal(err)
		}
		if made != nil || len(s.open) != 0 || !s.certified("a") {
			t.Errorf("made=%v open=%+v certified=%v, want nada y certificada", made, s.open, s.certified("a"))
		}
	})
}

// TestAddRules comprueba id nuevo, ruta de feature primero y certification manual.
func TestAddRules(t *testing.T) {
	s := newState(nil, map[string][]string{"a": nil})
	s.archive = []Item{row(7, typeSlice, "a", 1, "x", statusDone)}
	if _, err := s.add(Item{Type: typeCertification}, "now"); !errors.Is(err, errManualCertification) {
		t.Errorf("add certification = %v, want errManualCertification", err)
	}
	got, err := s.add(Item{Type: typeSlice, Initiative: "i", Feature: "a", Slice: "S1", Priority: 1, Paths: []string{"t.json"}}, "now")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 8 || got.Status != statusPending || got.CreatedAt != "now" || got.Paths[0] != featurePath("i", "a") || len(got.Paths) != 2 {
		t.Errorf("add = %+v", got)
	}
}

// TestCancelAndNotFound comprueba que cancelar archiva y que un id inexistente se rechaza.
func TestCancelAndNotFound(t *testing.T) {
	s := newState([]Item{row(1, typeSlice, "a", 1, "x", statusPending)}, map[string][]string{"a": nil})
	if _, err := s.cancel(2, "x"); !errors.Is(err, errNotFound) {
		t.Errorf("cancel(2) = %v, want errNotFound", err)
	}
	if _, err := s.cancel(1, "x"); err != nil {
		t.Fatal(err)
	}
	if len(s.open) != 0 || len(s.archive) != 1 || s.archive[0].Status != statusCancelled {
		t.Errorf("open=%+v archive=%+v", s.open, s.archive)
	}
	if _, err := s.done(1, "x"); !errors.Is(err, errNotFound) {
		t.Errorf("done(1) archivada = %v, want errNotFound", err)
	}
}

// TestCancelLastOpenCreatesCertification comprueba que cancelar el único slice abierto, con otro ya terminado, crea la certification.
func TestCancelLastOpenCreatesCertification(t *testing.T) {
	s := newState([]Item{row(2, typeSlice, "a", 4, "2026-01-02T00:00:00Z", statusPending)}, map[string][]string{"a": nil})
	s.archive = []Item{row(1, typeSlice, "a", 4, "2026-01-01T00:00:00Z", statusDone)}
	made, err := s.cancel(2, "2026-02-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if made == nil || len(s.open) != 1 || s.open[0].ID != made.ID {
		t.Fatalf("made=%v open=%+v, want una certification", made, s.open)
	}
	if made.Type != typeCertification || made.Feature != "a" || made.Priority != 4 || made.Status != statusPending || made.ID != 3 {
		t.Errorf("certification = %+v", made)
	}
	if want := []string{featurePath("i", "a")}; !slices.Equal(made.Paths, want) {
		t.Errorf("paths = %v, want %v", made.Paths, want)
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
		{"queda otra fila abierta", []Item{row(2, typeSlice, "a", 1, "x", statusPending), row(3, typeSlice, "a", 1, "y", statusPending)}, []Item{row(1, typeSlice, "a", 1, "x", statusDone)}, 2},
		{"ningun slice done", []Item{row(2, typeSlice, "a", 1, "x", statusPending)}, []Item{row(1, typeSlice, "a", 1, "x", statusCancelled)}, 2},
		{"fila certification", []Item{row(2, typeCertification, "a", 1, "x", statusPending)}, []Item{row(1, typeSlice, "a", 1, "x", statusDone)}, 2},
		{"fila inbox", []Item{row(2, typeInbox, "", 1, "x", statusPending)}, []Item{row(1, typeSlice, "a", 1, "x", statusDone)}, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newState(c.open, deps)
			s.archive = c.archive
			n := len(c.open)
			made, err := s.cancel(c.id, "now")
			if err != nil {
				t.Fatal(err)
			}
			if made != nil || len(s.open) != n-1 {
				t.Errorf("made=%v open=%+v, want sin certification", made, s.open)
			}
		})
	}
}

// TestDoneStillCreatesCertification comprueba que done sigue creando la certification del último slice.
func TestDoneStillCreatesCertification(t *testing.T) {
	s := newState([]Item{row(1, typeSlice, "a", 2, "x", statusInProgress)}, map[string][]string{"a": nil})
	made, err := s.done(1, "now")
	if err != nil {
		t.Fatal(err)
	}
	if made == nil || made.Type != typeCertification || made.Feature != "a" || made.Priority != 2 {
		t.Errorf("made = %+v, want certification de a", made)
	}
}
