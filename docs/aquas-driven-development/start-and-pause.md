---
sources:
  - tools/internal/backlog/backlog.go
verified: a697795
---

# Arrancar o pausar

> **En una frase.** `aquas backlog start` pone una fila en curso solo si no hay otra y si es la que toca, y `aquas backlog pause` la deja en pausa con un motivo y libera el lugar.

## Estás aquí

Tercera de cuatro etapas del [Backlog de AQUAS Driven Development](README.md):

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
  style C fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Agregar fila](add.md): escribe la fila nueva si su [feature](../../GLOSSARY.md) existe y es válida.
- [Elegir siguiente](next.md): ordena las filas pendientes y salta las que esperan a otra feature.
- [Arrancar o pausar](#arrancar-o-pausar): esta página.
- [Cerrar fila](close.md): archiva la fila y crea la fila de [certification](../../GLOSSARY.md).

## Lo que ya sabes

En [Elegir siguiente](next.md), `next` devolvió la fila 1, el [slice](../../GLOSSARY.md) de `users-read`, porque la fila 2 esperaba a una [feature](../../GLOSSARY.md) sin certificar. Esta página sigue el [caso conductor](driving-case.md): la fila 1 se pone en curso, la fila 2 intenta arrancar sin permiso y la fila 1 se pausa y se reanuda.

## Entrada

```mermaid
flowchart TD
  c1[/"start 1"/] ~~~ c2[/"start 2, con la fila 1 en curso"/] ~~~ c3[/"pause 1, sin motivo"/] ~~~ c4[/"pause 1, motivo: esperando datos de prueba"/] ~~~ c5[/"start 1, con la fila en pausa"/]
```

## Resultado

Un bloque por comando. Cada uno parte del estado que dejó el anterior:

```mermaid
flowchart TD
  subgraph K1["Lugar libre y fila que toca"]
    direction LR
    a1[/"start 1"/] --> b1[/"fila 1 en curso"/]
  end
  subgraph K2["Ya hay un ítem en curso"]
    direction LR
    a2[/"start 2"/] --> b2[/"rechazado, código 1"/]
  end
  subgraph K3["Pausa sin motivo"]
    direction LR
    a3[/"pause 1"/] --> b3[/"rechazado, código 1"/]
  end
  subgraph K4["Pausa con motivo"]
    direction LR
    a4[/"pause -reason 1"/] --> b4[/"fila 1 en pausa, lugar libre"/]
  end
  subgraph K5["Reanudar"]
    direction LR
    a5[/"start 1"/] --> b5[/"fila 1 en curso otra vez"/]
  end
  K1 ~~~ K2 ~~~ K3 ~~~ K4 ~~~ K5
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
  style b4 fill:#ffd54f,color:#000
  style b5 fill:#ffd54f,color:#000
```

Con la fila 1 en curso, `start 2` no puede arrancar. Pausar libera el lugar y guarda el motivo en `pause_reason`. Ejecución real del 2026-11-29, commit base `c3a7062` más los cambios sin commit de esta sesión (el motivo se pasó entre comillas; la línea repetida lo muestra sin ellas):

```text
> aquas backlog start 1
fila 1 en curso
código de salida: 0

> aquas backlog start 2
rechazado: ya hay un ítem en curso: fila 2 (en curso: 1)
código de salida: 1

> aquas backlog pause 1
rechazado: pausar exige un motivo
código de salida: 1

> aquas backlog pause -reason esperando datos de prueba 1
fila 1 en pausa: esperando datos de prueba
código de salida: 0

> aquas backlog next
ninguna fila disponible
código de salida: 0

> aquas backlog start 1
fila 1 en curso
código de salida: 0
```

El `next` intermedio muestra que una fila en pausa no compite con las demás: la fila 2 sigue bloqueada y la fila 1 no está `pending`.

## Un solo ítem en curso

Recién aquí el nombre: el **ítem en curso** es la única fila con `status: in_progress`. Se diseñó así para que nada se ejecute a medias: una pausa con motivo es la única forma de dejar un ítem sin terminar y de empezar otro.

```mermaid
flowchart TD
  S{¿Hay una fila en curso?} -->|sí| R1([Rechazada: ya hay un ítem en curso])
  S -->|no| P{¿La fila está en pausa?}
  P -->|sí| OK([En curso, sin mirar el orden])
  P -->|no| N{¿Es la que devuelve next?}
  N -->|sí| OK2([En curso])
  N -->|no| R2([Rechazada: no es el siguiente])
```

Reanudar una fila en pausa no mira el orden porque esa fila ya había sido la siguiente una vez. Una fila `pending` sí debe ser exactamente la que devuelve [Elegir siguiente](next.md).

## Cuándo se detiene

`start` rechaza con código 1 cuando hay otra fila en curso, cuando la fila `pending` no es la siguiente y cuando el id no está entre las filas abiertas. `pause` rechaza con código 1 cuando no hay motivo (vacío o solo espacios), cuando la fila no está en curso y cuando el id no existe. Los dos rechazos de arriba (`start 2` y `pause` sin motivo) son ejecuciones reales; los demás rechazos salen de las reglas de `backlog.go`.

## Síntesis

```mermaid
flowchart TD
  Q{¿Se puede arrancar la fila?} -->|lugar libre y es la que toca, o está en pausa| E([En curso])
  Q -->|no| R([Código 1, sin cambios])
```

El lugar en curso es único y solo se libera con `pause`, `done` o `cancel`. Una consecuencia directa: una fila que lleva días en pausa muestra su motivo en `backlog.json`.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones en `tools/internal/backlog/backlog.go`**
- `start`: `ErrNotFound` si el id no está en `open`; `ErrBusy` si hay una fila en curso; si la fila es `pending`, `ErrOutOfOrder` cuando `next` no la devuelve. Efecto: `status = in_progress` y `PauseReason` vacío.
- `pause`: `ErrNoReason` si el motivo recortado queda vacío; `ErrNotFound`; `ErrNotInProgress`. Efecto: `status = paused` y `PauseReason = motivo`.
- `inProgress` y `find`: ayudantes que buscan la fila en curso y la posición de un id.

El schema `backlog` repite dos reglas por si alguien edita el archivo a mano: una fila `paused` exige `pause_reason`, y no puede haber dos filas `in_progress`.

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
