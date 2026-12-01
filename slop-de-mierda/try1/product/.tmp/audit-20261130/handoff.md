# Handoff: construir el guardián central (bloqueo previo por agente)

Sesión nueva, autorizada por el humano el 2026-11-30 como la última con herramientas libres. Su único alcance es construir el bloqueo y sus pruebas.

## Decisiones del humano (turno 20261130-230738, registrado con `aquas turn`)
1. El guardián central es la primera fila del backlog.
2. Python queda prohibido para todos los agentes, sin excepción.
3. Primero va la línea de clasificación y después el tipo de mensaje. Hay que corregir el choque entre `agents/human-gate.md:10` y `skills/human-communication`.
4. Esta sesión nueva construye el bloqueo. Cuando sus pruebas pasan frente al humano, empieza a regir la lista cerrada de herramientas.

## Insumos (leer antes de diseñar)
- `product/.tmp/audit-20261130/audit-report.md`: auditoría con Fable. Trae las cifras corregidas, 18 órdenes sin cumplir, 17 grupos de reglas sin control y 14 decisiones.
- `product/.tmp/audit-20261130/controls-agents-skills.md`: controles C1 a C14, la lista de herramientas por rol y los subcomandos de `aquas` que faltan.
- `product/.tmp/audit-20261130/controls-constitution.md`: controles P1 a P9.
- `product/.tmp/audit-20261130/probe/`: transcripts que hoy se escapan del chequeo de cierre.

## Estado del backlog que hay que resolver primero
- La fila 105 (closing-check S2) sigue en curso. Terminó antes del alto y su sello coincide, pero no está cerrada ni tiene commit. Hay que decidir con el humano si se cierra o se pausa.
- Las filas de entrada 130 y 131 (turno 20261129-213532) van delante de la fila de entrada del guardián. `aquas backlog reorder` no acepta filas de entrada. Hay que preguntarle al humano cómo dejar el guardián primero; no se edita `backlog.json` a mano.

## Alcance mínimo propuesto (refinarlo con el architect y aprobarlo con el humano)
- **C1 · `aquas hook guard` con `PreToolUse`.** Niega todo por defecto. Tiene una lista cerrada por `agent_type`, analiza la sintaxis del shell (sin operadores ni `python`) y falla cerrado si no puede decidir.
- **C2 · control de `Agent`.** Cada rol solo lanza sus tipos permitidos. Se bloquean los agentes integrados (`general-purpose`, `claude`, `Explore`).
- **C3 · archivos que solo escribe `aquas`.** Son `raw.json`, `turn.json`, `backlog.json`, los sellos y el ledger.
- **Los subcomandos de `aquas` que necesitan los agentes bloqueados para seguir trabajando**, como `need build`, `commit` y `docs stamp`, entre otros.
- **Dos pruebas por regla:** un caso que debe quedar bloqueado y otro que debe pasar.

## Verificar antes de construir (NO CONFIRMADO en la auditoría)
Hay que releer https://code.claude.com/docs/en/hooks , https://code.claude.com/docs/en/sub-agents y https://code.claude.com/docs/en/permissions para resolver tres puntos:
- si el ajuste `agent` aplica la lista de herramientas al hilo principal;
- si `Agent(general-purpose)` en `deny` funciona;
- en qué archivo va `disableBypassPermissionsMode`.
