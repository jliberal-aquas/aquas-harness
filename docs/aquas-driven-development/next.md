---
sources:
  - tools/internal/backlog/backlog.go
verified: e362015
---

# Elegir siguiente

> **En una frase.** `aquas backlog next` ordena las filas `pending` y `paused` por tipo y luego por su posición en el archivo, descarta las que esperan y devuelve la primera tal como está en el archivo, con su `path`, sin escribir nada. Esperan un [slice](../../GLOSSARY.md) o un [bug](../../GLOSSARY.md) cuya [feature](../../GLOSSARY.md) depende de otra sin certificar, y un slice de certificación mientras otra fila de su feature siga abierta.

## Estás aquí

Segunda de cuatro etapas del [Backlog de AQUAS Driven Development](README.md):

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
  style B fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Agregar fila](add.md): escribe la fila nueva si su feature existe y es válida.
- [Elegir siguiente](#elegir-siguiente): esta página.
- [Arrancar o pausar](start-and-pause.md): deja una sola fila en curso y pausa solo lo que se puede retomar.
- [Cerrar fila](close.md): archiva la fila; no crea filas.

## Lo que ya sabes

En [Agregar fila](add.md) entraron al [backlog](../../GLOSSARY.md) cuatro [slices](../../GLOSSARY.md) del [caso conductor](driving-case.md): `S1` y `S2` de `users-write` (filas 1 y 2) y, después, `S1` y `S2` de `users-read` (filas 3 y 4). En cada feature, `S2` es su [certification](../../GLOSSARY.md). La [feature](../../GLOSSARY.md) `users-write` depende de `users-read`. Esta página muestra cuál devuelve `next` y por qué.

## Entrada

```mermaid
flowchart LR
  subgraph F["Features"]
    direction TB
    f1[/"users-write depende de users-read"/] ~~~ f2[/"ninguna certificada"/]
  end
  subgraph B["backlog.json"]
    direction TB
    b1[/"filas 1 y 2: slices S1 y S2 de users-write, pending"/] ~~~ b2[/"filas 3 y 4: slices S1 y S2 de users-read, pending"/]
  end
  F ~~~ B
```

## Resultado

Un bloque por consulta. Los dos primeros ocurren con las mismas cuatro filas; el tercero, después de cerrar la certificación de `users-read`:

```mermaid
flowchart TD
  subgraph K1["Salto por dependencia"]
    direction LR
    a1[/"fila 3: users-read, sin dependencias"/] == gana ==> c1[/"next devuelve la fila 3"/]
    b1[/"filas 1 y 2: van primero, esperan a users-read"/] -. se saltan .-> c1
  end
  subgraph K2["Una fila en pausa sigue en su lugar"]
    direction LR
    a2[/"fila 3 paused, filas 1 y 2 bloqueadas"/] --> b2[/"next devuelve la fila 3, status paused"/]
  end
  subgraph K3["Dependencia certificada"]
    direction LR
    a3[/"users-read certificada"/] --> b3[/"next devuelve la fila 1, S1 de users-write"/]
  end
  K1 ~~~ K2 ~~~ K3
  style c1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

En el primer caso las filas 1 y 2 van primero en las líneas, pero `users-write` espera a `users-read`, que aún no está certificada; `next` devuelve la fila 3. En el segundo, la fila 3 está en pausa y sigue compitiendo: una pausa no la saca del orden. En el tercero, `users-read` ya está certificada (su slice `S2` de certificación está archivado como `done` y no le quedan filas abiertas) y la fila 1 queda libre. Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión:

```text
> aquas backlog next
{
  "id": 3,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S1",
  "turn": "",
  "status": "pending",
  "created_at": "2026-11-30T12:37:51Z",
  "updated_at": "2026-11-30T12:37:51Z",
  "priority": 3,
  "path": "product/work/initiatives/users/features/users-read/feature.json"
}
código de salida: 0

> aquas backlog next
{
  "id": 3,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S1",
  "turn": "",
  "status": "paused",
  "created_at": "2026-11-30T12:37:51Z",
  "updated_at": "2026-11-30T12:37:52Z",
  "priority": 3,
  "path": "product/work/initiatives/users/features/users-read/feature.json"
}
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
  "created_at": "2026-11-30T12:37:51Z",
  "updated_at": "2026-11-30T12:37:51Z",
  "priority": 1,
  "path": "product/work/initiatives/users/features/users-write/feature.json"
}
código de salida: 0
```

La segunda salida es la consulta con la fila 3 en pausa; la tercera, la del tercer caso, con `users-read` certificada. Cada fila trae `created_at`, `updated_at`, `priority` y `path` tal como están en el archivo: `next` imprime la fila y no deduce nada. El `path` lo calculó `add` (para un slice, su `feature.json`; para un [bug](../../GLOSSARY.md), el `turn.json` de su [turno](../../GLOSSARY.md); para un [inbox](../../GLOSSARY.md), su `raw.json`).

Un slice de certificación también se salta mientras otra fila de su feature siga abierta. Ejecución real aparte: el slice `S2` de `users-read` (su certificación) se agregó primero, como fila 1, y el `S1` después, como fila 2. La certificación va antes en las líneas, pero `next` devuelve la fila 2:

```text
> aquas backlog next
{
  "id": 2,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S1",
  "turn": "",
  "status": "pending",
  "created_at": "2026-11-30T12:40:09Z",
  "updated_at": "2026-11-30T12:40:09Z",
  "priority": 2,
  "path": "product/work/initiatives/users/features/users-read/feature.json"
}
código de salida: 0
```

## El orden del siguiente ítem

Recién aquí el nombre: el **orden del siguiente ítem** compara las filas por tipo (`bug`, `inbox`, `slice`) y, dentro de un tipo, por la posición de la línea en `backlog.json`: el orden de las líneas es la prioridad. Las filas `pending` y `paused` compiten por igual. Se diseñó así para que un [bug](../../GLOSSARY.md) o una necesidad guardada se atienda antes que el trabajo nuevo, y para que dos consultas sobre el mismo backlog den siempre la misma fila.

```mermaid
flowchart TD
  P{¿Hay filas pending o paused?} -->|no| N([ninguna fila disponible])
  P -->|sí| O[Ordenar por tipo y posición de la línea]
  O --> B{¿La primera espera a una feature sin certificar?}
  B -->|sí| S[Pasar a la siguiente]
  S --> B
  B -->|no| R([Devolver esa fila])
```

- [Ordenar por tipo y posición de la línea](#el-orden-del-siguiente-ítem): `compare`.
- [Pasar a la siguiente](#el-orden-del-siguiente-ítem): `blocked` y `certified`.

Una feature está certificada cuando el último de sus slices de certificación (`certification: true` en su `feature.json`) está archivado como `done` y no queda ninguna fila abierta de esa feature; si le entra un segundo slice de certificación pendiente, deja de contar como certificada. Solo cuentan las dependencias directas de `depends_on`.

## Cuándo se detiene

`next` rechaza con código 1 en dos casos: un `slice` o un `bug` cuya feature no tiene `feature.json`, y un backlog que no cumple su schema, por ejemplo tras editarlo a mano. Si no hay fila disponible responde `ninguna fila disponible` con código 0, porque no es un error.

## Síntesis

```mermaid
flowchart TD
  Q{¿Hay una fila pending o paused sin dependencias pendientes?} -->|sí| R([La primera en orden])
  Q -->|no| N([ninguna fila disponible])
```

`next` solo lee: no cambia el estado de ninguna fila. Una consecuencia directa: se puede consultar las veces que haga falta sin alterar el backlog.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones en `tools/internal/backlog/backlog.go`**
- `compare`: ordena solo por tipo; el rango es `bug` 0, `inbox` 1, `slice` 2. La posición de la línea la conserva `slices.SortStableFunc`.
- `certified`: verdadero si el último slice de certificación de la feature (que `load` guarda de su `feature.json`) está `done` en el archivo y `open` no tiene ninguna fila de ella.
- `blocked`: solo para `slice` y `bug`. Devuelve `ErrUnknownFeature` si la feature no tiene `feature.json`; una dependencia que no existe cuenta como no certificada; un slice de certificación espera mientras otra fila de su feature siga abierta.
- `next`: toma las filas `pending` y `paused` (la `in_progress` no compite), las ordena con `slices.SortStableFunc` sobre una copia y devuelve la primera no bloqueada.

La función `Next` de `io.go` abre la raíz, carga el estado y devuelve lo que devuelve `next`; no guarda.

**Recorrido completo**

```mermaid
flowchart TD
  S([next]) --> L[Cargar el backlog]
  L --> F[Filtrar las filas pending y paused]
  F --> O[Ordenar]
  O --> B[Saltar las bloqueadas]
  B --> R([Fila o ninguna])
```

- [Cargar el backlog](README.md): lee los dos archivos y descubre las features.
- [Filtrar las filas pending y paused](#el-orden-del-siguiente-ítem): descarta `in_progress`.
- [Ordenar](#el-orden-del-siguiente-ítem): `compare`.
- [Saltar las bloqueadas](#el-orden-del-siguiente-ítem): `blocked` y `certified`.

</details>

**Siguiente:** [Arrancar o pausar](start-and-pause.md). Recibe la fila que `next` devolvió.
