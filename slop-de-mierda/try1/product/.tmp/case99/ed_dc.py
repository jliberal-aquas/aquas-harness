import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
base = 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/'
p = base + 'docs/aquas-driven-development/driving-case.md'
out = open(base + 'product/.tmp/case99/out.txt', encoding='utf-8').read()
t1 = out[out.index('=== TANDA 1') + len('=== TANDA 1\n'):out.index('=== TANDA 2')].rstrip('\n')
t2 = out[out.index('=== TANDA 2') + len('=== TANDA 2\n'):].rstrip('\n')

s = open(p, encoding='utf-8', newline='').read()
a = s.index("Ejecución real: 2026-11-29")
b = s.index("## Entrada")
intro = '''Ejecución real: 2026-11-30, en `product/.tmp/case99/root/`, que hace de `-root` (los comandos se corrieron desde esa carpeta con el valor por defecto `.`). El binario se compiló del commit `eeb6d0e` más los cambios sin commit del [turno](../../GLOSSARY.md) `20261130-115446`. Los sellos del [chequeo de cierre](../../GLOSSARY.md) que exige `done` se escribieron con el sha256 del `result.json` de prueba de cada need, que es lo que escribe el chequeo; el único paso a mano es el slice `S3` de `users-read`, que escribió el human-gate (aquí, un script) en su `feature.json` antes del `add` de la fila 6. Los comandos corrieron en dos tandas seguidas sobre el mismo backlog; la segunda empieza donde terminó la primera. Los `add` de inbox con turno y el `next` que salta una certificación se corrieron aparte, y están en [Agregar fila](add.md) y [Elegir siguiente](next.md).

'''
s = s[:a] + intro + s[b:]
open(p, 'w', encoding='utf-8', newline='').write(s)

s = open(p, encoding='utf-8', newline='').read()
a = s.index("Cada feature válida trae un slice")
b = s.index("## Síntesis")
mid = '''Cada feature válida trae dos slices: `S1`, con un criterio `AC1`, y `S2`, su certificación (`certification: true`, con `goal` «Certificar la feature <f>»). Los bugs de la segunda tanda guardan los turnos `20261129-100100` y `20261129-100200`, que no existen en disco porque el backlog solo guarda el `turn_id`.

## Resultado

Salida real, sin editar. El texto que sigue a cada `>` es el comando; `aquas` es el binario compilado.

**Tanda 1 · agregar, elegir, arrancar, pausar y cerrar `S1` de `users-read`.** Cuatro `add` de slices (las certificaciones `S2` entran como cualquier otro slice), cuatro `add` rechazados (feature rota, certification, [inbox](../../GLOSSARY.md) sin `-turn`, bug sin `-turn`), `next` que salta las filas 1 y 2 porque esperan a `users-read`, un `start` fuera de orden y uno con otra fila en curso que se rechazan, una pausa (sin motivo: el motivo vive en el turno), la reanudación de la fila pausada que `next` vuelve a devolver, el cierre de la fila 3 y el `next` que devuelve la certificación de `users-read`. Al final, el contenido de los dos archivos:

```text
''' + t1 + '''
```

**Tanda 2 · certificar, un bug y un slice nuevo de certificación.** Cierre de la certificación de `users-read` (que libera a `users-write`), cierre de los dos slices de `users-write`, un bug en `users-read` ya certificada que no se puede pausar, el slice nuevo `S3` de certificación y su fila 6 detrás del bug, el cierre del bug, otro bug cancelado y el `next` que devuelve la nueva certificación:

```text
''' + t2 + '''
```

Cada fila trae `created_at`, `updated_at`, `priority` y `path`; el archivo no lleva `priority`. Los archivos de arriba se mostraron con `cat` y son el estado real tras cada tanda.

'''
s = s[:a] + mid + s[b:]
open(p, 'w', encoding='utf-8', newline='').write(s)

edit(p, [
("verified: 7be4346", "verified: eeb6d0e"),
("y cada regla del comando aparece con su respuesta real: una fila saltada, varios rechazos, tres [certifications](../../GLOSSARY.md), una de ellas por un [bug](../../GLOSSARY.md).",
 "y cada regla del comando aparece con su respuesta real: filas saltadas, varios rechazos, dos [certificaciones](../../GLOSSARY.md) como último slice de cada feature y un slice nuevo de certificación que llega con un [bug](../../GLOSSARY.md)."),
("Aquí se ve sobre dos features de la [initiative](../../GLOSSARY.md) `users`, cada una con un [slice](../../GLOSSARY.md), cuyo orden de líneas choca con su dependencia: `users-write` se agrega primero, pero necesita a `users-read`.",
 "Aquí se ve sobre dos features de la [initiative](../../GLOSSARY.md) `users`, cada una con dos [slices](../../GLOSSARY.md) (el segundo es su certificación), cuyo orden de líneas choca con su dependencia: `users-write` se agrega primero, pero necesita a `users-read`."),
("Los schemas son copia de los de `.aquas-governance/config/contracts/`. Las tres definiciones de feature están escritas a mano; ninguna fila existe todavía.", "Los schemas son copia de los de `.aquas-governance/config/contracts/`. Las tres definiciones de feature están escritas a mano; ninguna fila existe todavía."),
('f3[/"users-broken: sin integration_tests, slices vacío"/]', 'f3[/"users-broken: sin integration_tests, slices vacío"/]'),
("- [Cerrar fila](close.md): los `done` y el `cancel`.", "- [Cerrar fila](close.md): los `done` y el `cancel`, que solo archivan."),
])
