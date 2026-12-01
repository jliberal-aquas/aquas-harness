import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
p='D:/Sillicon Saint/AQUAS/Projects/aquas-harness/docs/aquas-driven-development/add.md'
s=open(p,encoding='utf-8',newline='').read()
a=s.index("La fila 1 recibió el id 1")
b=s.index("## La validación antes de escribir")
new='''La fila 1 recibió el id 1, porque el backlog estaba vacío. Cada fila lleva sus fechas `created_at` y `updated_at` (la hora UTC del `add`), su `priority` (la posición de su línea) y su `path`, el archivo que lee quien la ejecuta: para un slice, su `feature.json`; para un bug, el `turn.json` de su turno; para un inbox, el `raw.json` de su turno. Un `add` agrega al final, pero al guardar el código ordena por tipo (bug, inbox, slice): por eso el inbox del último comando quedó con `priority` 1 y el slice con 2. Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión, sobre un backlog vacío (el último `add` y el `cat` corrieron aparte, sobre el backlog con solo la fila 1):

```text
> aquas backlog add -type slice -initiative users -feature users-write -slice S1
fila 1 agregada (slice)
código de salida: 0

> aquas backlog add -type slice -initiative users -feature users-broken -slice S1
rechazado: feature.json no cumple el schema feature: product/work/initiatives/users/features/users-broken/feature.json: no cumple feature.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/feature.schema.json#'
- at '': missing property 'integration_tests'
- at '/slices': validation failed
  - at '/slices': minItems: got 0, want 1
  - at '/slices': no items match contains schema
código de salida: 1

> aquas backlog add -type certification -initiative users -feature users-read
rechazado: add solo agrega slice, bug e inbox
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

> cat product/work/backlog.json
[
  {"id":2,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261129-100300","status":"pending","created_at":"2026-11-30T12:39:47Z","updated_at":"2026-11-30T12:39:47Z","priority":1,"path":"product/work/turns/20261129-100300/raw.json"},
  {"id":1,"type":"slice","initiative":"users","feature":"users-write","slice":"S1","turn":"","status":"pending","created_at":"2026-11-30T12:39:47Z","updated_at":"2026-11-30T12:39:47Z","priority":2,"path":"product/work/initiatives/users/features/users-write/feature.json"}
]
```

'''
s=s[:a]+new+s[b:]
open(p,'w',encoding='utf-8',newline='').write(s)
edit(p,[
('c1[/"add slice users-read S1<br/>feature.json válido"/]','c1[/"add slice users-write S1<br/>feature.json válido"/]'),
("Recién aquí el nombre: la **validación antes de escribir** hace que ninguna fila entre al backlog si su feature no existe, no cumple el schema, si el tipo no es slice, bug ni inbox o si un bug o un inbox no traen su turno. Un [inbox](../../GLOSSARY.md) no tiene feature, así que no se valida ninguna: se agrega con su turno y queda al final, hasta que el comando que crea el turno lo reemplace. Se diseñó así para que el backlog no apunte a una definición rota y para que la certification nazca solo del cierre de la feature, que es lo que prueba que sus slices terminaron.",
 "Recién aquí el nombre: la **validación antes de escribir** hace que ninguna fila entre al backlog si su feature no existe, no cumple el schema, si el tipo no es slice, bug ni inbox o si un bug o un inbox no traen su turno. Un [inbox](../../GLOSSARY.md) no tiene feature, así que no se valida ninguna. Se diseñó así para que el backlog no apunte a una definición rota. La [certificación](../../GLOSSARY.md) no es un tipo de fila: es el último slice de la feature, con `certification: true`, y entra con `add -type slice` como cualquier otro."),
("Al guardar, el schema `backlog` revisa además la forma de la fila: un `bug` con `slice` de la forma `S<n>` y con `turn` de la forma `<fecha>-<hora>`, un `inbox` con su `turn` y sin [initiative](../../GLOSSARY.md), feature ni slice, y un slice sin `turn`.",
 "Al guardar, el schema `backlog` revisa además la forma de la fila: un `bug` con `slice` de la forma `S<n>` y con `turn` de la forma `<fecha>-<hora>`, un `inbox` con su `turn` y sin [initiative](../../GLOSSARY.md), feature ni slice, un slice sin `turn`, y un `path` que corresponda a su tipo. El schema de la feature, por su parte, rechaza un `feature.json` sin ningún slice con `certification: true`."),
("llama a `add` y guarda. Si algo falla no se escribe nada.","llama a `add` y guarda. Si algo falla no se escribe nada."),
("asigna `ID = newID()` y `Status = pending`, y agrega la fila al final de `open`.","asigna `ID = newID()`, `Status = pending`, `CreatedAt` y `UpdatedAt` con el reloj de `state` y el `Path` según el tipo, y agrega la fila al final de `open`; `save` pone `Priority` al ordenar."),
("- `save`: valida las dos listas contra el schema `backlog` antes de escribir y escribe cada archivo con temporal y `Rename`.",
 "- `save`: ordena `open` por tipo y posición, numera `priority` desde 1, valida las dos listas contra el schema `backlog` antes de escribir y escribe cada archivo con temporal y `Rename`."),
("Una fila entra solo si lo que referencia ya está definido y es válido.","Una fila entra solo si lo que referencia ya está definido y es válido."),
])
