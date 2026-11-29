# Chequeo de cierre en dos capas: código primero, checklist después

Los agentes olvidan reglas escritas que son secundarias a su tarea principal. Por eso, cuando el orchestrator, el implementer, el qa o el human-gate intentan terminar, corre un chequeo de cierre. Primero van los chequeos por código, que bloquean con el error exacto. Después va un checklist de lo que el código no puede juzgar. El agente responde cada pregunta en `self_check`, y el chequeo bloquea hasta que esté completo. Lo hace el propio agente porque es quien tiene el contexto, y la respuesta queda registrada porque, sin evidencia, nada se da por hecho.

## Status

accepted (2026-11-29, turno `20261129-151958`; sin implementar)

## Considered Options

- Que el human-gate revisara al orquestador: descartado, porque solo ve el `result` final, no el contexto en que se trabajó.
- Un recordatorio que bloquea una sola vez: descartado, porque no deja rastro de si el agente revisó o solo contestó «ok».
- Checklist para architect, reviewer, auditor y reader: descartado, porque su contrato ya es la revisión; preguntarles «¿lo hiciste?» repite la tarea.

## Consequences

- Todo punto candidato al checklist se intenta primero como chequeo por código.
- El schema `result` gana el campo `self_check`.
