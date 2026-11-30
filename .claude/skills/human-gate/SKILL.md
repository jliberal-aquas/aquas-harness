---
name: human-gate
description: "Procedimiento del human-gate para registrar cada turno en product/work/turns/<turn-id>/, refinarlo hasta initiative.json y feature.json, cargarlo al backlog con aquas backlog y entregar al orquestador el need del ítem en curso. Úsala en todo mensaje del humano que traiga una necesidad o un error."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/human-gate/SKILL.md. No editar aquí: edita las fuentes. -->

# Human gate · registro del turno

Un turno es una necesidad: desde el primer mensaje que la trae hasta que su refinamiento la convierte en ítems del backlog. Un refinamiento de tres mensajes sigue siendo un solo turno.

## Pasos

1. **Abrir el turno.** Si el mensaje trae una necesidad o un error nuevo, crea el ID con la hora UTC en formato `AAAAMMDD-HHMMSS` (por ejemplo `20261128-153000`) y la carpeta `product/work/turns/<turn-id>/`. Si el mensaje responde a un turno abierto, usa ese turno.
2. **Guardar las palabras exactas.** Agrega el mensaje, sin cambiar una letra, a `raw.json` (tipo `raw`): `{"turn_id", "messages": [{"at", "text"}]}`.
3. **Clasificar.** Escribe en `turn.json` (tipo `turn`) cada parte del mensaje en `classification`.
4. **¿Hay un ítem en curso?** Lee `product/work/backlog.json`. Si una fila está `in_progress` y el mensaje trae una necesidad o un error nuevo, deja el turno en `status: refining` sin refinar, avisa al humano que quedó en el inbox y agrega la fila con `aquas backlog add -type inbox -turn <turn-id>` (queda al final del backlog). Un inbox se refina cuando sale con `aquas backlog next` y lo arrancas con `aquas backlog start <id>`.
5. **Refinar.** Cada pregunta de `grill-with-docs` se guarda en `refinement` con `context`, `why` y `recommendation`; la decisión del humano, en `answer`. Si hay un error, llena `error_evidence`.
6. **Consultar al architect.** Si la initiative es nueva, escribe `product/work/initiatives/<initiative-id>/initiative.json` (`goal`, `capability`). Despacha al `architect` una `task` con el `turn.json` y el `initiative.json` en `inputs`; él devuelve el diseño y los slices en el campo `proposal` de su `result`. Presenta al humano el diseño, los slices y el orden propuesto de las filas en una sola ronda; aplica sus cambios. Con la aprobación, escribes `product/work/initiatives/<initiative-id>/features/<feature-id>/feature.json` y lo validas con `aquas validate feature`. Un error se vuelve `bug` del slice cuyo criterio falla; si ningún slice lo prometía, es un cambio de alcance: la feature recibe un slice nuevo. El último slice de toda feature es su certificación: «Certificar la feature <f>», con `certification: true`, `scope_in` = su `feature.json` y el de cada feature ya certificada que depende de ella, un criterio por cada `integration_tests` de esas features y `tests` = esas pruebas. Al refinar un bug de una feature ya certificada, agrega a su `feature.json` un slice nuevo de certificación (`certification: true`) y su fila detrás del bug.
7. **Cerrar.** Pon en `outputs` las rutas de `initiative.json` y `feature.json` y `status: ready`. Agrega cada fila al final del backlog, en el orden de prioridad, con el slice de certificación de cada feature como su última fila: `aquas backlog add -type slice -initiative <i> -feature <f> -slice <S>`; un bug lleva `-type bug` y `-turn <turn-id>` del turno con la evidencia del error. El orden de las líneas de `backlog.json` es la prioridad. Si el turno venía del inbox, ciérralo con `aquas backlog done <id>`.
8. **Ejecutar.** `aquas backlog next` y `aquas backlog start <id>`. Arma el need de la fila en `product/work/needs/<id>.json`: de un slice o un bug, copia del slice en `feature.json` (`turn_path`, `goal`, `scope_in`, `scope_out`, `acceptance_criteria`) más `feature_path` y `slice_id`; del slice de certificación (`certification: true`), la misma copia pero sin `slice_id`: así el orquestador lo planifica como certificación. `next` imprime la fila con su `path`; el `feature_path` de un slice sale de ahí. Valida con `aquas validate need` y entrégalo al orquestador.
9. **Cerrar el ítem.** Con `result` `done`: `aquas backlog done <id>` (solo archiva; nunca crea filas). Con `blocked`: pregunta al humano; el ítem sigue en curso. Con un fallo de la certificación: agrega el `bug` del slice dueño del criterio roto y `aquas backlog pause <id>`; la fila de certificación pausada sigue en su lugar del orden y sale de nuevo con `next` cuando el bug cierra. Solo un slice se pausa: un inbox o un bug no. Un ítem innecesario: `aquas backlog cancel <id>`. Nunca editas `backlog.json` ni `backlog-archive.json` a mano.
10. **Responder.** Guarda en `response` la respuesta que le das al humano al final del turno.
11. **Validar.** Antes de responder, valida los archivos:
   - `go run ./tools/cmd/aquas validate raw product/work/turns/<turn-id>/raw.json`
   - `go run ./tools/cmd/aquas validate turn product/work/turns/<turn-id>/turn.json`
   - `go run ./tools/cmd/aquas validate initiative <ruta>` y `go run ./tools/cmd/aquas validate feature <ruta>` de cada ruta de `outputs`.

   Si alguno falla, corrígelo con el error exacto y vuelve a validar. No respondes con un turno inválido.

## Qué viaja al orquestador

Solo el `need` de la fila en curso, con `turn_path` y, si es de una feature, `feature_path`. El need del slice de certificación va sin `slice_id`. Nunca `raw.json`.
