---
name: "audit"
description: "Procedimiento del auditor para comprobar que cada criterio dado por cumplido tenga evidencia real, y devolver el veredicto en un result. Úsala al recibir una tarea con role auditor."
---

# Auditar resultados

1. Lee la `task` y los `result` que nombra en `inputs`.
2. Valida cada `result` con `go run ./tools/cmd/aquas validate result <archivo>`. Uno inválido no se acepta.
3. Por cada criterio de la tarea, busca su evidencia (comando y salida). Sin evidencia, el criterio no está cumplido.
4. Si puedes, vuelve a ejecutar el comando de la evidencia y compara la salida.
5. Devuelve `done` si todo criterio tiene evidencia que se sostiene; si no, `failed` con lo esperado y lo observado.
