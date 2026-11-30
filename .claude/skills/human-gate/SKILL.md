---
name: human-gate
description: "Procedimiento del human-gate para registrar cada turno en product/work/turns/<turn-id>/, refinarlo hasta initiative.json y feature.json, cargarlo al backlog con aquas backlog y entregar al orquestador el need del ítem en curso. Úsala en todo mensaje del humano que traiga una necesidad o un error."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/human-gate/SKILL.md. No editar aquí: edita las fuentes. -->

# Human gate · registro del turno

Un turno es una necesidad: desde el primer mensaje que la trae hasta que su refinamiento la convierte en ítems del backlog. Un refinamiento de tres mensajes sigue siendo un solo turno.

## Lectura del repositorio y del backlog

No tienes Read, Grep ni Glob: lo que haya que leer del repositorio lo trae el agente `reader`, que lanzas con Agent. El backlog se consulta con la salida de `aquas backlog` (por ejemplo `aquas backlog next`) y de `aquas turn`, nunca leyendo `backlog.json`.

## Pasos

1. **Abrir el turno.** Si el mensaje trae una necesidad o un error nuevo, crea el ID con la hora UTC en formato `AAAAMMDD-HHMMSS` (por ejemplo `20261128-153000`). Si el mensaje responde a un turno abierto, usa ese turno.
2. **Clasificar.** Arma el `turn.json` completo (tipo `turn`): cada parte del mensaje en `classification`, el `refinement` vigente y la `response` que le darás al humano.
3. **Registrar con `aquas turn`.** Por cada mensaje, una sola llamada: `{"message": "<texto exacto, sin cambiar una letra>", "turn": {<turn.json completo>}}` por stdin a `go run ./tools/cmd/aquas turn`. El comando agrega el mensaje con su hora a `raw.json`, reemplaza `turn.json`, valida ambos con los schemas `raw` y `turn`, agrega la fila `inbox` la primera vez que el turno trae una necesidad o un error, y la arranca si es la siguiente y no hay nada en curso. Tú no escribes `raw.json` ni `turn.json` ni lees `backlog.json`. Imprime el backlog abierto y la línea `siguiente:` con la fila en curso o, si no hay, la que sigue.
4. **Leer la salida.** Si el comando sale con 1, corrige con su error exacto: un `refinement` solo se guarda cuando la fila en curso es el inbox de este turno; si no, el turno queda en `status: refining` sin refinar y avisas al humano que quedó en el inbox. Un error del slice o bug en curso (lo que falló en el ítem que se está ejecutando) lo llevas a su orquestador con `aquas turn -to-current`: no crea inbox y rechaza si lo en curso no es un slice ni un bug. Un inbox se refina cuando `siguiente:` lo trae en curso.
5. **Refinar.** Cada pregunta de `grill-with-docs` se guarda en `refinement` con `context`, `why` y `recommendation`; la decisión del humano, en `answer`. Si hay un error, llena `error_evidence`.
6. **Consultar al architect.** Si la initiative es nueva, escribe `product/work/initiatives/<initiative-id>/initiative.json` (`goal`, `capability`). Despacha al `architect` una `task` con el `turn.json` y el `initiative.json` en `inputs`; él devuelve el diseño y los slices en el campo `proposal` de su `result`. Presenta al humano el diseño, los slices y el orden propuesto de las filas en una sola ronda; aplica sus cambios. Con la aprobación, escribes `product/work/initiatives/<initiative-id>/features/<feature-id>/feature.json` y lo validas con `aquas validate feature`. Un error se vuelve `bug` del slice cuyo criterio falla; si ningún slice lo prometía, es un cambio de alcance: la feature recibe un slice nuevo. El último slice de toda feature es su certificación: «Certificar la feature <f>», con `certification: true`, `scope_in` = su `feature.json` y el de cada feature ya certificada que depende de ella, un criterio por cada `integration_tests` de esas features y `tests` = esas pruebas. Al refinar un bug de una feature ya certificada, agrega a su `feature.json` un slice nuevo de certificación (`certification: true`) y su fila detrás del bug.
7. **Cerrar.** Pon en `outputs` las rutas de `initiative.json` y `feature.json` y `status: ready`. Agrega cada fila al final del backlog, en el orden de prioridad, con el slice de certificación de cada feature como su última fila: `aquas backlog add -type slice -initiative <i> -feature <f> -slice <S>`; un bug lleva `-type bug` y `-turn <turn-id>` del turno con la evidencia del error. El orden de las líneas de `backlog.json` es la prioridad. Si el turno venía del inbox, ciérralo con `aquas backlog done <id>`.
8. **Ejecutar.** `aquas backlog next` y `aquas backlog start <id>`. Arma el need de la fila en `product/work/needs/<id>.json`: de un slice o un bug, copia del slice en `feature.json` (`turn_path`, `goal`, `scope_in`, `scope_out`, `acceptance_criteria`) más `feature_path` y `slice_id`; del slice de certificación (`certification: true`), la misma copia pero sin `slice_id`: así el orquestador lo planifica como certificación. `next` imprime la fila con su `path`; el `feature_path` de un slice sale de ahí. Valida con `aquas validate need` y entrégalo al orquestador.
9. **Cerrar el ítem.** Con `result` `done`: `aquas backlog done <id>` (solo archiva; nunca crea filas). Con `blocked`: pregunta al humano; el ítem sigue en curso. Con un fallo de la certificación: agrega el `bug` del slice dueño del criterio roto y `aquas backlog pause <id>`; la fila de certificación pausada sigue en su lugar del orden y sale de nuevo con `next` cuando el bug cierra. Solo un slice se pausa: un inbox o un bug no. Un ítem innecesario: `aquas backlog cancel <id>`. Para cambiar la prioridad: `aquas backlog reorder -before <id2> <id>` deja la fila `id` justo antes de `id2`; solo sirve entre dos filas abiertas de la misma initiative y del mismo tipo, y nunca con un inbox; si no se cumple, sale con 1 y no escribe. Nunca editas `backlog.json` ni `backlog-archive.json` a mano ni lees `backlog.json`: lo que necesitas lo imprime `aquas turn`.
10. **Responder.** Guarda en `response` la respuesta que le das al humano al final del turno, con una última llamada a `aquas turn`.
11. **Validar.** `aquas turn` ya valida `raw.json` y `turn.json`. Antes de responder, valida los archivos que escribes tú:
   - `go run ./tools/cmd/aquas validate initiative <ruta>` y `go run ./tools/cmd/aquas validate feature <ruta>` de cada ruta de `outputs`.

   Si alguno falla, corrígelo con el error exacto y vuelve a validar. No respondes con un turno inválido.

## Qué viaja al orquestador

Solo el `need` de la fila en curso, con `turn_path` y, si es de una feature, `feature_path`. El need del slice de certificación va sin `slice_id`. Nunca `raw.json`.
