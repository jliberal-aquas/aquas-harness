import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
p = 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/docs/aquas-driven-development/next.md'


def row(i, typ, feat, sl, st, cr, up, pr, path, turn=""):
    return ('{\n  "id": %d,\n  "type": "%s",\n  "initiative": "users",\n  "feature": "%s",\n  "slice": "%s",\n  "turn": "%s",\n  "status": "%s",\n  "created_at": "%s",\n  "updated_at": "%s",\n  "priority": %d,\n  "path": "%s"\n}' % (i, typ, feat, sl, turn, st, cr, up, pr, path))


FR = 'product/work/initiatives/users/features/%s/feature.json'
r3p = row(3, 'slice', 'users-read', 'S1', 'pending', '2026-11-30T12:37:51Z', '2026-11-30T12:37:51Z', 3, FR % 'users-read')
r3z = row(3, 'slice', 'users-read', 'S1', 'paused', '2026-11-30T12:37:51Z', '2026-11-30T12:37:52Z', 3, FR % 'users-read')
r1 = row(1, 'slice', 'users-write', 'S1', 'pending', '2026-11-30T12:37:51Z', '2026-11-30T12:37:51Z', 1, FR % 'users-write')
r2c = row(2, 'slice', 'users-read', 'S1', 'pending', '2026-11-30T12:40:09Z', '2026-11-30T12:40:09Z', 2, FR % 'users-read')
s = open(p, encoding='utf-8', newline='').read()
a = s.index("En el primer caso la fila 1 va primero")
b = s.index("## El orden del siguiente ítem")
new = '''En el primer caso las filas 1 y 2 van primero en las líneas, pero `users-write` espera a `users-read`, que aún no está certificada; `next` devuelve la fila 3. En el segundo, la fila 3 está en pausa y sigue compitiendo: una pausa no la saca del orden. En el tercero, `users-read` ya está certificada (su slice `S2` de certificación está archivado como `done` y no le quedan filas abiertas) y la fila 1 queda libre. Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión:

```text
> aquas backlog next
%s
código de salida: 0

> aquas backlog next
%s
código de salida: 0

> aquas backlog next
%s
código de salida: 0
```

La segunda salida es la consulta con la fila 3 en pausa; la tercera, la del tercer caso, con `users-read` certificada. Cada fila trae `created_at`, `updated_at`, `priority` y `path` tal como están en el archivo: `next` imprime la fila y no deduce nada. El `path` lo calculó `add` (para un slice, su `feature.json`; para un [bug](../../GLOSSARY.md), el `turn.json` de su [turno](../../GLOSSARY.md); para un [inbox](../../GLOSSARY.md), su `raw.json`).

Un slice de certificación también se salta mientras otra fila de su feature siga abierta. Ejecución real aparte: el slice `S2` de `users-read` (su certificación) se agregó primero, como fila 1, y el `S1` después, como fila 2. La certificación va antes en las líneas, pero `next` devuelve la fila 2:

```text
> aquas backlog next
%s
código de salida: 0
```

''' % (r3p, r3z, r1, r2c)
s = s[:a] + new + s[b:]
open(p, 'w', encoding='utf-8', newline='').write(s)
edit(p, [
("verified: d9690f4", "verified: eeb6d0e"),
("descarta las que esperan a una [feature](../../GLOSSARY.md) sin certificar y devuelve la primera con sus rutas deducidas, sin escribir nada.", "descarta las que esperan y devuelve la primera tal como está en el archivo, con su `path`, sin escribir nada. Esperan un slice o un bug cuya [feature](../../GLOSSARY.md) depende de otra sin certificar, y un slice de certificación mientras otra fila de su feature siga abierta."),
("- [Cerrar fila](close.md): archiva la fila y crea la fila de [certification](../../GLOSSARY.md).", "- [Cerrar fila](close.md): archiva la fila; no crea filas."),
("En [Agregar fila](add.md) entraron al [backlog](../../GLOSSARY.md) dos [slices](../../GLOSSARY.md) del [caso conductor](driving-case.md): la fila 1 de `users-write` y, después, la fila 2 de `users-read`. La [feature](../../GLOSSARY.md) `users-write` depende de `users-read`. Esta página muestra cuál de las dos devuelve `next` y por qué.",
 "En [Agregar fila](add.md) entraron al [backlog](../../GLOSSARY.md) cuatro [slices](../../GLOSSARY.md) del [caso conductor](driving-case.md): `S1` y `S2` de `users-write` (filas 1 y 2) y, después, `S1` y `S2` de `users-read` (filas 3 y 4). En cada feature, `S2` es su [certificación](../../GLOSSARY.md). La [feature](../../GLOSSARY.md) `users-write` depende de `users-read`. Esta página muestra cuál devuelve `next` y por qué."),
('b1[/"fila 1: slice users-write, pending"/] ~~~ b2[/"fila 2: slice users-read, pending"/]', 'b1[/"filas 1 y 2: slices S1 y S2 de users-write, pending"/] ~~~ b2[/"filas 3 y 4: slices S1 y S2 de users-read, pending"/]'),
("Un bloque por consulta. Las tres primeras ocurren con las mismas dos filas; la última, después de cerrar la certification de `users-read`:", "Un bloque por consulta. Los dos primeros ocurren con las mismas cuatro filas; el tercero, después de cerrar la certificación de `users-read`:"),
('a1[/"fila 2: users-read, sin dependencias"/] == gana ==> c1[/"next devuelve la fila 2"/]\n    b1[/"fila 1: va primero, espera a users-read"/] -. se salta .-> c1',
 'a1[/"fila 3: users-read, sin dependencias"/] == gana ==> c1[/"next devuelve la fila 3"/]\n    b1[/"filas 1 y 2: van primero, esperan a users-read"/] -. se saltan .-> c1'),
('a2[/"fila 2 paused, fila 1 bloqueada"/] --> b2[/"next devuelve la fila 2, status paused"/]', 'a2[/"fila 3 paused, filas 1 y 2 bloqueadas"/] --> b2[/"next devuelve la fila 3, status paused"/]'),
('a3[/"users-read certificada"/] --> b3[/"next devuelve la fila 1"/]', 'a3[/"users-read certificada"/] --> b3[/"next devuelve la fila 1, S1 de users-write"/]'),
("compara las filas por tipo (`bug`, `inbox`, `certification`, `slice`) y, dentro de un tipo,", "compara las filas por tipo (`bug`, `inbox`, `slice`) y, dentro de un tipo,"),
("Una feature está certificada cuando su `certification` está archivada como `done` y no queda ninguna fila abierta de esa feature. Solo cuentan las dependencias directas de `depends_on`.",
 "Una feature está certificada cuando el último de sus slices de certificación (`certification: true` en su `feature.json`) está archivado como `done` y no queda ninguna fila abierta de esa feature; si le entra un segundo slice de certificación pendiente, deja de contar como certificada. Solo cuentan las dependencias directas de `depends_on`."),
("- `compare`: ordena solo por tipo; el rango es `bug` 0, `inbox` 1, `certification` 2, `slice` 3. La posición de la línea la conserva `slices.SortStableFunc`.\n- `paths`: deduce las rutas de la fila (inbox, su `turn.json`; slice, su `feature.json`; bug, ambos; certification, `certificationPaths`).\n- `certified`: verdadero si el archivo tiene una `certification` `done` de esa feature y `open` no tiene ninguna fila de ella.\n- `blocked`: solo para `slice` y `bug`. Devuelve `ErrUnknownFeature` si la feature no tiene `feature.json`; una dependencia que no existe cuenta como no certificada.",
 "- `compare`: ordena solo por tipo; el rango es `bug` 0, `inbox` 1, `slice` 2. La posición de la línea la conserva `slices.SortStableFunc`.\n- `certified`: verdadero si el último slice de certificación de la feature (que `load` guarda de su `feature.json`) está `done` en el archivo y `open` no tiene ninguna fila de ella.\n- `blocked`: solo para `slice` y `bug`. Devuelve `ErrUnknownFeature` si la feature no tiene `feature.json`; una dependencia que no existe cuenta como no certificada; un slice de certificación espera mientras otra fila de su feature siga abierta."),
("La función `Next` de `io.go` abre la raíz, carga el estado, llama a `next` y agrega `paths` a la fila; no guarda.", "La función `Next` de `io.go` abre la raíz, carga el estado y devuelve lo que devuelve `next`; no guarda."),
])
