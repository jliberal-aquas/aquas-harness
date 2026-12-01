import json
T="product/work/turns/20261129-213532/need100/result-T2.json"
red="Copia en scratchpad con applyTurn anulado (Turn sin lógica): go test ./tools/internal/backlog ./tools/cmd/aquas -run TestTurn\n--- FAIL: TestTurnAddsInboxOnce\n--- FAIL: TestTurnRejectsRefinementWhileOtherInProgress\n--- FAIL: TestTurnStartsOwnInboxWhenNext\n--- FAIL: TestTurnToCurrent\n--- FAIL: TestTurnInvalidWritesNothing\n--- FAIL: TestTurnCommandPrintsBacklogAndNext\n(fallan por aserciones, compila bien)"
green="=== RUN TestTurnAddsInboxOnce PASS; TestTurnRejectsRefinementWhileOtherInProgress PASS; TestTurnStartsOwnInboxWhenNext PASS; TestTurnToCurrent PASS; TestTurnInvalidWritesNothing PASS; TestTurnCommandPrintsBacklogAndNext PASS"
cmd="go test ./tools/internal/backlog ./tools/cmd/aquas -run TestTurn -v"
ev=[]
for ac,t in [("AC1","TestTurnAddsInboxOnce"),("AC2","TestTurnRejectsRefinementWhileOtherInProgress (rechaza con slice en curso, snapshot sin cambios; acepta con inbox en curso)"),("AC3","TestTurnStartsOwnInboxWhenNext"),("AC4","TestTurnToCurrent"),("AC5","TestTurnInvalidWritesNothing + TestTurnCommandPrintsBacklogAndNext (siguiente: con path y «ninguno»)")]:
    ev.append({"criterion_id":ac,"command":cmd+" ["+t+"] con Turn anulado (rojo)","output":red})
    ev.append({"criterion_id":ac,"command":cmd+" ["+t+"] con la lógica real (verde)","output":green})
ev.append({"criterion_id":"AC6","command":"go vet ./tools/...; go test ./tools/...; go run ./tools/cmd/aquas compile -check","output":"vet exit 0; go test: ok en cmd/aquas, adapter, backlog, canon, closing, contract, docs, session; compile -check exit 0, todas las líneas «sin cambios»"})
ev.append({"criterion_id":"AC6","command":"go run ./tools/cmd/aquas docs check","output":"50 páginas revisadas, 22 hallazgos, exit 1. Los 22 son «desactualizada: las fuentes cambiaron después de <commit> (sin commit: M|?? <archivo>)» (fuentes sin commitear: main.go, turn.go, human-gate SKILL/agent). Ninguno de otro tipo. Esperado en este flujo sin commit; se resuelve al commitear y re-sellar."})
json.dump({"turn_path":"product/work/turns/20261129-213532/turn.json","role":"qa","status":"done","task_id":"T2","evidence":ev,"artifacts":[]},open(T,"w"),ensure_ascii=False,indent=2)
