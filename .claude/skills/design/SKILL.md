---
name: "design"
description: "Procedimiento del arquitecto para diseñar el enfoque técnico de una tarea y devolverlo como result. Úsala al recibir una tarea con role architect."
---

# Diseñar una tarea

1. Lee la `task` y los archivos que nombra en `inputs`.
2. Revisa el código existente que toca la tarea; sigue sus nombres y su estructura.
3. Propón el diseño mínimo: archivos a crear o cambiar, piezas y orden. Ante dos caminos, el que quita piezas.
4. Si hay una decisión que no te toca, devuelve `status: blocked` con preguntas tipadas.
5. Devuelve `done` con el diseño en `artifacts` (rutas de los archivos de diseño) y, por criterio, la evidencia de lo que revisaste (comando y salida).
6. Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.
