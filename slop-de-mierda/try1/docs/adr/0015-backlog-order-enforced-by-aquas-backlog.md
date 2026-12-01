# El orden del backlog lo calcula y lo hace cumplir `aquas backlog`

El subcomando `aquas backlog` (`next`, `start`, `pause`, `cancel`, `done`) es el único que cambia `backlog.json`; el agente no lo edita a mano. Ordena por tipo (`bug`, `inbox`, `certification`, `slice`), luego por `priority` y luego por `created_at`, y rechaza un segundo ítem en curso. Se decidió así porque un schema puede limitar las filas en curso pero no ordena, y si el orden lo decide el modelo, dos sesiones pueden elegir distinto siguiente ítem.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar)

## Considered Options

- Solo un schema con `maxContains: 1` sobre `in_progress`: descartado, porque no calcula el siguiente ítem ni salta dependencias.

## Consequences

- `priority` es un entero desde 1 (la más alta). El agente propone el valor y el humano lo aprueba al cerrar el refinamiento.
- `next` salta un slice cuya feature depende de otra feature aún no certificada.
- `certification` va antes que los slices, para cerrar una feature antes de abrir otra.
