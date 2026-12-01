# Los agentes se pasan el trabajo en contratos validados con código

Todo lo que un agente entrega a otro es un JSON tipado (`raw`, `turn`, `need`, `plan`, `task`, `result` o `answer`) que `aquas validate` compara con su JSON Schema. Se decidió que la validez la decida una librería y no el juicio del modelo, para que un campo mal escrito o faltante detenga el flujo con un error exacto.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `917cee3`)

## Consequences

- Los schemas viven en `config/contracts/` de cada capa, así que un producto puede cambiarlos en su propia capa.
- Para cambiar qué acepta un contrato se edita su schema, nunca la instrucción del agente.
