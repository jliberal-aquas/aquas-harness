---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/backlog/turn.go
verified: d2d1948
---

# Caso conductor: un turno que llega con un slice en curso

> **En una frase.** El `turn.json` de un [turno](../../GLOSSARY.md) nuevo pasa por `aquas turn` con la fila 1 (un [slice](../../GLOSSARY.md)) en curso, y cada regla del comando aparece con su respuesta real: [inbox](../../GLOSSARY.md), rechazo del refinement, `-to-current`, arranque del propio inbox y sobre inválido.

## Estás aquí

Este es el [caso conductor](../../GLOSSARY.md) de la [Compuerta determinista del turno](README.md); recorre su única caja:

```mermaid
flowchart LR
  A[Registrar turno]
```

- [Registrar turno](README.md): `aquas turn`, explicado en la página principal.

## Lo que ya sabes

La [página principal](README.md) explica que `aquas turn` guarda el mensaje, crea el inbox y no deja guardar un refinement con otra fila en curso. Aquí se ve sobre la [feature](../../GLOSSARY.md) `users-read` y un [backlog](../../GLOSSARY.md) con una fila.

Ejecución real: 2026-11-30, en `product/.tmp/deterministic-gate-case/`, con `go run ./tools/cmd/aquas` del commit `9621da0` más los cambios sin commit del turno `20261129-213532`. Las horas de las filas son las de esa ejecución.

## Entrada

Un `feature.json` válido de `users-read` y los schemas copiados de `.aquas-governance/config/contracts/`; el backlog nace con `add` y `start`:

```mermaid
flowchart LR
  subgraph F["Feature"]
    direction TB
    f1[/"users-read: S1 y S2 (certificación)"/]
  end
  subgraph T["Sobres de aquas turn"]
    direction TB
    t1[/"turno 20261130-100000: necesidad, luego con refinement"/] ~~~ t2[/"turno 20261130-110000: error del slice"/]
  end
  F ~~~ T
```

## Resultado

Un bloque por regla:

```mermaid
flowchart TD
  subgraph K1["Necesidad con la fila 1 en curso"]
    direction LR
    a1[/"aquas turn"/] == gana ==> b1[/"fila inbox 2; siguiente: fila 1"/]
  end
  subgraph K2["Refinement con la fila 1 en curso"]
    direction LR
    a2[/"aquas turn con refinement"/] -. pierde .-> b2[/"código 1, nada escrito"/]
  end
  subgraph K3["Error del slice en curso"]
    direction LR
    a3[/"aquas turn -to-current"/] == gana ==> b3[/"sin inbox nuevo"/]
  end
  subgraph K4["Fila 1 en pausa y el inbox es el siguiente"]
    direction LR
    a4[/"aquas turn con refinement"/] == gana ==> b4[/"inbox en curso y refinement aceptado"/]
  end
  K1 ~~~ K2 ~~~ K3 ~~~ K4
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
  style b4 fill:#ffd54f,color:#000
```

Ejecución real, sin editar (`exit status 1` es la línea de `go run` cuando el comando sale con 1):

```text
> aquas backlog add -type slice ... y aquas backlog start 1
fila 1 agregada (slice)
fila 1 en curso

> aquas turn (necesidad nueva con la fila 1 en curso)
{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"pending","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:14Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"in_progress","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:14Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
siguiente: {"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"in_progress","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:14Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
código de salida: 0

> aquas turn (refinement mientras la fila 1 sigue en curso)
{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"pending","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:14Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"in_progress","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:14Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
siguiente: {"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"in_progress","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:14Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
rechazado: el refinement solo cambia si la fila en curso es el inbox de este turno
exit status 1
código de salida: 1

> aquas turn -to-current (error del slice en curso)
{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"pending","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:14Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"in_progress","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:14Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
siguiente: {"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"in_progress","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:14Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
código de salida: 0

> aquas backlog pause 1, y aquas turn con el refinement
fila 1 en pausa
{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"in_progress","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:16Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"paused","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:15Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
siguiente: {"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"in_progress","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:16Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
código de salida: 0

> aquas turn (sobre inválido)
{"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"in_progress","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:16Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
{"id":1,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"paused","created_at":"2026-11-30T13:06:13Z","updated_at":"2026-11-30T13:06:15Z","priority":2,"path":"product/work/initiatives/users/features/users-read/feature.json"}
siguiente: {"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261130-100000","status":"in_progress","created_at":"2026-11-30T13:06:14Z","updated_at":"2026-11-30T13:06:16Z","priority":1,"path":"product/work/turns/20261130-100000/raw.json"}
rechazado: el turno no cumple los schemas raw y turn: turn: no cumple turn.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/turn.schema.json#'
- at '': missing properties 'status', 'classification', 'refinement', 'response'
- at '/turn_id': 'mal' does not match pattern '^\\d{8}-\\d{6}$'
exit status 1
código de salida: 1

> raw.json del turno 20261130-100000
{
  "turn_id": "20261130-100000",
  "messages": [
    {
      "at": "2026-11-30T13:06:14Z",
      "text": "Quiero listar usuarios por rol"
    },
    {
      "at": "2026-11-30T13:06:16Z",
      "text": "El rol admin"
    }
  ]
}
```

## Cuándo se detiene

Dos salidas del bloque anterior son paradas a propósito: el `refinement` con la fila 1 en curso (`rechazado: el refinement solo cambia si la fila en curso es el inbox de este turno`) y el sobre inválido, que cita el schema que incumple. Ambas salen con código 1, no escriben nada y siguen imprimiendo el backlog y la línea `siguiente:`. El `raw.json` final muestra que el mensaje rechazado no quedó guardado.

## Síntesis

```mermaid
flowchart TD
  Q{¿Quién está en curso?} -->|otra fila| I([Inbox para la necesidad; refinement rechazado])
  Q -->|el inbox del turno| R([Refinement aceptado])
  Q -->|nada y el inbox es el siguiente| S([Arranca el inbox y acepta el refinement])
```

La decisión de dónde cae cada mensaje la toma el código a partir del backlog, no el agente.

**Siguiente:** [Compuerta determinista del turno](README.md). Vuelve a la página principal.
