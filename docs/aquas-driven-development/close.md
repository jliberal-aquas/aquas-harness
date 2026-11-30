---
sources:
  - tools/internal/backlog/backlog.go
verified: a697795
---

# Cerrar fila

> **En una frase.** `aquas backlog done` y `aquas backlog cancel` mueven una fila de `backlog.json` a `backlog-archive.json`, y ambos agregan la fila de [certification](../../GLOSSARY.md) cuando la fila cerrada era el último [slice](../../GLOSSARY.md) o [bug](../../GLOSSARY.md) abierto de su [feature](../../GLOSSARY.md) y la feature ya tiene uno terminado.

## Estás aquí

Cuarta de cuatro etapas del [Backlog de AQUAS Driven Development](README.md):

```mermaid
flowchart LR
  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]
  style D fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Agregar fila](add.md): escribe la fila nueva si su feature existe y es válida.
- [Elegir siguiente](next.md): toma la primera fila pendiente o pausada y salta las que esperan a otra feature.
- [Arrancar o pausar](start-and-pause.md): deja una sola fila en curso y pausa solo lo que se puede retomar.
- [Cerrar fila](#cerrar-fila): esta página.

## Lo que ya sabes

En [Arrancar o pausar](start-and-pause.md), la fila 2 volvió a estar en curso. Es el único [slice](../../GLOSSARY.md) de la [feature](../../GLOSSARY.md) `users-read` en el [caso conductor](driving-case.md). Esta página muestra qué pasa al cerrarlo, al cerrar la fila que nace de ese cierre, al corregir después un bug en esa feature y al cancelar otro bug.

## Entrada

El estado del [backlog](../../GLOSSARY.md) en cada cierre del caso conductor:

```mermaid
flowchart TD
  e1[/"fila 2: slice users-read, en curso<br/>ninguna otra fila de users-read"/] ~~~ e2[/"fila 1: slice users-write, en curso<br/>users-read ya certificada"/] ~~~ e3[/"fila 5: bug users-read, en curso<br/>users-read y users-write certificadas"/] ~~~ e4[/"fila 7: bug users-read, pending"/]
```

## Resultado

Un bloque por cierre:

```mermaid
flowchart TD
  subgraph K1["Último slice de la feature"]
    direction LR
    a1[/"done 2"/] --> b1[/"fila 3: certification de users-read<br/>al final, paths: solo users-read"/]
  end
  subgraph K2["Certification no genera otra"]
    direction LR
    a2[/"done de la certification"/] --> b2[/"archivada, sin fila nueva"/]
  end
  subgraph K3["Bug en una feature certificada"]
    direction LR
    a3[/"done 5"/] --> b3[/"fila 6: certification de users-read<br/>al final, paths: users-read y users-write"/]
  end
  subgraph K4["Cancelar"]
    direction LR
    a4[/"cancel 7"/] --> b4[/"archivada como cancelled, sin certification"/]
  end
  K1 ~~~ K2 ~~~ K3 ~~~ K4
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
  style b4 fill:#ffd54f,color:#000
```

En el primer cierre, `users-write` aún no estaba certificada, por eso la certification de `users-read` lista solo su propio `feature.json`. En el tercero, `users-write` ya estaba certificada y depende de `users-read`; por eso la nueva certification también corre su regresión. La certification no guarda sus `paths`: `next` los deduce al devolverla. Ejecución real del 2026-11-29, commit base `3fe3038` más los cambios sin commit de esta sesión. Las filas 1 y 4 se cerraron en pasos intermedios que se omiten aquí:

```text
> aquas backlog done 2
fila 2 terminada y archivada
fila 3 agregada (certification de users-read)
código de salida: 0

> aquas backlog done 3
fila 3 terminada y archivada
código de salida: 0

> aquas backlog done 5
fila 5 terminada y archivada
fila 6 agregada (certification de users-read)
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
```

## La certification que crea el cierre

Recién aquí el nombre: la **certification automática** es la fila que el código agrega al cerrar el último slice o bug abierto de una feature. Se diseñó así para que ninguna feature quede «terminada» sin que alguien corra sus pruebas integrales, y para que un bug en una feature ya certificada obligue a certificarla de nuevo junto con las que dependen de ella.

```mermaid
flowchart TD
  Q{¿La fila cerrada era slice o bug?} -->|no| N([Solo se archiva])
  Q -->|sí| O{¿Queda otra fila abierta de esa feature?}
  O -->|sí| N
  O -->|no| C([Se agrega la certification con sus paths])
```

Los `paths` de la certification son el `feature.json` de la feature y el de cada feature dependiente, directa o indirecta, que ya esté certificada. Quien certifica corre las pruebas integrales de todas esas rutas.

## Cuándo se detiene

`done` rechaza con código 1 si la fila no está en curso o si el id no está entre las filas abiertas. `cancel` rechaza con código 1 si el id no está entre las filas abiertas. Cancelar un slice o bug crea la certification solo si era el último abierto de su feature y la feature ya tiene un slice o bug en `done`; cancelar una certification o un [inbox](../../GLOSSARY.md) nunca la crea. Una certification no se pide a mano: `add -type certification` termina con código 1 (salida real en [Agregar fila](add.md)).

## Síntesis

```mermaid
flowchart TD
  Q{¿Cómo se cierra la fila?} -->|done de slice o bug, último de su feature| C([Archivada y con certification])
  Q -->|done en otro caso| A([Archivada])
  Q -->|cancel de slice o bug, último de su feature con uno done| C
  Q -->|cancel en otro caso| X([Archivada como cancelled])
```

Una fila cerrada sale de `backlog.json` y nunca vuelve; la historia vive en `backlog-archive.json`. Una consecuencia directa: el backlog que se carga en contexto contiene solo trabajo por hacer.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones en `tools/internal/backlog/backlog.go`**
- `done`: `errNotFound` o `errNotInProgress` si no aplica; archiva con `archiveRow` y `status = done`, y llama a `certifyIfLast`.
- `cancel`: `errNotFound` si no aplica; archiva cualquier fila abierta con `status = cancelled` y llama a `certifyIfLast`; devuelve la certification que creó, si la hubo.
- `certifyIfLast`: si la fila archivada es `slice` o `bug`, `open` no tiene ninguna fila de esa feature (ni slice, ni bug, ni certification pendiente) y `archive` trae un slice o bug de esa feature en `done`, agrega al final de `open` la certification con `status = pending`; sus rutas las deduce `paths` con `certificationPaths`.
- `archiveRow`: quita la fila de `open`, le pone el estado final y la agrega al final de `archive`.
- `dependents`: recorrido en anchura sobre el grafo inverso de `depends_on`, con conjunto de visitados que protege de ciclos.
- `certificationPaths`: el `feature.json` de la feature más el de cada dependiente para el que `certified` es verdadero.

**Recorrido completo**

```mermaid
flowchart TD
  S([done]) --> L[Cargar el backlog]
  L --> A[Archivar la fila como done]
  A --> Q{¿Último slice o bug de la feature?}
  Q -->|no| G([Guardar])
  Q -->|sí| P[Calcular los paths de la certification]
  P --> C[Agregar la certification]
  C --> G
```

- [Cargar el backlog](README.md): lee los dos archivos y descubre las features.
- [Archivar la fila como done](#la-certification-que-crea-el-cierre): `archiveRow`.
- [Calcular los paths de la certification](#la-certification-que-crea-el-cierre): `dependents` y `certificationPaths`, que usa `paths` al devolver la fila.
- [Agregar la certification](#la-certification-que-crea-el-cierre): `done`.

</details>

**Siguiente:** [Backlog de AQUAS Driven Development](README.md). Vuelve a la vista completa.
