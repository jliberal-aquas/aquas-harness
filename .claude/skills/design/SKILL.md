---
name: design
description: "Procedimiento del arquitecto para definir una feature (diseño y partición en slices) cuando lo consulta el human-gate, y para revisarla contra ese diseño cuando se certifica. Úsala al recibir una tarea con role architect."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/design/SKILL.md. No editar aquí: edita las fuentes. -->

# Diseñar y certificar una feature

## Definir una feature

Tarea del human-gate durante el refinamiento.

1. Lee la `task`, el `turn.json` que nombra (nunca `raw.json`) e `initiative.json`; revisa el código existente que toca y sigue sus nombres.
2. Propón el diseño mínimo en `design`: archivos, piezas y orden. Ante dos caminos, el que quita piezas.
3. Parte la feature en slices: cada uno se construye, se prueba y se revisa solo, y termina con un resultado válido. Cada slice trae `turn_path`, `goal`, `scope_in`, `scope_out`, `acceptance_criteria` y `tests` escritos antes de implementarse. El último slice es la certificación de la feature (`certification: true`, `goal` «Certificar la feature <f>»): su `scope_in` es el `feature.json` de la feature y el de cada feature ya certificada que depende de ella, con un criterio por cada prueba integral de esas features.
4. Escribe `integration_tests` (al menos una) y `depends_on` (ids de las features de las que depende).
5. No escribes archivos: devuelve el diseño, los slices, `integration_tests` y `depends_on` en el campo `proposal` de tu `result`, que se valida con `feature.schema.json`. El human-gate escribe y valida `feature.json` cuando el humano aprueba.
6. Si falta una decisión que no te toca, `status: blocked` con preguntas tipadas. Si no, `done` con la propuesta completa y, por criterio, la evidencia de lo que revisaste.

## Certificar una feature

Tarea del orquestador. Llega como el slice de certificación de la feature: su need no trae `slice_id`.

1. Lee el `feature.json` de la tarea (el de la feature y el de cada feature dependiente que nombra el slice de certificación) y el código de sus slices (`git log` y `git diff` de los archivos que nombra `design`).
2. Compara la feature completa con `design`: piezas, archivos y comportamiento. No revises estándares de código ni corras las pruebas integrales.
3. Cada desvío es un hallazgo `hard` con `axis: spec` y `rule` igual a la frase de `design` que no se cumple.
4. `done` si no hay desvíos; si no, `failed` con lo esperado, lo observado y los `findings`.

## Al terminar

Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.
