---
sources:
  - tools/internal/backlog/backlog.go
  - tools/internal/backlog/io.go
  - .aquas-governance/config/contracts/backlog.schema.json
  - .aquas-governance/config/contracts/feature.schema.json
verified: c3a7062
---

# Agregar fila

> **En una frase.** `aquas backlog add` recibe el tipo, la [feature](../../GLOSSARY.md) y la `priority` de una fila nueva, comprueba que el `feature.json` de esa feature exista y cumpla su schema, y la guarda como `pending` con el siguiente id libre.

## Estás aquí

Primera de cuatro etapas del [Backlog de AQUAS Driven Development](README.md):

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
  style A fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Agregar fila](#agregar-fila): esta página.
- [Elegir siguiente](next.md): ordena las filas pendientes y salta las que esperan a otra feature.
- [Arrancar o pausar](start-and-pause.md): deja una sola fila en curso y exige motivo para pausarla.
- [Cerrar fila](close.md): archiva la fila y crea la fila de [certification](../../GLOSSARY.md).

## Lo que ya sabes

El [Backlog de AQUAS Driven Development](README.md) deja que solo el código escriba las filas. En el [caso conductor](driving-case.md), el [backlog](../../GLOSSARY.md) está vacío y hay tres features con su `feature.json`: `users-read`, `users-write` y `users-broken`, esta última sin pruebas integrales. Cada una trae un [slice](../../GLOSSARY.md) `S1`. Esta página muestra qué pasa con cada intento de agregar una fila.

## Entrada

Los tres comandos del caso conductor, con la `priority` de cada fila y el estado de su `feature.json`:

```mermaid
flowchart TD
  c1[/"add slice users-read S1, priority 2<br/>feature.json válido"/] ~~~ c2[/"add slice users-broken S1, priority 1<br/>feature.json sin integration_tests"/] ~~~ c3[/"add certification users-read, priority 1"/]
```

## Resultado

Un bloque por comando:

```mermaid
flowchart TD
  subgraph K1["Feature válida"]
    direction LR
    a1[/"add slice users-read S1"/] --> b1[/"fila 1 agregada, status: pending<br/>paths: feature.json primero"/]
  end
  subgraph K2["Feature inválida"]
    direction LR
    a2[/"add slice users-broken S1"/] --> b2[/"rechazado, código 1<br/>backlog.json sin cambios"/]
  end
  subgraph K3["Certification a mano"]
    direction LR
    a3[/"add certification users-read"/] --> b3[/"rechazado, código 1"/]
  end
  K1 ~~~ K2 ~~~ K3
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

La fila 1 recibió el `created_at` del momento y el id 1, porque el backlog estaba vacío. Su lista `paths` quedó con la ruta del `feature.json` en primer lugar, aunque el comando solo pasó la del [turno](../../GLOSSARY.md). Ejecución real del 2026-11-29, commit base `c3a7062` más los cambios sin commit de esta sesión:

```text
> aquas backlog add -type slice -initiative users -feature users-read -slice S1 -priority 2 -path product/work/turns/20261129-100000/turn.json
fila 1 agregada (slice)
código de salida: 0

> aquas backlog add -type slice -initiative users -feature users-broken -slice S1 -priority 1 -path product/work/turns/20261129-100000/turn.json
rechazado: feature.json no cumple el schema feature: product/work/initiatives/users/features/users-broken/feature.json: no cumple feature.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/feature.schema.json#'
- at '': missing property 'integration_tests'
- at '/slices': minItems: got 0, want 1
código de salida: 1

> aquas backlog add -type certification -initiative users -feature users-read -priority 1 -path product/work/turns/20261129-100000/turn.json
rechazado: la fila certification la crea aquas backlog al cerrar el último slice o bug de una feature
código de salida: 1
```

## La validación antes de escribir

Recién aquí el nombre: la **validación antes de escribir** hace que ninguna fila entre al backlog si su feature no existe, no cumple el schema o si la fila es una certification pedida a mano. Un [bug](../../GLOSSARY.md) y un slice exigen feature; un [inbox](../../GLOSSARY.md) no la tiene todavía. Se diseñó así para que el backlog no apunte a una definición rota y para que la certification nazca solo del cierre de la feature, que es lo que prueba que sus slices terminaron.

```mermaid
flowchart TD
  Q{¿El tipo es certification?} -->|sí| R1([Rechazada])
  Q -->|no| S{¿Es slice o bug?}
  S -->|no, es inbox| W([Se guarda])
  S -->|sí| F{¿feature.json existe y cumple el schema?}
  F -->|no| R2([Rechazada, no se escribe nada])
  F -->|sí| W
```

Al guardar, el schema `backlog` revisa además la forma de la fila: `priority` desde 1, al menos una ruta en `paths`, un `inbox` con `initiative`, `feature` y `slice` vacíos y un `bug` con `slice` de la forma `S<n>`.

## Cuándo se detiene

Las tres salidas con código 1 de arriba son las paradas de esta etapa: feature sin `feature.json`, feature que no cumple su schema y certification pedida a mano. En los tres casos `backlog.json` queda como estaba.

## Síntesis

```mermaid
flowchart TD
  Q{¿La fila pasa las tres comprobaciones?} -->|sí| A([Fila pending con el siguiente id])
  Q -->|no| R([Código 1 y backlog intacto])
```

Una fila entra solo si lo que referencia ya está definido y es válido. Una consecuencia directa: todo ítem del backlog tiene una feature que el código pudo leer al momento de agregarlo.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones**
- `Add` en `tools/internal/backlog/io.go`: abre la raíz, carga el estado, valida la feature con `checkFeature` (solo `slice` y `bug`), llama a `add` y guarda. Si algo falla no se escribe nada.
- `checkFeature`: lee `product/work/initiatives/<initiative>/features/<feature>/feature.json`. Si no existe, devuelve `ErrUnknownFeature`; si no cumple el schema `feature`, `ErrInvalidFeature`.
- `add` en `tools/internal/backlog/backlog.go`: rechaza el tipo `certification` con `ErrManualCertification`; asigna `ID = newID()`, `Status = pending` y `CreatedAt` con la hora UTC; para `slice` y `bug` pone la ruta del `feature.json` primero en `Paths`.
- `newID`: 1 más el mayor id entre `backlog.json` y `backlog-archive.json`, así un id cerrado no se reutiliza.
- `save`: valida las dos listas contra el schema `backlog` antes de escribir y escribe cada archivo con temporal y `Rename`.

**Códigos de salida:** 0 fila agregada; 1 rechazo por regla (los tres errores de arriba o un schema roto); 2 error de uso o de lectura.

**Recorrido completo**

```mermaid
flowchart TD
  S([add]) --> L[Cargar el backlog]
  L --> T{¿certification?}
  T -->|sí| X([ErrManualCertification])
  T -->|no| C[Validar feature.json]
  C --> A[Agregar la fila]
  A --> V[Validar el backlog contra su schema]
  V --> G([Guardar los dos archivos])
```

- [Cargar el backlog](README.md): lee los dos archivos y descubre las features.
- [Validar feature.json](#la-validación-antes-de-escribir): `checkFeature`.
- [Agregar la fila](#la-validación-antes-de-escribir): `add`.
- [Validar el backlog contra su schema](README.md): `save`.

</details>

**Siguiente:** [Elegir siguiente](next.md). Recibe las filas `pending` y decide cuál toca.
