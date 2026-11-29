---
name: "orchestrate"
description: "Procedimiento del orquestador: convertir un contrato need en un plan de tareas, despachar cada tarea a su trabajador, auditar los resultados y devolver un result. Úsala al recibir un contrato need o un answer."
---

# Orquestar un contrato need

1. **Leer el contrato.** Solo el `need` recibido. Si falta algo para planificar, devuelve `status: blocked` con preguntas tipadas; no lo supongas.
2. **Planificar.** Escribe un `plan`: tareas `task` con `id` (`T1`, `T2`…), `role`, `goal`, `acceptance_criteria` (IDs `AC…` del need) y `depends_on`. Valida con `go run ./tools/cmd/aquas validate plan <archivo>`.
3. **Despachar.** Lanza a cada trabajador con su `task` como única entrada, respetando `depends_on`.
4. **Validar cada vuelta.** Todo `result` de un trabajador se valida con `aquas validate result`. Si es inválido, devuélveselo al trabajador con el error exacto.
5. **Revisar y auditar.** Antes de cerrar, dos tareas separadas, cada una con su propio contexto:
   - Si un `implementer` cambió código Go, una tarea al `reviewer` con el `result` de ese implementador.
   - Una tarea al `auditor` con todos los `result`.
   Un hallazgo `hard` de cualquiera de las dos vuelve al implementador. No mezcles ni reordenes los hallazgos de ambas.
6. **Devolver.** Tu `result` final: `done` con la evidencia por criterio, `blocked` con preguntas, o `failed` con lo esperado y lo observado.
7. **Retomar.** Si recibes un `answer`, continúa desde donde quedaste bloqueado.
