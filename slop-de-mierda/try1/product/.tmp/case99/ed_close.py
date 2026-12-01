import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
p = 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/docs/aquas-driven-development/close.md'
s = open(p, encoding='utf-8', newline='').read()
a = s.index("## Lo que ya sabes")
b = s.index("<details>")
new = '''## Lo que ya sabes

En [Arrancar o pausar](start-and-pause.md), la fila 3 volvió a estar en curso. Es el primer [slice](../../GLOSSARY.md) de la [feature](../../GLOSSARY.md) `users-read` en el [caso conductor](driving-case.md); su segundo slice, la fila 4, es su [certificación](../../GLOSSARY.md). Esta página muestra qué pasa al cerrar cada uno, al cerrar un bug que llega después de certificada la feature y al cancelar otro bug.

## Entrada

El estado del [backlog](../../GLOSSARY.md) en cada cierre del caso conductor:

```mermaid
flowchart TD
  e1[/"fila 3: slice S1 de users-read, en curso<br/>fila 4: su certificación, pending"/] ~~~ e2[/"fila 4: certificación de users-read, en curso<br/>ninguna otra fila de users-read"/] ~~~ e3[/"fila 5: bug users-read, en curso<br/>fila 6: nuevo slice de certificación S3, pending"/] ~~~ e4[/"fila 7: bug users-read, pending"/]
```

## Resultado

Un bloque por cierre:

```mermaid
flowchart TD
  subgraph K1["Cierre de un slice"]
    direction LR
    a1[/"done 3"/] --> b1[/"archivada, sin fila nueva"/]
  end
  subgraph K2["Cierre de la certificación"]
    direction LR
    a2[/"done 4"/] --> b2[/"archivada: users-read queda certificada"/]
  end
  subgraph K3["Bug en una feature certificada"]
    direction LR
    a3[/"done 5"/] --> b3[/"archivada, sin fila nueva<br/>la fila 6 ya esperaba detrás del bug"/]
  end
  subgraph K4["Cancelar"]
    direction LR
    a4[/"cancel 7"/] --> b4[/"archivada como cancelled, sin fila nueva"/]
  end
  K1 ~~~ K2 ~~~ K3 ~~~ K4
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
  style b4 fill:#ffd54f,color:#000
```

Ningún cierre crea filas. En el segundo, `users-read` queda certificada porque su último slice de certificación está `done` y no le quedan filas abiertas; eso libera a `users-write`. En el tercero, cuando llegó el bug (fila 5), el human-gate agregó a `feature.json` de `users-read` un slice nuevo de certificación `S3` y su fila 6 detrás del bug: mientras la fila 6 siga abierta, `users-read` no cuenta como certificada. Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión. Los sellos que exige `done` se escribieron con el sha256 del `result.json` de prueba de cada need, que es lo que escribe el chequeo de cierre; las filas 1 y 2 se cerraron en pasos intermedios que se omiten aquí:

```text
> aquas backlog done 3
fila 3 terminada y archivada
código de salida: 0

> aquas backlog done 4
fila 4 terminada y archivada
código de salida: 0

> aquas backlog add -type slice -initiative users -feature users-read -slice S3
fila 6 agregada (slice)
código de salida: 0

> aquas backlog done 5
fila 5 terminada y archivada
código de salida: 0

> aquas backlog cancel 7
fila 7 cancelada y archivada
código de salida: 0

> aquas backlog next
{
  "id": 6,
  "type": "slice",
  "initiative": "users",
  "feature": "users-read",
  "slice": "S3",
  "turn": "",
  "status": "pending",
  "created_at": "2026-11-30T12:37:55Z",
  "updated_at": "2026-11-30T12:37:55Z",
  "priority": 1,
  "path": "product/work/initiatives/users/features/users-read/feature.json"
}
código de salida: 0
```

La fila archivada conserva su `path` y su `created_at`, cambia `updated_at` a la hora del cierre y pierde `priority`. Así quedó el archivo al final del caso:

```text
> cat product/work/backlog-archive.json
[
  {"id":3,"type":"slice","initiative":"users","feature":"users-read","slice":"S1","turn":"","status":"done","created_at":"2026-11-30T12:37:51Z","updated_at":"2026-11-30T12:37:53Z","path":"product/work/initiatives/users/features/users-read/feature.json"},
  {"id":4,"type":"slice","initiative":"users","feature":"users-read","slice":"S2","turn":"","status":"done","created_at":"2026-11-30T12:37:51Z","updated_at":"2026-11-30T12:37:53Z","path":"product/work/initiatives/users/features/users-read/feature.json"},
  {"id":1,"type":"slice","initiative":"users","feature":"users-write","slice":"S1","turn":"","status":"done","created_at":"2026-11-30T12:37:51Z","updated_at":"2026-11-30T12:37:54Z","path":"product/work/initiatives/users/features/users-write/feature.json"},
  {"id":2,"type":"slice","initiative":"users","feature":"users-write","slice":"S2","turn":"","status":"done","created_at":"2026-11-30T12:37:51Z","updated_at":"2026-11-30T12:37:54Z","path":"product/work/initiatives/users/features/users-write/feature.json"},
  {"id":5,"type":"bug","initiative":"users","feature":"users-read","slice":"S1","turn":"20261129-100100","status":"done","created_at":"2026-11-30T12:37:55Z","updated_at":"2026-11-30T12:37:56Z","path":"product/work/turns/20261129-100100/turn.json"},
  {"id":7,"type":"bug","initiative":"users","feature":"users-read","slice":"S1","turn":"20261129-100200","status":"cancelled","created_at":"2026-11-30T12:37:56Z","updated_at":"2026-11-30T12:37:56Z","path":"product/work/turns/20261129-100200/turn.json"}
]
```

## Cerrar solo archiva

Recién aquí el nombre: **cerrar solo archiva** significa que `done` y `cancel` mueven la fila al archivo y no escriben ninguna otra. Se diseñó así para que quien agrega las filas sea siempre el human-gate, que ya sabe qué certificar: la certificación es el último slice de la feature, con `certification: true`, y su fila se agrega con `add` como cualquier otra. Un bug en una feature ya certificada obliga a certificarla de nuevo porque el human-gate agrega un slice nuevo de certificación y su fila detrás del bug; las pruebas de las features dependientes ya certificadas viajan en el `scope_in` y en los criterios de ese slice, no en la fila.

```mermaid
flowchart TD
  Q{¿Cómo se cierra la fila?} -->|done| D([Archivada como done])
  Q -->|cancel| C([Archivada como cancelled])
```

## Cuándo se detiene

`done` rechaza con código 1 si la fila no está en curso, si el id no está entre las filas abiertas o si falta el sello del chequeo de cierre de un slice o bug. `cancel` rechaza con código 1 si el id no está entre las filas abiertas. Ninguno crea filas, y `add -type certification` termina con código 1 (salida real en [Agregar fila](add.md)).

## Síntesis

```mermaid
flowchart TD
  Q{¿Cómo se cierra la fila?} -->|done| A([Archivada como done, sin fila nueva])
  Q -->|cancel| X([Archivada como cancelled, sin fila nueva])
```

Una fila cerrada sale de `backlog.json` y nunca vuelve; la historia vive en `backlog-archive.json`. Una consecuencia directa: el backlog que se carga en contexto contiene solo trabajo por hacer, y el archivo no lleva `priority`.

'''
s = s[:a] + new + s[b:]
open(p, 'w', encoding='utf-8', newline='').write(s)
edit(p, [
("verified: d9690f4", "verified: eeb6d0e"),
("> **En una frase.** `aquas backlog done` y `aquas backlog cancel` mueven una fila de `backlog.json` a `backlog-archive.json`, y ambos agregan la fila de [certification](../../GLOSSARY.md) cuando la fila cerrada era el último [slice](../../GLOSSARY.md) o [bug](../../GLOSSARY.md) abierto de su [feature](../../GLOSSARY.md) y la feature ya tiene uno terminado.",
 "> **En una frase.** `aquas backlog done` y `aquas backlog cancel` mueven una fila de `backlog.json` a `backlog-archive.json` y cambian su `updated_at`; ninguno crea filas, porque la [certificación](../../GLOSSARY.md) de una [feature](../../GLOSSARY.md) es su último [slice](../../GLOSSARY.md) y ya está en el backlog."),
("- [Agregar fila](add.md): escribe la fila nueva si su feature existe y es válida.\n- [Elegir siguiente](next.md): toma la primera fila pendiente o pausada y salta las que esperan a otra feature.\n- [Arrancar o pausar](start-and-pause.md)", "- [Agregar fila](add.md): escribe la fila nueva si su feature existe y es válida.\n- [Elegir siguiente](next.md): toma la primera fila pendiente o pausada y salta las que esperan a otra feature.\n- [Arrancar o pausar](start-and-pause.md)"),
])
# detalle
s = open(p, encoding='utf-8', newline='').read()
a = s.index("**Funciones en `tools/internal/backlog/backlog.go`**")
b = s.index("</details>")
det = '''**Funciones en `tools/internal/backlog/backlog.go`**
- `done`: `errNotFound` o `errNotInProgress` si no aplica; archiva con `archiveRow` y `status = done`.
- `cancel`: `errNotFound` si no aplica; archiva cualquier fila abierta con `archiveRow` y `status = cancelled`.
- `archiveRow`: quita la fila de `open`, le pone el estado final, cambia `updated_at`, la deja sin `priority` y la agrega al final de `archive`.

Ni `done` ni `cancel` devuelven una fila creada: no hay creación automática. La función `certified` (ver [Elegir siguiente](next.md)) lee el archivo para decidir si una feature cuenta como certificada.

**Recorrido completo**

```mermaid
flowchart TD
  S([done o cancel]) --> L[Cargar el backlog]
  L --> A[Archivar la fila]
  A --> G([Guardar])
```

- [Cargar el backlog](README.md): lee los dos archivos y descubre las features.
- [Archivar la fila](#cerrar-solo-archiva): `archiveRow`.

'''
s = s[:a] + det + s[b:]
open(p, 'w', encoding='utf-8', newline='').write(s)
