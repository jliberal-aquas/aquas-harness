---
sources:
  - tools/internal/backlog/backlog.go
verified: eeb6d0e
---

# Arrancar o pausar

> **En una frase.** `aquas backlog start` pone en curso solo la fila que devuelve `next` y solo si no hay otra en curso, y `aquas backlog pause` deja en pausa un [slice](../../GLOSSARY.md) (también el de [certification](../../GLOSSARY.md)) y libera el lugar. Un [inbox](../../GLOSSARY.md) o un [bug](../../GLOSSARY.md) no se pausa. Ambos cambian `updated_at` solo de la fila que nombran.

## Estás aquí

Tercera de cuatro etapas del [Backlog de AQUAS Driven Development](README.md):

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
  style C fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Agregar fila](add.md): escribe la fila nueva si su [feature](../../GLOSSARY.md) existe y es válida.
- [Elegir siguiente](next.md): toma la primera fila pendiente o pausada y salta las que esperan a otra feature.
- [Arrancar o pausar](#arrancar-o-pausar): esta página.
- [Cerrar fila](close.md): archiva la fila; no crea filas.

## Lo que ya sabes

En [Elegir siguiente](next.md), `next` devolvió la fila 3, el primer [slice](../../GLOSSARY.md) de `users-read`, porque las filas 1 y 2 esperaban a una [feature](../../GLOSSARY.md) sin certificar. Esta página sigue el [caso conductor](driving-case.md): la fila 1 intenta arrancar fuera de orden, la fila 3 se pone en curso, la fila 1 intenta arrancar con otra en curso y la fila 3 se pausa y se reanuda. Más adelante, un bug en curso intenta pausarse.

## Entrada

```mermaid
flowchart TD
  c0[/"start 1, que no es la siguiente"/] ~~~ c1[/"start 3"/] ~~~ c2[/"start 1, con la fila 3 en curso"/] ~~~ c4[/"pause 3"/] ~~~ c5[/"start 3, con la fila en pausa"/] ~~~ c3[/"pause de un bug en curso"/]
```

## Resultado

Un bloque por comando. Cada uno parte del estado que dejó el anterior:

```mermaid
flowchart TD
  subgraph K0["No es la siguiente"]
    direction LR
    a0[/"start 1"/] --> b0[/"rechazado, código 1"/]
  end
  subgraph K1["Lugar libre y fila que toca"]
    direction LR
    a1[/"start 3"/] --> b1[/"fila 3 en curso"/]
  end
  subgraph K2["Ya hay un ítem en curso"]
    direction LR
    a2[/"start 1"/] --> b2[/"rechazado, código 1"/]
  end
  subgraph K4["Pausa de un slice"]
    direction LR
    a4[/"pause 3"/] --> b4[/"fila 3 en pausa, lugar libre"/]
  end
  subgraph K5["Reanudar"]
    direction LR
    a5[/"start 3"/] --> b5[/"fila 3 en curso otra vez"/]
  end
  subgraph K3["Pausa de un bug"]
    direction LR
    a3[/"pause 5"/] --> b3[/"rechazado, código 1"/]
  end
  K0 ~~~ K1 ~~~ K2 ~~~ K4 ~~~ K5 ~~~ K3
  style b0 fill:#ffd54f,color:#000
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
  style b4 fill:#ffd54f,color:#000
  style b5 fill:#ffd54f,color:#000
```

Solo arranca la fila que devuelve `next`, sea `pending` o `paused`; con otra fila en curso, ninguna arranca. Pausar libera el lugar, pero la fila pausada sigue en su posición del orden y `next` la vuelve a devolver cuando le toca. El motivo de una pausa no se guarda en el backlog: vive en el [turno](../../GLOSSARY.md). Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión (los ids son los del caso conductor, tal como salen en su tanda 1 y su tanda 2):

```text
> aquas backlog start 1
rechazado: no es el siguiente ítem del backlog: el siguiente es 3, no 1
código de salida: 1

> aquas backlog start 3
fila 3 en curso
código de salida: 0

> aquas backlog start 1
rechazado: ya hay un ítem en curso: fila 1 (en curso: 3)
código de salida: 1

> aquas backlog pause 3
fila 3 en pausa
código de salida: 0

> aquas backlog start 3
fila 3 en curso
código de salida: 0

> aquas backlog pause 5
rechazado: un inbox o un bug no se pausa: 5
código de salida: 1
```

Entre el `pause 3` y el segundo `start 3`, [Elegir siguiente](next.md) devolvió la fila 3 con `"status": "paused"` y su `updated_at` un segundo después de su `created_at`; el de las demás filas no cambió. Una fila en pausa sigue compitiendo. El `pause 5` se ejecutó más tarde, con el bug de la fila 5 en curso.

## Un solo ítem en curso

Recién aquí el nombre: el **ítem en curso** es la única fila con `status: in_progress`. Se diseñó así para que nada se ejecute a medias: una pausa es la única forma de dejar un slice sin terminar y de empezar otro; un inbox o un bug solo se cierran. Cuando la certificación de una feature falla, el human-gate agrega el bug del slice dueño del criterio roto y pausa la fila de certificación: sigue en su lugar del orden y `next` la devuelve de nuevo cuando el bug cierra.

```mermaid
flowchart TD
  S{¿Hay una fila en curso?} -->|sí| R1([Rechazada: ya hay un ítem en curso])
  S -->|no| N{¿Es la que devuelve next?}
  N -->|sí| OK([En curso])
  N -->|no| R2([Rechazada: no es el siguiente])
```

Reanudar una fila en pausa sigue la misma regla que arrancar una pendiente: debe ser exactamente la que devuelve [Elegir siguiente](next.md).

## Cuándo se detiene

`start` rechaza con código 1 cuando hay otra fila en curso, cuando la fila no es la siguiente y cuando el id no está entre las filas abiertas. `pause` rechaza con código 1 cuando la fila es un inbox o un bug, cuando no está en curso y cuando el id no existe. Los rechazos de arriba son ejecuciones reales; el de una fila que no está en curso sale de las reglas de `backlog.go`.

## Síntesis

```mermaid
flowchart TD
  Q{¿Se puede arrancar la fila?} -->|lugar libre y es la que devuelve next| E([En curso])
  Q -->|no| R([Código 1, sin cambios])
```

El lugar en curso es único y solo se libera con `pause`, `done` o `cancel`. Una consecuencia directa: una fila en pausa no se olvida, porque `next` la vuelve a devolver en su lugar del orden.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones en `tools/internal/backlog/backlog.go`**
- `start`: `errNotFound` si el id no está en `open`; `errBusy` si hay una fila en curso; `errOutOfOrder` cuando `next` no devuelve ese id. Efecto: `status = in_progress` y `updated_at` con el reloj de `state`.
- `pause`: `errNotFound`; `errNotPausable` si la fila es inbox o bug; `errNotInProgress`. Efecto: `status = paused` y `updated_at` nuevo.
- `inProgress` y `find`: ayudantes que buscan la fila en curso y la posición de un id.

El schema `backlog` repite dos reglas por si alguien edita el archivo a mano: una fila `inbox` o `bug` no puede estar `paused`, y no puede haber dos filas `in_progress`.

**Recorrido completo**

```mermaid
flowchart TD
  S([start o pause]) --> L[Cargar el backlog]
  L --> R[Aplicar la regla]
  R --> V[Validar y guardar]
  V --> F([Fila en curso o en pausa])
```

- [Cargar el backlog](README.md): lee los dos archivos y descubre las features.
- [Aplicar la regla](#un-solo-ítem-en-curso): `start` o `pause`.
- [Validar y guardar](add.md#la-validación-antes-de-escribir): `save` valida contra el schema `backlog` y escribe.

</details>

**Siguiente:** [Cerrar fila](close.md). Recibe la fila en curso y la archiva.
