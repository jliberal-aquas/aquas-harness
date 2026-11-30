---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/backlog/backlog.go
  - tools/internal/backlog/io.go
verified: d9690f4
---

# Caso conductor: dos features, la segunda depende de la primera

> **En una frase.** Dos [features](../../GLOSSARY.md) de ejemplo, `users-read` y `users-write`, se cargan al [backlog](../../GLOSSARY.md) y se ejecutan con `aquas backlog` de principio a fin, y cada regla del comando aparece con su respuesta real: una fila saltada, varios rechazos, tres [certifications](../../GLOSSARY.md), una de ellas por un [bug](../../GLOSSARY.md).

## Estás aquí

Este es el [caso conductor](../../GLOSSARY.md) del [Backlog de AQUAS Driven Development](README.md). Recorre todo el mapa:

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
```

- [Agregar fila](add.md): los `add` del primer tramo.
- [Elegir siguiente](next.md): cada `next`.
- [Arrancar o pausar](start-and-pause.md): los `start` y `pause` del segundo tramo.
- [Cerrar fila](close.md): los `done` y el `cancel`.

## Lo que ya sabes

La [página principal](README.md) explica que `aquas backlog` es el único que escribe el backlog y que decide con código el siguiente ítem. Aquí se ve sobre dos features de la [initiative](../../GLOSSARY.md) `users`, cada una con un [slice](../../GLOSSARY.md), cuyo orden de líneas choca con su dependencia: `users-write` se agrega primero, pero necesita a `users-read`.

Ejecución real: 2026-11-29, en `product/.tmp/aquas-driven-development/`, que hace de `-root` (los comandos se corrieron desde esa carpeta con el valor por defecto `.`). El binario se compiló del commit `3fe3038` más los cambios sin commit del [turno](../../GLOSSARY.md) `20261129-213532`; los dos `add` rechazados de certification e [inbox](../../GLOSSARY.md) se volvieron a correr el mismo día con el binario del commit `cfae101` más los cambios sin commit, porque su mensaje cambió al aceptar `add -type inbox -turn`. Los sellos del [chequeo de cierre](../../GLOSSARY.md) que exige `done` los escribió el comando real `aquas hook ... closing-check` sobre un turno de prueba. Los comandos corrieron en dos tandas seguidas sobre el mismo backlog; la segunda empieza donde terminó la primera. Se usa el binario y no `go run` porque `go run` cambia el código de salida 2 por 1.

## Entrada

Los schemas son copia de los de `.aquas-governance/config/contracts/`. Las tres definiciones de feature están escritas a mano; ninguna fila existe todavía. El orden de las líneas de `backlog.json` es la prioridad, y `add` agrega siempre al final:

```mermaid
flowchart LR
  subgraph S["Schemas copiados"]
    direction TB
    s1[/"backlog, feature, initiative"/]
  end
  subgraph F["Features de la initiative users"]
    direction TB
    f1[/"users-read: depends_on []"/] ~~~ f2[/"users-write: depends_on users-read"/] ~~~ f3[/"users-broken: sin integration_tests, slices vacío"/]
  end
  subgraph B["Backlog"]
    direction TB
    b1[/"backlog.json: ausente"/]
  end
  S ~~~ F ~~~ B
```

Cada feature válida trae un slice `S1` con un criterio `AC1`. Los bugs de la segunda tanda guardan los turnos `20261129-100100` y `20261129-100200`, que no existen en disco porque el backlog solo guarda el `turn_id`.

## Resultado

Salida real, sin editar. El texto que sigue a cada `>` es el comando; `aquas` es el binario compilado.

**Tanda 1 · agregar, elegir, arrancar, pausar y cerrar `users-read`.** `add` de `users-write` y de `users-read` (la fila 1 queda antes que la 2), cuatro `add` rechazados (feature rota, certification a mano, [inbox](../../GLOSSARY.md) sin `-turn`, bug sin `-turn`), `next` que salta la fila 1 porque espera a `users-read`, un `start` fuera de orden y uno con otra fila en curso que se rechazan, una pausa (sin motivo: el motivo vive en el turno), la reanudación de la fila pausada que `next` vuelve a devolver y el cierre de la fila 2 con su certification. Al final, el contenido de los dos archivos:

```text
> aquas backlog add -type slice -initiative users -feature users-write -slice S1
fila 1 agregada (slice)
código de salida: 0

> aquas backlog add -type slice -initiative users -feature users-read -slice S1
fila 2 agregada (slice)
código de salida: 0

> aquas backlog add -type slice -initiative users -feature users-broken -slice S1
rechazado: feature.json no cumple el schema feature: product/work/initiatives/users/features/users-broken/feature.json: no cumple feature.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/feature.schema.json#'
- at '': missing property 'integration_tests'
- at '/slices': minItems: got 0, want 1
código de salida: 1

> aquas backlog add -type certification -initiative users -feature users-read
rechazado: add solo agrega slice, bug e inbox; la certification la crea aquas backlog al cerrar el último slice o bug de una feature
código de salida: 1

> aquas backlog add -type inbox
rechazado: un inbox exige -turn con el turno donde llegó la necesidad
código de salida: 1

> aquas backlog add -type bug -initiative users -feature users-read -slice S1
rechazado: un bug exige -turn con el turno donde se vio el error
código de salida: 1

> aquas backlog next
{
  "id": 2,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S1",
  "turn": "",
  "status": "pending",
  "paths": [
    "product/work/initiatives/users/features/users-read/feature.json"
  ]
}
código de salida: 0

> aquas backlog start 1
rechazado: no es el siguiente ítem del backlog: el siguiente es 2, no 1
código de salida: 1

> aquas backlog start 2
fila 2 en curso
código de salida: 0

> aquas backlog start 1
rechazado: ya hay un ítem en curso: fila 1 (en curso: 2)
código de salida: 1

> aquas backlog pause 2
fila 2 en pausa
código de salida: 0

> aquas backlog next
{
  "id": 2,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S1",
  "turn": "",
  "status": "paused",
  "paths": [
    "product/work/initiatives/users/features/users-read/feature.json"
  ]
}
código de salida: 0

> aquas backlog start 2
fila 2 en curso
código de salida: 0

> aquas backlog done 2
fila 2 terminada y archivada
fila 3 agregada (certification de users-read)
código de salida: 0

> aquas backlog next
{
  "id": 3,
  "type": "certification",
  "initiative": "users",
  "feature": "users-read",
  "slice": "",
  "turn": "",
  "status": "pending",
  "paths": [
    "product/work/initiatives/users/features/users-read/feature.json"
  ]
}
código de salida: 0

> aquas backlog start 3
fila 3 en curso
código de salida: 0

> aquas backlog done 3
fila 3 terminada y archivada
código de salida: 0

> aquas backlog next
{
  "id": 1,
  "type": "slice",
  "initiative": "users",
  "feature": "users-write",
  "slice": "S1",
  "turn": "",
  "status": "pending",
  "paths": [
    "product/work/initiatives/users/features/users-write/feature.json"
  ]
}
código de salida: 0

> cat product/work/backlog.json
[
  {"id":1,"type":"slice","initiative":"users","feature":"users-write","slice":"S1","turn":"","status":"pending"}
]
> cat product/work/backlog-archive.json
[
  {"id":2,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"done"},
  {"id":3,"type":"certification","initiative":"users","feature":"users-read","slice":"","turn":"","status":"done"}
]
```

**Tanda 2 · certificar `users-write`, un bug y la recertificación.** Cierre de la fila 1 y de su certification, un bug en `users-read` ya certificada que no se puede pausar, otro bug cancelado y la certification de `users-read` con la regresión de `users-write`:

```text
> aquas backlog start 1
fila 1 en curso
código de salida: 0

> aquas backlog done 1
fila 1 terminada y archivada
fila 4 agregada (certification de users-write)
código de salida: 0

> aquas backlog next
{
  "id": 4,
  "type": "certification",
  "initiative": "users",
  "feature": "users-write",
  "slice": "",
  "turn": "",
  "status": "pending",
  "paths": [
    "product/work/initiatives/users/features/users-write/feature.json"
  ]
}
código de salida: 0

> aquas backlog start 4
fila 4 en curso
código de salida: 0

> aquas backlog done 4
fila 4 terminada y archivada
código de salida: 0

> aquas backlog add -type bug -initiative users -feature users-read -slice S1 -turn 20261129-100100
fila 5 agregada (bug)
código de salida: 0

> aquas backlog next
{
  "id": 5,
  "type": "bug",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S1",
  "turn": "20261129-100100",
  "status": "pending",
  "paths": [
    "product/work/initiatives/users/features/users-read/feature.json",
    "product/work/turns/20261129-100100/turn.json"
  ]
}
código de salida: 0

> aquas backlog start 5
fila 5 en curso
código de salida: 0

> aquas backlog pause 5
rechazado: un inbox o un bug no se pausa: 5
código de salida: 1

> aquas backlog done 5
fila 5 terminada y archivada
fila 6 agregada (certification de users-read)
código de salida: 0

> aquas backlog add -type bug -initiative users -feature users-read -slice S1 -turn 20261129-100200
fila 7 agregada (bug)
código de salida: 0

> aquas backlog cancel 7
fila 7 cancelada y archivada
código de salida: 0

> aquas backlog next
{
  "id": 6,
  "type": "certification",
  "initiative": "users",
  "feature": "users-read",
  "slice": "",
  "turn": "",
  "status": "pending",
  "paths": [
    "product/work/initiatives/users/features/users-read/feature.json",
    "product/work/initiatives/users/features/users-write/feature.json"
  ]
}
código de salida: 0

> cat product/work/backlog.json
[
  {"id":6,"type":"certification","initiative":"users","feature":"users-read","slice":"","turn":"","status":"pending"}
]
> cat product/work/backlog-archive.json
[
  {"id":2,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"done"},
  {"id":3,"type":"certification","initiative":"users","feature":"users-read","slice":"","turn":"","status":"done"},
  {"id":1,"type":"slice","initiative":"users","feature":"users-write","slice":"S1","turn":"","status":"done"},
  {"id":4,"type":"certification","initiative":"users","feature":"users-write","slice":"","turn":"","status":"done"},
  {"id":5,"type":"bug","initiative":"users","feature":"users-read","slice":"S1","turn":"20261129-100100","status":"done"},
  {"id":7,"type":"bug","initiative":"users","feature":"users-read","slice":"S1","turn":"20261129-100200","status":"cancelled"}
]
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué respondió el comando?} -->|ejecutó la regla| O([Código 0 y archivos actualizados])
  Q -->|la regla no se cumple| F([Código 1 y archivos intactos])
```

En todo el recorrido, solo `aquas backlog` modificó `backlog.json` y `backlog-archive.json`, y siempre pasó por el mismo orden de reglas. Una consecuencia directa: el estado final se reconstruye leyendo los dos archivos, sin conocer qué agente dio cada orden.

**Siguiente:** [Backlog de AQUAS Driven Development](README.md). Vuelve a la vista completa.
