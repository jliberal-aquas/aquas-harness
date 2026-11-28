---
name: "human-gate"
description: "Procedimiento del human-gate para registrar cada turno (una necesidad) en product/work/turns/<turn-id>/ con raw.json y turn.json validados, y entregar el contrato need. Úsala en todo mensaje del humano que traiga una necesidad o un error."
---

# Human gate · registro del turno

Un turno es una necesidad: desde el primer mensaje que la trae hasta que el contrato `need` queda completo. Un refinamiento de tres mensajes sigue siendo un solo turno.

## Pasos

1. **Abrir el turno.** Si el mensaje trae una necesidad o un error nuevo, crea el ID con la hora UTC en formato `AAAAMMDD-HHMMSS` (por ejemplo `20261128-153000`) y la carpeta `product/work/turns/<turn-id>/`. Si el mensaje responde a un turno abierto, usa ese turno.
2. **Guardar las palabras exactas.** Agrega el mensaje, sin cambiar una letra, a `raw.json` (tipo `raw`): `{"turn_id", "messages": [{"at", "text"}]}`.
3. **Clasificar.** Escribe en `turn.json` (tipo `turn`) cada parte del mensaje en `classification`.
4. **Refinar.** Cada pregunta de `grill-with-docs` se guarda en `refinement` con `context`, `why` y `recommendation`; la decisión del humano, en `answer`. Si hay un error, llena `error_evidence`.
5. **Cerrar.** Cuando no quedan preguntas abiertas, escribe el contrato `need` dentro de `turn.json` y pon `status: ready`. Si hay otro pedido en curso, `status: on_hold`.
6. **Responder.** Guarda en `response` la respuesta que le das al humano al final del turno.
7. **Validar.** Antes de responder, valida los dos archivos:
   - `go run ./tools/cmd/aquas validate raw product/work/turns/<turn-id>/raw.json`
   - `go run ./tools/cmd/aquas validate turn product/work/turns/<turn-id>/turn.json`

   Si alguno falla, corrígelo con el error exacto y vuelve a validar. No respondes con un turno inválido.

## Qué viaja al orquestador

Solo el contrato `need`, que lleva `turn_path` (la ruta de `turn.json`). Nunca `raw.json`.
