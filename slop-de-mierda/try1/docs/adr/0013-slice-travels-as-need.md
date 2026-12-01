# Cada slice viaja al orquestador como su propio need

Un turno ya no produce un solo contrato `need`. Su refinamiento produce las definiciones de initiative, feature y slices, que entran al backlog. Cuando un slice pasa a estar en curso, viaja al orquestador como un `need` propio, y el orquestador lo parte en tareas como antes. Se decidió así porque una necesidad del humano suele abarcar varios slices, y cada slice debe construirse, probarse y revisarse por separado.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar). Reemplaza a [ADR 0004](0004-one-turn-one-need.md).

## Consequences

- Un turno sigue siendo una necesidad, pero termina cuando su refinamiento la convierte en ítems del backlog, no cuando hay un `need` completo.
- La cadena queda así: turno → slices en el backlog → un `need` por slice en curso → tareas del orquestador.
