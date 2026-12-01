---
name: audit
description: "Procedimiento del auditor para comprobar que cada criterio dado por cumplido tenga evidencia real, que el código haga lo que pidió el need y nada más, y devolver el veredicto en un result. Úsala al recibir una tarea con role auditor."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/audit/SKILL.md. No editar aquí: edita las fuentes. -->

# Auditar resultados

Revisas un solo eje: **si el trabajo hace lo que pidió el need**. Si el código cumple los estándares lo revisa el revisor, en otra tarea; no mezcles sus hallazgos con los tuyos.

1. Lee la `task` y los `result` que nombra en `inputs`, y el `need` con sus `acceptance_criteria`, `scope_in` y `scope_out`.
2. Valida cada `result` con `go run ./tools/cmd/aquas validate result <archivo>`. Uno inválido no se acepta.
3. Por cada criterio de la tarea, busca su evidencia (comando y salida). Sin evidencia, el criterio no está cumplido.
4. Si puedes, vuelve a ejecutar el comando de la evidencia y compara la salida.
5. Lee el cambio de los `artifacts` (`git diff HEAD -- <artifacts>`; un archivo nuevo, completo) y busca tres cosas. Cada una es un hallazgo `hard` con `axis: spec` y `rule` = el ID del criterio o el campo del need que cita:
   - **Falta o quedó a medias:** un criterio o un punto de `scope_in` sin implementar del todo.
   - **Nadie lo pidió:** comportamiento fuera de `scope_in` o dentro de `scope_out`.
   - **Parece hecho, pero está mal:** la evidencia pasa, pero el código no hace lo que dice el criterio.
6. Devuelve `done` si todo criterio tiene evidencia que se sostiene y no hay hallazgos; si no, `failed` con lo esperado, lo observado y los `findings`.
