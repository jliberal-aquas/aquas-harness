package backlog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"aquas-tools/tools/internal/contract"
)

// errInvalidTurn: el sobre de aquas turn o los archivos que produciría no cumplen sus schemas.
var errInvalidTurn = fmt.Errorf("%w: el turno no cumple los schemas raw y turn", ErrRejected)

// errRefinementLocked: el refinement solo cambia con el inbox del turno en curso.
var errRefinementLocked = fmt.Errorf("%w: el refinement solo cambia si la fila en curso es el inbox de este turno", ErrRejected)

// errNotCurrentTarget: -to-current exige un slice o un bug en curso.
var errNotCurrentTarget = fmt.Errorf("%w: -to-current exige un slice o un bug en curso", ErrRejected)

// Summary es lo que aquas turn imprime: el backlog abierto y el ítem a atacar,
// la fila en curso o, si no hay, la que devuelve next.
type Summary struct {
	Open    []Item
	Next    Item
	HasNext bool
}

// envelope es lo que aquas turn recibe por stdin.
type envelope struct {
	Message string          `json:"message"`
	Turn    json.RawMessage `json:"turn"`
}

// rawDoc es raw.json; solo se agrega, nunca se reescribe un mensaje.
type rawDoc struct {
	TurnID   string       `json:"turn_id"`
	Messages []rawMessage `json:"messages"`
}

// rawMessage es un mensaje del humano con su hora.
type rawMessage struct {
	At   string `json:"at"`
	Text string `json:"text"`
}

// classification es una parte clasificada del mensaje.
type classification struct {
	Kind string `json:"kind"`
}

// turnDoc es lo que aquas turn lee de turn.json.
type turnDoc struct {
	TurnID         string           `json:"turn_id"`
	Classification []classification `json:"classification"`
	Refinement     []any            `json:"refinement"`
}

// turnPlan es lo que decide applyTurn y el borde escribe: raw.json y turn.json en Dir, y el backlog si cambió.
type turnPlan struct {
	Dir            string
	Raw, Turn      []byte
	BacklogChanged bool
}

// parseTurn valida el sobre contra el schema turn y lo decodifica.
func parseTurn(schemas map[string][]byte, in []byte) (envelope, turnDoc, error) {
	var env envelope
	var nt turnDoc
	if err := json.Unmarshal(in, &env); err != nil {
		return env, nt, fmt.Errorf("%w: %v", errInvalidTurn, err)
	}
	if err := contract.Validate(schemas, "turn", env.Turn); err != nil {
		return env, nt, fmt.Errorf("%w: turn: %v", errInvalidTurn, err)
	}
	if err := json.Unmarshal(env.Turn, &nt); err != nil {
		return env, nt, fmt.Errorf("%w: %v", errInvalidTurn, err)
	}
	return env, nt, nil
}

// applyTurn decide con datos en memoria: aplica las reglas del inbox al estado y devuelve qué escribir.
// rawPrev y turnPrev son el contenido guardado de raw.json y turn.json (nil si no existen).
func (s *state) applyTurn(schemas map[string][]byte, env envelope, nt turnDoc, toCurrent bool, rawPrev, turnPrev []byte) (turnPlan, error) {
	plan := turnPlan{Dir: "product/work/turns/" + nt.TurnID + "/"}
	raw, err := s.nextRaw(plan.Dir+"raw.json", rawPrev, nt.TurnID, env.Message)
	if err != nil {
		return plan, err
	}
	if err := contract.Validate(schemas, "raw", raw); err != nil {
		return plan, fmt.Errorf("%w: raw: %v", errInvalidTurn, err)
	}
	var old turnDoc
	if turnPrev != nil {
		if err := json.Unmarshal(turnPrev, &old); err != nil {
			return plan, fmt.Errorf("%sturn.json: %w", plan.Dir, err)
		}
	}

	if toCurrent {
		if cur, ok := s.inProgress(); !ok || (cur.Type != typeSlice && cur.Type != typeBug) {
			return plan, errNotCurrentTarget
		}
	} else {
		if false && hasKind(nt, "need", "error") && !slices.ContainsFunc(slices.Concat(s.open, s.archive), func(it Item) bool { return it.Turn == nt.TurnID }) {
			if _, err := s.add(Item{Type: typeInbox, Turn: nt.TurnID}); err != nil {
				return plan, err
			}
			plan.BacklogChanged = true
		}
		if _, busy := s.inProgress(); !busy {
			nx, ok, err := s.next()
			if err != nil {
				return plan, err
			}
			if ok && nx.Type == typeInbox && nx.Turn == nt.TurnID {
				if err := s.start(nx.ID); err != nil {
					return plan, err
				}
				plan.BacklogChanged = true
			}
		}
	}
	if !reflect.DeepEqual(emptyIfNil(old.Refinement), emptyIfNil(nt.Refinement)) {
		cur, ok := s.inProgress()
		if !ok || cur.Type != typeInbox || cur.Turn != nt.TurnID {
			_ = errRefinementLocked
		}
	}

	var turnOut bytes.Buffer
	if err := json.Indent(&turnOut, env.Turn, "", "  "); err != nil {
		return plan, fmt.Errorf("%w: %v", errInvalidTurn, err)
	}
	turnOut.WriteByte('\n')
	plan.Raw, plan.Turn = raw, turnOut.Bytes()
	return plan, nil
}

// nextRaw devuelve el raw.json con el mensaje agregado a prev (nil si no existe); sin mensaje lo deja como está.
func (s *state) nextRaw(name string, prev []byte, turnID, text string) ([]byte, error) {
	doc := rawDoc{TurnID: turnID}
	if prev != nil {
		if err := json.Unmarshal(prev, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if text != "" {
		doc.Messages = append(doc.Messages, rawMessage{At: s.stamp(), Text: text})
	}
	if doc.Messages == nil {
		doc.Messages = []rawMessage{}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// hasKind dice si alguna parte del mensaje se clasificó con uno de los tipos.
func hasKind(d turnDoc, kinds ...string) bool {
	return slices.ContainsFunc(d.Classification, func(c classification) bool {
		return slices.Contains(kinds, c.Kind)
	})
}

// emptyIfNil iguala un refinement ausente con uno vacío para compararlos.
func emptyIfNil(r []any) []any {
	if r == nil {
		return []any{}
	}
	return r
}
