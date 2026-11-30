---
name: orchestrate
description: "Procedimiento del orquestador: convertir un contrato need en un plan de tareas, despachar cada tarea a su trabajador, auditar los resultados y devolver un result. Úsala al recibir un contrato need o un answer."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/orchestrate/SKILL.md. No editar aquí: edita las fuentes. -->

# Orquestar un contrato need

1. **Leer el contrato.** Solo el `need` recibido. Si falta algo para planificar, devuelve `status: blocked` con preguntas tipadas; no lo supongas. Con `feature_path` y `slice_id`, el need es de un slice o de un bug; con `feature_path` sin `slice_id`, de una certification.
2. **Planificar.** Escribe un `plan` en `product/work/turns/<turn-id>/need<id>/plan.json` (`<turn-id>` sale del `turn_path` del need; `<id>`, del nombre de su archivo en `product/work/needs/`): tareas `task` con `id` (`T1`, `T2`…), `role`, `goal`, `acceptance_criteria` (IDs `AC…` del need) y `depends_on`. Valida con `go run ./tools/cmd/aquas validate plan <archivo>`.
   - **Slice o bug:** `implementer` (prueba en rojo comprobada y luego en verde), `qa` (reejecuta las pruebas y confirma que el rojo fue real), `reviewer` si cambió código Go, y `auditor` (evidencia por criterio y nada fuera de alcance). Sin `architect`: su diseño ya está en `feature.json`, que va en los `inputs` de cada tarea.
   - **Certification:** `architect` (revisa la feature completa contra `design`), `qa` en modo adversarial (corre las `integration_tests` de cada `feature.json` de `scope_in`: la propia y la de cada feature dependiente, que es la regresión) y `auditor`, que cierra.
3. **Despachar.** Lanza a cada trabajador con su `task` como única entrada, respetando `depends_on`. Su `task` va en `task-T<n>.json` y su `result` en `result-T<n>.json`, en la misma carpeta del need.
4. **Validar cada vuelta.** Todo `result` de un trabajador se valida con `aquas validate result`. Si es inválido, devolverlo es lanzar un trabajador nuevo con la misma `task`, su `result` anterior y el error exacto en `inputs`; espera su `result` antes de seguir. Nunca termines a la espera de un trabajador.
5. **Revisar y auditar.** Antes de cerrar, dos tareas separadas, cada una con su propio contexto:
   - Si un `implementer` cambió código Go, una tarea al `reviewer` con el `result` de ese implementador.
   - Una tarea al `auditor` con todos los `result`.
   Un hallazgo `hard` de cualquiera de las dos se devuelve lanzando un implementador nuevo con la misma `task`, su `result` anterior y los hallazgos en `inputs`; espera su `result` antes de seguir. Nunca termines a la espera de un trabajador. No mezcles ni reordenes los hallazgos de ambas.
6. **Devolver.** Tu `result` final: `done` con la evidencia por criterio, `blocked` con preguntas, o `failed` con lo esperado y lo observado. En una certification, cada fallo nombra la feature y el slice dueño del criterio roto, para que entre como `bug`.
7. **Cerrar.** Antes de terminar, llena `self_check` en tu `result` (obligatorio en `done` y `failed`): una entrada `{id, holds, answer}` por cada pregunta de la sección «Checklist de cierre» de tu agente. Tu mensaje final nombra la ruta del `result` (`product/work/turns/<turn-id>/need<id>/result.json`); sin eso el chequeo de cierre no te deja terminar.
8. **Retomar.** Si recibes un `answer`, continúa desde donde quedaste bloqueado.
