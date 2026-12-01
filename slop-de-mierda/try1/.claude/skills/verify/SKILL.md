---
name: verify
description: "Procedimiento de QA para probar una tarea contra sus criterios de aceptación y devolver la evidencia en un result y, en una certification, en modo adversarial con las pruebas integrales y la regresión de las features dependientes. Úsala al recibir una tarea con role qa."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/verify/SKILL.md. No editar aquí: edita las fuentes. -->

# Verificar una tarea

1. Lee la `task` y sus criterios.
2. **Slice o bug:** por cada criterio, confirma que la evidencia del implementer trae primero una salida en rojo y después una en verde, y que el rojo falla por ese criterio (no por un error de compilación ni por otra prueba). Si el rojo falta o no es real, el criterio no se cumple. Reejecuta las pruebas.
3. **Certification (modo adversarial):** corre cada `integration_tests` de cada `feature.json` de los `inputs` (la feature propia y sus dependientes) y busca casos que rompan los criterios: entradas límite, orden distinto, archivos ausentes. Cada fallo nombra la feature y el slice dueño del criterio roto.
4. Por cada criterio, define un caso que debe pasar y, si aplica, uno que debe fallar.
5. Ejecuta cada caso y guarda el comando y su salida real en `evidence`.
6. Si un criterio no se cumple, devuelve `status: failed` con lo esperado y lo observado.
7. Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.
