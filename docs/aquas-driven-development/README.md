---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/backlog/backlog.go
  - tools/internal/backlog/io.go
  - .aquas-governance/config/contracts/backlog.schema.json
  - .aquas-governance/config/contracts/initiative.schema.json
  - .aquas-governance/config/contracts/feature.schema.json
verified: e362015
---

# Backlog de AQUAS Driven Development

> **En una frase.** El comando `aquas backlog` guarda en dos archivos JSON las filas del [backlog](../../GLOSSARY.md) y decide con código cuál se ejecuta: una sola a la vez, en el orden de las líneas y sin adelantarse a las [features](../../GLOSSARY.md) de las que depende.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md). Cada caja es un subcomando de `aquas backlog` con decisiones propias, y tiene su página:

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
```

- [Agregar fila](add.md): escribe la fila nueva ([slice](../../GLOSSARY.md), [bug](../../GLOSSARY.md) o [inbox](../../GLOSSARY.md)); un slice o un bug solo si la [feature](../../GLOSSARY.md) que nombra existe y es válida.
- [Elegir siguiente](next.md): toma la primera fila pendiente o pausada por tipo y posición, y salta las que esperan a otra feature.
- [Arrancar o pausar](start-and-pause.md): deja una sola fila en curso y pausa solo lo que se puede retomar.
- [Cerrar fila](close.md): archiva la fila, ya sea por `done` o por `cancel`; no crea filas: la [certification](../../GLOSSARY.md) es el último slice de cada feature y se agrega con `add` como cualquier otro.

## Lo que ya sabes

Si el orden de la lista lo decide el agente que la lee, dos sesiones pueden elegir ítems distintos, dos ítems pueden quedar en curso a la vez y una feature puede empezar antes de que termine aquella de la que depende. `aquas backlog` mueve esa decisión al código: el agente pide el siguiente ítem y el código responde, o rechaza.

El [caso conductor](driving-case.md) de esta capacidad ejecuta el comando de verdad sobre dos features de ejemplo, `users-read` y `users-write`, en la que la segunda depende de la primera. Cada una trae dos [slices](../../GLOSSARY.md), el trabajo que se construye y se prueba solo: `S1` y `S2`, que es su certificación.

## Entrada

Lo que existe en el caso conductor antes del primer comando: dos definiciones de feature, una de ellas con dependencia, y un backlog vacío.

```mermaid
flowchart LR
  subgraph R["feature.json de users-read"]
    direction TB
    r1[/"depends_on: []"/] ~~~ r2[/"slices: S1, S2 (certificación)"/]
  end
  subgraph W["feature.json de users-write"]
    direction TB
    w1[/"depends_on: users-read"/] ~~~ w2[/"slices: S1, S2 (certificación)"/]
  end
  subgraph B["Backlog"]
    direction TB
    b1[/"backlog.json: ausente"/]
  end
  R ~~~ W ~~~ B
```

## Resultado

Un bloque por regla. Cada uno parte del mismo backlog: las filas 1 y 2 son los slices `S1` y `S2` de `users-write`, y las filas 3 y 4 los de `users-read`; el orden de las líneas es la prioridad.

```mermaid
flowchart TD
  subgraph K1["Salto por dependencia"]
    direction LR
    a1[/"next"/] -. filas 1 y 2 se saltan .-> b1[/"users-read sin certificar"/]
    a1 == gana ==> c1[/"fila 3"/]
  end
  subgraph K2["Un solo ítem en curso"]
    direction LR
    a2[/"start 1, con la fila 3 en curso"/] --> b2[/"rechazado, código 1"/]
  end
  subgraph K3["La certificación es el último slice"]
    direction LR
    a3[/"done 3"/] --> b3[/"sin fila nueva; next devuelve la fila 4, S2 de users-read"/]
  end
  K1 ~~~ K2 ~~~ K3
  style c1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

Las filas 1 y 2 van primero en las líneas, pero esperan a `users-read`; por eso `next` devuelve la fila 3. Con la fila 3 en curso, `start 1` no puede arrancar. Al cerrar `S1` de `users-read`, el código solo archiva: la fila de su certificación (`S2`) ya estaba en el backlog y `next` la devuelve. Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión:

```text
> aquas backlog start 1
rechazado: ya hay un ítem en curso: fila 1 (en curso: 3)
código de salida: 1

> aquas backlog done 3
fila 3 terminada y archivada
código de salida: 0

> aquas backlog next
{
  "id": 4,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S2",
  "turn": "",
  "status": "pending",
  "created_at": "2026-11-30T12:37:51Z",
  "updated_at": "2026-11-30T12:37:51Z",
  "priority": 3,
  "path": "product/work/initiatives/users/features/users-read/feature.json"
}
código de salida: 0
```

## El backlog lo hace cumplir el código

Recién aquí el nombre: el **backlog impuesto por código** es la combinación de dos archivos JSON validados con schema y un subcomando que es el único que los escribe. Se diseñó así para que «un solo ítem en curso» y «primero lo que toca» sean reglas que se comprueban y no acuerdos que alguien puede olvidar.

Dónde se decide cada cosa:

```mermaid
flowchart TD
  Q{¿Qué comprueba?} -->|forma de la fila| S([El schema backlog rechaza al guardar])
  Q -->|orden y dependencias| G([El código de backlog.go decide])
  Q -->|feature existe y es válida| F([io.go valida feature.json antes de escribir])
```

Un schema puede limitar cuántas filas están en curso, pero no ordena ni recorre dependencias. Por eso las reglas de forma viven en `backlog.schema.json` y las de orden y dependencias, en Go.

## La certificación es el último slice

`done` y `cancel` solo archivan: ninguno crea filas. La [certification](../../GLOSSARY.md) de una feature es su último slice, el que lleva `certification: true` en su `feature.json`, y lo escribe el human-gate al refinar la feature. Su fila entra al backlog con `add`, igual que las demás, y `next` la salta mientras otra fila de su feature siga abierta. Una feature cuenta como certificada para `depends_on` cuando el último de sus slices de certificación está `done` en el archivo y no le quedan filas abiertas. Si un [bug](../../GLOSSARY.md) llega a una feature ya certificada, el human-gate agrega a su `feature.json` un slice nuevo de certificación y su fila detrás del bug: mientras esa fila siga abierta, la feature deja de contar como certificada. Mover un slice a otra feature es cancelarlo en la de origen y agregarlo en la de destino con `aquas backlog add`. Las reglas viven en `certified` y `blocked`, en `tools/internal/backlog/backlog.go`.

## Cuándo se detiene

El código rechaza con código 1 y no escribe nada cuando la regla no se cumple. Ejecución real con una feature cuyo `feature.json` no trae pruebas integrales:

```text
> aquas backlog add -type slice -initiative users -feature users-broken -slice S1
rechazado: feature.json no cumple el schema feature: product/work/initiatives/users/features/users-broken/feature.json: no cumple feature.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/feature.schema.json#'
- at '': missing property 'integration_tests'
- at '/slices': validation failed
  - at '/slices': minItems: got 0, want 1
  - at '/slices': no items match contains schema
código de salida: 1
```

Los demás rechazos están en [Arrancar o pausar](start-and-pause.md) y [Cerrar fila](close.md).

## Síntesis

```mermaid
flowchart TD
  Q{¿La fila puede avanzar?} -->|es la siguiente y nada está en curso| E([Entra en curso])
  Q -->|espera a una feature sin certificar| S([Se salta])
  Q -->|otra fila está en curso| R([Rechazada con código 1])
```

El agente nunca decide el orden: pide `aquas backlog next` y el código responde. Una consecuencia directa: dos sesiones que consultan el mismo backlog reciben la misma fila.

## Cómo se construyó

- **Definiciones y backlog en JSON validado** ([ADR 0014](../adr/0014-definitions-and-backlog-in-validated-json.md)): `initiative`, `feature` y `backlog` son schemas; el backlog guarda las filas abiertas y las cerradas pasan a `backlog-archive.json`, para que el contexto no crezca con historia.
- **Un solo ítem en curso y el [inbox](../../GLOSSARY.md)** ([ADR 0012](../adr/0012-backlog-one-item-in-progress.md)): reemplazó el estado de espera que antes tenía el [turno](../../GLOSSARY.md).
- **El orden lo calcula el código** ([ADR 0015](../adr/0015-backlog-order-enforced-by-aquas-backlog.md)): un schema no ordena ni recorre dependencias.
- **Certificación con regresión** ([ADR 0016](../adr/0016-certification-reruns-dependents.md)): el slice de certificación incluye las pruebas de las features dependientes ya certificadas.
- **Partición en [Initiative](../../GLOSSARY.md), Feature y Slice**, donde un [bug](../../GLOSSARY.md) apunta a su slice ([ADR 0011](../adr/0011-add-initiative-feature-slice-bug.md)), **un `need` por slice** ([ADR 0013](../adr/0013-slice-travels-as-need.md)) y **roles por nivel** ([ADR 0017](../adr/0017-roles-per-level.md)): el marco en que se usa el backlog.
- **Implementación:** turno `20261130-115446` (slice S5 de turn-gate), sin commit al escribir esta página.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos de datos** (relativos a `-root`, por defecto `.`)

| Archivo | Contenido |
|---|---|
| `product/work/backlog.json` | Filas abiertas: `pending`, `in_progress` y `paused`. Ausente equivale a vacío. |
| `product/work/backlog-archive.json` | Filas cerradas: `done` y `cancelled`. |
| `product/work/initiatives/<initiative-id>/features/<feature-id>/feature.json` | Definición de la feature; su id es el nombre de la carpeta. |

**Código**
- `tools/cmd/aquas/main.go`: lee las opciones y llama al paquete; sale con 0 si todo bien, 1 si el código rechazó la operación y 2 ante otro error.
- `tools/internal/backlog/backlog.go`: el núcleo en memoria, sin disco: orden, transiciones, fechas y la regla de certificación.
- `tools/internal/backlog/io.go`: lee y escribe los dos archivos, valida contra el schema `backlog` antes de escribir y guarda con archivo temporal y `Rename`.

**Schemas** (en `.aquas-governance/config/contracts/`)
- `backlog.schema.json` vale para los dos archivos de filas: una fila por línea con `id`, `type`, `initiative`, `feature`, `slice`, `turn`, `status`, `created_at`, `updated_at` y `path`, y `priority` solo en `backlog.json`; tipo `bug`, `inbox` o `slice` (no existe `certification`); `created_at` y `updated_at` en UTC con `Z`; `path` según el tipo (`inbox`, el `raw.json` de su turno; `bug`, el `turn.json`; `slice`, su `feature.json`); un `inbox` lleva `initiative`, `feature` y `slice` vacíos y su `turn`; un `bug` lleva su `turn`; `paused` está prohibido en `inbox` y `bug`; a lo sumo una fila `in_progress`. Solo `aquas backlog` escribe esos campos; `priority` es la posición de la línea, desde 1.
- `feature.schema.json`: `goal`, `design`, `depends_on`, `integration_tests` (al menos una) y `slices` (al menos uno, cada uno con criterios y pruebas; al menos uno con `certification: true`).
- `initiative.schema.json`: `goal` y `capability`, la página de esta capacidad en `docs/`.

**Comandos**

```text
aquas backlog add [-root carpeta] -type <bug|slice> -initiative id -feature id -slice id [-turn id]
aquas backlog add [-root carpeta] -type inbox -turn id
aquas backlog next [-root carpeta]
aquas backlog start [-root carpeta] <id>
aquas backlog pause [-root carpeta] <id>
aquas backlog cancel [-root carpeta] <id>
aquas backlog done [-root carpeta] <id>
```

**Recorrido completo**

```mermaid
flowchart TD
  S([Fila nueva]) --> A[Agregar fila]
  A --> B[Elegir siguiente]
  B --> C[Arrancar o pausar]
  C --> D[Cerrar fila]
  D --> F([Archivada])
```

- [Agregar fila](add.md): `add`.
- [Elegir siguiente](next.md): `next`.
- [Arrancar o pausar](start-and-pause.md): `start` y `pause`.
- [Cerrar fila](close.md): `done` y `cancel`, que solo archivan.

</details>

**Siguiente:** [Agregar fila](add.md). Lo primero que hace el comando con una fila nueva.
