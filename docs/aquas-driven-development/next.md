---
sources:
  - tools/internal/backlog/backlog.go
verified: cfae101
---

# Elegir siguiente

> **En una frase.** `aquas backlog next` ordena las filas `pending` y `paused` por tipo y luego por su posición en el archivo, descarta las que esperan a una [feature](../../GLOSSARY.md) sin certificar y devuelve la primera con sus rutas deducidas, sin escribir nada.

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
- [Cerrar fila](close.md): archiva la fila y crea la fila de [certification](../../GLOSSARY.md).

## Lo que ya sabes

En [Agregar fila](add.md) entraron al [backlog](../../GLOSSARY.md) dos [slices](../../GLOSSARY.md) del [caso conductor](driving-case.md): la fila 1 de `users-write` y, después, la fila 2 de `users-read`. La [feature](../../GLOSSARY.md) `users-write` depende de `users-read`. Esta página muestra cuál de las dos devuelve `next` y por qué.

## Entrada

```mermaid
flowchart LR
  subgraph F["Features"]
    direction TB
    f1[/"users-write depende de users-read"/] ~~~ f2[/"ninguna certificada"/]
  end
  subgraph B["backlog.json"]
    direction TB
    b1[/"fila 1: slice users-write, pending"/] ~~~ b2[/"fila 2: slice users-read, pending"/]
  end
  F ~~~ B
```

## Resultado

Un bloque por consulta. Las tres primeras ocurren con las mismas dos filas; la última, después de cerrar la certification de `users-read`:

```mermaid
flowchart TD
  subgraph K1["Salto por dependencia"]
    direction LR
    a1[/"fila 2: users-read, sin dependencias"/] == gana ==> c1[/"next devuelve la fila 2"/]
    b1[/"fila 1: va primero, espera a users-read"/] -. se salta .-> c1
  end
  subgraph K2["Una fila en pausa sigue en su lugar"]
    direction LR
    a2[/"fila 2 paused, fila 1 bloqueada"/] --> b2[/"next devuelve la fila 2, status paused"/]
  end
  subgraph K3["Dependencia certificada"]
    direction LR
    a3[/"users-read certificada"/] --> b3[/"next devuelve la fila 1"/]
  end
  K1 ~~~ K2 ~~~ K3
  style c1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

En el primer caso la fila 1 va primero en las líneas, pero `users-write` espera a `users-read`, que aún no tiene una certification terminada; `next` devuelve la fila 2. En el segundo, la fila 2 está en pausa y sigue compitiendo: una pausa no la saca del orden. En el tercero, la certification de `users-read` ya está archivada como `done` y la fila 1 queda libre. Ejecución real del 2026-11-29, commit base `3fe3038` más los cambios sin commit de esta sesión:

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
  "paths": [
    "product/work/initiatives/users/features/users-read/feature.json"
  ]
}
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
```

La segunda salida es la consulta con la fila 2 en pausa. La consulta del tercer caso, ya con la certification terminada, devolvió la fila 1 con `"feature": "users-write"`. `paths` no está en el archivo: `next` lo deduce de la fila (para un slice, su `feature.json`; para un [bug](../../GLOSSARY.md), también el `turn.json` de su [turno](../../GLOSSARY.md); para un [inbox](../../GLOSSARY.md), su `turn.json`).

## El orden del siguiente ítem

Recién aquí el nombre: el **orden del siguiente ítem** compara las filas por tipo (`bug`, `inbox`, `certification`, `slice`) y, dentro de un tipo, por la posición de la línea en `backlog.json`: el orden de las líneas es la prioridad. Las filas `pending` y `paused` compiten por igual. Se diseñó así para que un [bug](../../GLOSSARY.md) o una necesidad guardada se atienda antes que el trabajo nuevo, y para que dos consultas sobre el mismo backlog den siempre la misma fila.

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

Una feature está certificada cuando su `certification` está archivada como `done` y no queda ninguna fila abierta de esa feature. Solo cuentan las dependencias directas de `depends_on`.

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
- `compare`: ordena solo por tipo; el rango es `bug` 0, `inbox` 1, `certification` 2, `slice` 3. La posición de la línea la conserva `slices.SortStableFunc`.
- `paths`: deduce las rutas de la fila (inbox, su `turn.json`; slice, su `feature.json`; bug, ambos; certification, `certificationPaths`).
- `certified`: verdadero si el archivo tiene una `certification` `done` de esa feature y `open` no tiene ninguna fila de ella.
- `blocked`: solo para `slice` y `bug`. Devuelve `ErrUnknownFeature` si la feature no tiene `feature.json`; una dependencia que no existe cuenta como no certificada.
- `next`: toma las filas `pending` y `paused` (la `in_progress` no compite), las ordena con `slices.SortStableFunc` sobre una copia y devuelve la primera no bloqueada.

La función `Next` de `io.go` abre la raíz, carga el estado, llama a `next` y agrega `paths` a la fila; no guarda.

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
