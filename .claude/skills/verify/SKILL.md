---
name: "verify"
description: "Procedimiento de QA para probar una tarea contra sus criterios de aceptación y devolver la evidencia en un result. Úsala al recibir una tarea con role qa."
---

# Verificar una tarea

1. Lee la `task` y sus criterios.
2. Por cada criterio, define un caso que debe pasar y, si aplica, uno que debe fallar.
3. Ejecuta cada caso y guarda el comando y su salida real en `evidence`.
4. Si un criterio no se cumple, devuelve `status: failed` con lo esperado y lo observado.
5. Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.
