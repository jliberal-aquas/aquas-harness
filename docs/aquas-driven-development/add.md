---
sources:
  - tools/internal/backlog/backlog.go
  - tools/internal/backlog/io.go
  - .aquas-governance/config/contracts/backlog.schema.json
  - .aquas-governance/config/contracts/feature.schema.json
verified: d9690f4
---

# Agregar fila

> **En una frase.** `aquas backlog add` recibe el tipo (`slice`, `bug` o `inbox`) y la [feature](../../GLOSSARY.md) de una fila nueva (un `inbox` no lleva feature, solo su [turno](../../GLOSSARY.md)), comprueba que el `feature.json` de esa feature exista y cumpla su schema, y la guarda al final del [backlog](../../GLOSSARY.md) como `pending` con el siguiente id libre.

## Estás aquí

Primera de cuatro etapas del [Backlog de AQUAS Driven Development](README.md):

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
  style A fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Agregar fila](#agregar-fila): esta página.
- [Elegir siguiente](next.md): toma la primera fila pendiente o pausada y salta las que esperan a otra feature.
- [Arrancar o pausar](start-and-pause.md): deja una sola fila en curso y pausa solo lo que se puede retomar.
- [Cerrar fila](close.md): archiva la fila y crea la fila de [certification](../../GLOSSARY.md).

## Lo que ya sabes

El [Backlog de AQUAS Driven Development](README.md) deja que solo el código escriba las filas. En el [caso conductor](driving-case.md), el [backlog](../../GLOSSARY.md) está vacío y hay tres features con su `feature.json`: `users-read`, `users-write` y `users-broken`, esta última sin pruebas integrales. Cada una trae un [slice](../../GLOSSARY.md) `S1`. Esta página muestra qué pasa con cada intento de agregar una fila. Un [bug](../../GLOSSARY.md) además guarda el [turno](../../GLOSSARY.md) donde se vio el error, y un [inbox](../../GLOSSARY.md) el turno donde llegó la necesidad.

## Entrada

Los comandos del caso conductor y el estado de su `feature.json`:

```mermaid
flowchart TD
  c1[/"add slice users-read S1<br/>feature.json válido"/] ~~~ c2[/"add slice users-broken S1<br/>feature.json sin integration_tests"/] ~~~ c3[/"add certification users-read"/] ~~~ c4[/"add bug users-read S1, sin -turn"/] ~~~ c5[/"add inbox, sin -turn"/] ~~~ c6[/"add inbox -turn 20261129-100300"/]
```

## Resultado

Un bloque por comando:

```mermaid
flowchart TD
  subgraph K1["Feature válida"]
    direction LR
    a1[/"add slice users-read S1"/] --> b1[/"fila 1 agregada al final, status: pending"/]
  end
  subgraph K2["Feature inválida"]
    direction LR
    a2[/"add slice users-broken S1"/] --> b2[/"rechazado, código 1<br/>backlog.json sin cambios"/]
  end
  subgraph K3["Certification a mano"]
    direction LR
    a3[/"add certification users-read"/] --> b3[/"rechazado, código 1"/]
  end
  subgraph K4["Bug sin turno"]
    direction LR
    a4[/"add bug users-read S1"/] --> b4[/"rechazado, código 1"/]
  end
  subgraph K5["Inbox sin turno"]
    direction LR
    a5[/"add inbox"/] --> b5[/"rechazado, código 1"/]
  end
  subgraph K6["Inbox con turno"]
    direction LR
    a6[/"add inbox -turn 20261129-100300"/] --> b6[/"fila agregada al final, status: pending"/]
  end
  K1 ~~~ K2 ~~~ K3 ~~~ K4 ~~~ K5 ~~~ K6
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
  style b4 fill:#ffd54f,color:#000
  style b5 fill:#ffd54f,color:#000
  style b6 fill:#ffd54f,color:#000
```

La fila 1 recibió el id 1, porque el backlog estaba vacío, y quedó al final de las líneas: el orden de las líneas es la prioridad. La fila no guarda rutas: se deducen de ella (para un slice, su `feature.json`). Ejecución real del 2026-11-29, commit base `cfae101` más los cambios sin commit de esta sesión, sobre un backlog vacío:

```text
> aquas backlog add -type slice -initiative users -feature users-read -slice S1
fila 1 agregada (slice)
código de salida: 0

> aquas backlog add -type slice -initiative users -feature users-broken -slice S1
rechazado: feature.json no cumple el schema feature: product/work/initiatives/users/features/users-broken/feature.json: no cumple feature.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/feature.schema.json#'
- at '': missing property 'integration_tests'
- at '/slices': minItems: got 0, want 1
código de salida: 1

> aquas backlog add -type certification -initiative users -feature users-read
rechazado: add solo agrega slice, bug e inbox; la certification la crea aquas backlog al cerrar el último slice o bug de una feature
código de salida: 1

> aquas backlog add -type bug -initiative users -feature users-read -slice S1
rechazado: un bug exige -turn con el turno donde se vio el error
código de salida: 1

> aquas backlog add -type inbox
rechazado: un inbox exige -turn con el turno donde llegó la necesidad
código de salida: 1

> aquas backlog add -type inbox -turn 20261129-100300
fila 2 agregada (inbox)
código de salida: 0
```

## La validación antes de escribir

Recién aquí el nombre: la **validación antes de escribir** hace que ninguna fila entre al backlog si su feature no existe, no cumple el schema, si el tipo no es slice, bug ni inbox o si un bug o un inbox no traen su turno. Un [inbox](../../GLOSSARY.md) no tiene feature, así que no se valida ninguna: se agrega con su turno y queda al final, hasta que el comando que crea el turno lo reemplace. Se diseñó así para que el backlog no apunte a una definición rota y para que la certification nazca solo del cierre de la feature, que es lo que prueba que sus slices terminaron.

```mermaid
flowchart TD
  Q{¿El tipo es slice, bug o inbox?} -->|no| R1([Rechazada])
  Q -->|sí| T{¿Es un bug o un inbox sin turno?}
  T -->|sí| R3([Rechazada])
  T -->|no| F{¿Es slice o bug y su feature.json existe y cumple el schema?}
  F -->|no| R2([Rechazada, no se escribe nada])
  F -->|sí| W([Se guarda al final])
```

Al guardar, el schema `backlog` revisa además la forma de la fila: un `bug` con `slice` de la forma `S<n>` y con `turn` de la forma `<fecha>-<hora>`, un `inbox` con su `turn` y sin [initiative](../../GLOSSARY.md), feature ni slice, y un slice sin `turn`.

## Cuándo se detiene

Las salidas con código 1 de arriba son las paradas de esta etapa: feature sin `feature.json`, feature que no cumple su schema, tipo que no es slice, bug ni inbox, y bug o inbox sin `-turn`. En todos los casos `backlog.json` queda como estaba.

## Síntesis

```mermaid
flowchart TD
  Q{¿La fila pasa las comprobaciones?} -->|sí| A([Fila pending al final con el siguiente id])
  Q -->|no| R([Código 1 y backlog intacto])
```

Una fila entra solo si lo que referencia ya está definido y es válido. Una consecuencia directa: todo ítem del backlog tiene una feature que el código pudo leer al momento de agregarlo.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones**
- `Add` en `tools/internal/backlog/io.go`: abre la raíz, carga el estado, valida la feature con `checkFeature` (solo slice y bug), llama a `add` y guarda. Si algo falla no se escribe nada.
- `checkFeature`: lee `product/work/initiatives/<initiative>/features/<feature>/feature.json`. Si no existe, devuelve `ErrUnknownFeature`; si no cumple el schema `feature`, `ErrInvalidFeature`.
- `add` en `tools/internal/backlog/backlog.go`: rechaza todo tipo que no sea `slice`, `bug` o `inbox` con `errNotAddable`, un bug sin `Turn` con `errBugNeedsTurn` y un inbox sin `Turn` con `errInboxNeedsTurn`; asigna `ID = newID()` y `Status = pending`, y agrega la fila al final de `open`.
- `newID`: 1 más el mayor id entre `backlog.json` y `backlog-archive.json`, así un id cerrado no se reutiliza.
- `save`: valida las dos listas contra el schema `backlog` antes de escribir y escribe cada archivo con temporal y `Rename`.

**Códigos de salida:** 0 fila agregada; 1 rechazo por regla (los errores de arriba o un schema roto); 2 error de uso o de lectura.

**Recorrido completo**

```mermaid
flowchart TD
  S([add]) --> L[Cargar el backlog]
  L --> T{¿slice, bug o inbox?}
  T -->|no| X([errNotAddable])
  T -->|sí| C[Validar feature.json, si es slice o bug]
  C --> A[Agregar la fila]
  A --> V[Validar el backlog contra su schema]
  V --> G([Guardar los dos archivos])
```

- [Cargar el backlog](README.md): lee los dos archivos y descubre las features.
- [Validar feature.json, si es slice o bug](#la-validación-antes-de-escribir): `checkFeature`.
- [Agregar la fila](#la-validación-antes-de-escribir): `add`.
- [Validar el backlog contra su schema](README.md): `save`.

</details>

**Siguiente:** [Elegir siguiente](next.md). Recibe las filas `pending` y decide cuál toca.
