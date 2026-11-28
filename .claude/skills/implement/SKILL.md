---
name: "implement"
description: "Procedimiento del implementador para escribir el código de una tarea y devolver un result con evidencia. Úsala al recibir una tarea con role implementer."
---

# Implementar una tarea

1. Lee la `task` y, si existe, el diseño del arquitecto en sus `inputs`.
2. Si el código es Go, aplica la skill `go-engineering`.
3. Implementa solo lo que pide la tarea.
4. Por cada criterio, ejecuta el comando que lo prueba y guarda el comando y su salida real en `evidence`.
5. Lista en `artifacts` los archivos que creaste o cambiaste.
6. Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.
