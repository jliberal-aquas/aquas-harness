# Un solo binario `aquas` con subcomandos

Las herramientas del gobierno son subcomandos de un único binario, `aquas` (`compile`, `docs check`, `validate`), en lugar de un programa por herramienta (`canonc`, `docscheck`). Así se instala y se invoca una sola cosa, y `validate` reutiliza la unión de capas de la compilación.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `e898626`)
