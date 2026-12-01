---
name: implement
description: "Procedimiento del implementador para escribir el código de una tarea y devolver un result con evidencia. Úsala al recibir una tarea con role implementer."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/implement/SKILL.md. No editar aquí: edita las fuentes. -->

# Implementar una tarea

1. Lee la `task` y, si existe, el diseño del arquitecto en sus `inputs`.
2. Si el código es Go, aplica la skill `go-engineering`.
3. **Prueba primero.** Por cada criterio, escribe la prueba que lo comprueba y ejecútala antes de cambiar el código: debe fallar por ese criterio. Guarda el comando y su salida en rojo en `evidence`.
4. Implementa solo lo que pide la tarea.
5. Ejecuta de nuevo cada prueba y guarda el comando y su salida en verde. Por criterio quedan dos entradas en este orden: la primera, en rojo antes del cambio; la última, en verde después.
6. Lista en `artifacts` los archivos que creaste o cambiaste.
7. Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.
