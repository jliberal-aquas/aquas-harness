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
	"strings"
	"testing"

	"aquas-tools/tools/internal/contract"
)

const turnID = "20261130-100000"

// turnRoot arma una raíz temporal con una feature y un slice (fila 1), en curso si startSlice.
func turnRoot(t *testing.T, startSlice bool) (string, map[string][]byte) {
	t.Helper()
	schemas := canonSchemas(t)
	root := t.TempDir()
	writeFeature(t, root, "i", "f", goodFeature)
	ctx := context.Background()
	if _, err := Add(ctx, root, schemas, Item{Type: "slice", Initiative: "i", Feature: "f", Slice: "S1"}); err != nil {
		t.Fatal(err)
	}
	if startSlice {
		if err := Start(ctx, root, schemas, 1); err != nil {
			t.Fatal(err)
		}
	}
	return root, schemas
}

// envelopeFor arma el sobre de stdin: el mensaje y un turn.json con esos tipos y n preguntas de refinement.
func envelopeFor(id, msg string, kinds []string, n int) []byte {
	var cls, ref []string
	for _, k := range kinds {
		cls = append(cls, fmt.Sprintf(`{"kind":%q,"summary":"s"}`, k))
	}
	for i := 1; i <= n; i++ {
		ref = append(ref, fmt.Sprintf(`{"id":"Q%d","question":"q","context":"c","why":"w","recommendation":"r"}`, i))
	}
	extra := ""
	if slices.Contains(kinds, "error") {
		extra = `"error_evidence":{"expected":"e","observed":"o","reproduce":"r"},`
	}
	turn := fmt.Sprintf(`{"turn_id":%q,"status":"refining","classification":[%s],"refinement":[%s],%s"response":"r"}`,
		id, strings.Join(cls, ","), strings.Join(ref, ","), extra)
	return []byte(fmt.Sprintf(`{"message":%q,"turn":%s}`, msg, turn))
}

// snapshot lee los archivos que aquas turn podría escribir; ausente = "".
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, n := range []string{file, archiveFile, "product/work/turns/" + turnID + "/raw.json", "product/work/turns/" + turnID + "/turn.json"} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n)))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		out[n] = string(b)
	}
	return out
}

// countTurnRows cuenta las filas abiertas de ese tipo con el turn de las pruebas.
func countTurnRows(t *testing.T, root, typ string) int {
	t.Helper()
	n := 0
	for _, it := range readFile(t, root, file) {
		if it.Type == typ && it.Turn == turnID {
			n++
		}
	}
	return n
}

// TestTurnAddsInboxOnce comprueba AC1: una sola fila inbox aunque se llame dos veces, y raw.json y turn.json válidos.
func TestTurnAddsInboxOnce(t *testing.T) {
	root, schemas := turnRoot(t, true)
	ctx := context.Background()
	for _, msg := range []string{"primera necesidad", "segunda"} {
		if _, err := Turn(ctx, root, schemas, envelopeFor(turnID, msg, []string{"need"}, 0), false); err != nil {
			t.Fatalf("Turn(%q) = %v", msg, err)
		}
	}
	if n := countTurnRows(t, root, typeInbox); n != 1 {
		t.Errorf("filas inbox del turno = %d, want 1", n)
	}
	dir := filepath.Join(root, "product", "work", "turns", turnID)
	rawData, err := os.ReadFile(filepath.Join(dir, "raw.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw rawDoc
	if err := json.Unmarshal(rawData, &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Messages) != 2 || raw.Messages[0].Text != "primera necesidad" || raw.Messages[1].Text != "segunda" || raw.Messages[0].At == "" {
		t.Errorf("raw.json = %+v, want dos mensajes en orden con su at", raw)
	}
	turnData, err := os.ReadFile(filepath.Join(dir, "turn.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := contract.Validate(schemas, "raw", rawData); err != nil {
		t.Errorf("raw.json inválido: %v", err)
	}
	if err := contract.Validate(schemas, "turn", turnData); err != nil {
		t.Errorf("turn.json inválido: %v", err)
	}
}

// TestTurnRejectsRefinementWhileOtherInProgress comprueba AC2: con otra fila en curso el refinement
// se rechaza sin escribir; con el inbox del turno en curso se acepta.
func TestTurnRejectsRefinementWhileOtherInProgress(t *testing.T) {
	root, schemas := turnRoot(t, true)
	ctx := context.Background()
	if _, err := Turn(ctx, root, schemas, envelopeFor(turnID, "necesidad", []string{"need"}, 0), false); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	_, err := Turn(ctx, root, schemas, envelopeFor(turnID, "respuesta", []string{"need"}, 1), false)
	if !errors.Is(err, ErrRejected) {
		t.Fatalf("Turn con refinement y el slice en curso = %v, want ErrRejected", err)
	}
	after := snapshot(t, root)
	for n, b := range before {
		if after[n] != b {
			t.Errorf("%s cambió tras el rechazo", n)
		}
	}
	// El slice se pausa y el inbox del turno pasa a curso: ahora el refinement se acepta.
	if err := Pause(ctx, root, schemas, 1); err != nil {
		t.Fatal(err)
	}
	if err := Start(ctx, root, schemas, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := Turn(ctx, root, schemas, envelopeFor(turnID, "respuesta", []string{"need"}, 1), false); err != nil {
		t.Errorf("Turn con refinement y el inbox del turno en curso = %v, want nil", err)
	}
}

// TestTurnStartsOwnInboxWhenNext comprueba AC3: sin nada en curso, el inbox del turno arranca y acepta el refinement en la misma llamada.
func TestTurnStartsOwnInboxWhenNext(t *testing.T) {
	root, schemas := turnRoot(t, false)
	sum, err := Turn(context.Background(), root, schemas, envelopeFor(turnID, "necesidad", []string{"need"}, 1), false)
	if err != nil {
		t.Fatalf("Turn = %v", err)
	}
	if !sum.HasNext || sum.Next.Type != typeInbox || sum.Next.Status != statusInProgress || sum.Next.Turn != turnID {
		t.Errorf("siguiente = %+v, want el inbox del turno en curso", sum.Next)
	}
	var cur []Item
	for _, it := range readFile(t, root, file) {
		if it.Status == statusInProgress {
			cur = append(cur, it)
		}
	}
	if len(cur) != 1 || cur[0].Type != typeInbox {
		t.Errorf("filas en curso = %+v, want solo el inbox", cur)
	}
}

// TestTurnToCurrent comprueba AC4: -to-current no crea inbox y exige un slice o bug en curso.
func TestTurnToCurrent(t *testing.T) {
	root, schemas := turnRoot(t, true)
	ctx := context.Background()
	if _, err := Turn(ctx, root, schemas, envelopeFor(turnID, "falla", []string{"error"}, 0), true); err != nil {
		t.Fatalf("Turn -to-current con un slice en curso = %v", err)
	}
	if n := countTurnRows(t, root, typeInbox); n != 0 {
		t.Errorf("inbox creados con -to-current = %d, want 0", n)
	}
	// Con un inbox en curso se rechaza.
	if err := Pause(ctx, root, schemas, 1); err != nil {
		t.Fatal(err)
	}
	other := "20261130-110000"
	if _, err := Turn(ctx, root, schemas, envelopeFor(other, "otra", []string{"need"}, 0), false); err != nil {
		t.Fatal(err)
	}
	if _, err := Turn(ctx, root, schemas, envelopeFor(other, "otra", []string{"error"}, 0), true); !errors.Is(err, ErrRejected) {
		t.Errorf("Turn -to-current con un inbox en curso = %v, want ErrRejected", err)
	}
	// Sin nada en curso también.
	root2, schemas2 := turnRoot(t, false)
	if _, err := Turn(ctx, root2, schemas2, envelopeFor(turnID, "falla", []string{"error"}, 0), true); !errors.Is(err, ErrRejected) {
		t.Errorf("Turn -to-current sin nada en curso = %v, want ErrRejected", err)
	}
}

// TestTurnInvalidWritesNothing comprueba AC5: un sobre inválido no escribe y la salida sigue trayendo el backlog y el siguiente.
func TestTurnInvalidWritesNothing(t *testing.T) {
	root, schemas := turnRoot(t, true)
	before := snapshot(t, root)
	bad := []struct {
		name string
		in   []byte
	}{
		{"no es json", []byte(`no es json`)},
		{"turn_id mal", []byte(`{"message":"x","turn":{"turn_id":"mal"}}`)},
		{"response vacía", bytes.Replace(envelopeFor(turnID, "x", []string{"need"}, 0), []byte(`"response":"r"`), []byte(`"response":""`), 1)},
		{"sin mensaje ni raw previo", envelopeFor(turnID, "", []string{"need"}, 0)},
	}
	for _, tc := range bad {
		sum, err := Turn(context.Background(), root, schemas, tc.in, false)
		if !errors.Is(err, ErrRejected) {
			t.Errorf("%s: Turn = %v, want ErrRejected", tc.name, err)
		}
		if len(sum.Open) != 1 || !sum.HasNext || sum.Next.ID != 1 {
			t.Errorf("%s: resumen = %+v, want el backlog y el slice en curso", tc.name, sum)
		}
	}
	after := snapshot(t, root)
	for n, b := range before {
		if after[n] != b {
			t.Errorf("%s cambió con un sobre inválido", n)
		}
	}
}

// TestApplyTurnInMemory comprueba que applyTurn decide sin disco: agrega y arranca el inbox y devuelve qué escribir.
func TestApplyTurnInMemory(t *testing.T) {
	schemas := canonSchemas(t)
	s := newState(nil, nil)
	env, nt, err := parseTurn(schemas, envelopeFor(turnID, "hola", []string{"need"}, 0))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := s.applyTurn(schemas, env, nt, false, nil, nil)
	if err != nil {
		t.Fatalf("applyTurn = %v, want nil", err)
	}
	if !plan.BacklogChanged || len(s.open) != 1 || s.open[0].Type != typeInbox || s.open[0].Status != statusInProgress {
		t.Errorf("applyTurn: plan = %+v, open = %+v, want inbox en curso y backlog cambiado", plan, s.open)
	}
	if plan.Dir != "product/work/turns/"+turnID+"/" || !bytes.Contains(plan.Raw, []byte("hola")) || len(plan.Turn) == 0 {
		t.Errorf("applyTurn: plan = %+v, want dir del turno, raw con el mensaje y turn", plan)
	}
}
