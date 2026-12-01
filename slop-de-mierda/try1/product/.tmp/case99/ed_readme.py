import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit

NEXT4 = '''> aquas backlog next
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
código de salida: 0'''

edit('D:/Sillicon Saint/AQUAS/Projects/aquas-harness/docs/aquas-driven-development/README.md', [
("verified: 7be4346", "verified: eeb6d0e"),
("- [Cerrar fila](close.md): archiva la fila y crea la [certification](../../GLOSSARY.md) cuando termina la feature, ya sea por `done` o por `cancel`.",
 "- [Cerrar fila](close.md): archiva la fila, ya sea por `done` o por `cancel`; no crea filas: la [certificación](../../GLOSSARY.md) es el último slice de cada feature y se agrega con `add` como cualquier otro."),
("Cada una trae un [slice](../../GLOSSARY.md), el trabajo que se construye y se prueba solo.",
 "Cada una trae dos [slices](../../GLOSSARY.md), el trabajo que se construye y se prueba solo: `S1` y `S2`, que es su certificación."),
('r1[/"depends_on: []"/] ~~~ r2[/"slices: S1"/]', 'r1[/"depends_on: []"/] ~~~ r2[/"slices: S1, S2 (certificación)"/]'),
('w1[/"depends_on: users-read"/] ~~~ w2[/"slices: S1"/]', 'w1[/"depends_on: users-read"/] ~~~ w2[/"slices: S1, S2 (certificación)"/]'),
("Un bloque por regla. Cada uno parte del mismo backlog: la fila 1 es el slice de `users-write` y la fila 2 es el slice de `users-read`; el orden de las líneas es la prioridad.",
 "Un bloque por regla. Cada uno parte del mismo backlog: las filas 1 y 2 son los slices `S1` y `S2` de `users-write`, y las filas 3 y 4 los de `users-read`; el orden de las líneas es la prioridad."),
('a1[/"next"/] -. fila 1 se salta .-> b1[/"users-read sin certificar"/]\n    a1 == gana ==> c1[/"fila 2"/]',
 'a1[/"next"/] -. filas 1 y 2 se saltan .-> b1[/"users-read sin certificar"/]\n    a1 == gana ==> c1[/"fila 3"/]'),
('a2[/"start 1, con la fila 2 en curso"/]', 'a2[/"start 1, con la fila 3 en curso"/]'),
('subgraph K3["Certification automática"]\n    direction LR\n    a3[/"done 2"/] --> b3[/"fila 3 agregada: certification de users-read"/]',
 'subgraph K3["La certificación es el último slice"]\n    direction LR\n    a3[/"done 3"/] --> b3[/"sin fila nueva; next devuelve la fila 4, S2 de users-read"/]'),
("La fila 1 va primero en las líneas, pero espera a `users-read`; por eso `next` devuelve la fila 2. Con la fila 2 en curso, `start 1` no puede arrancar. Al cerrar el único slice de `users-read`, el código agrega la fila de certification al final. Ejecución real del 2026-11-29, commit base `3fe3038` más los cambios sin commit de esta sesión:",
 "Las filas 1 y 2 van primero en las líneas, pero esperan a `users-read`; por eso `next` devuelve la fila 3. Con la fila 3 en curso, `start 1` no puede arrancar. Al cerrar `S1` de `users-read`, el código solo archiva: la fila de su certificación (`S2`) ya estaba en el backlog y `next` la devuelve. Ejecución real del 2026-11-30, commit base `eeb6d0e` más los cambios sin commit de esta sesión:"),
("rechazado: ya hay un ítem en curso: fila 1 (en curso: 2)\ncódigo de salida: 1\n\n> aquas backlog done 2\nfila 2 terminada y archivada\nfila 3 agregada (certification de users-read)\ncódigo de salida: 0",
 "rechazado: ya hay un ítem en curso: fila 1 (en curso: 3)\ncódigo de salida: 1\n\n> aquas backlog done 3\nfila 3 terminada y archivada\ncódigo de salida: 0\n\n" + NEXT4),
("## La certification también sale al cancelar\n\n`done` y `cancel` comparten una sola regla: al archivar un slice o [bug](../../GLOSSARY.md), si la feature ya no tiene filas abiertas y el archivo trae al menos un slice o bug de esa feature en `done`, el código agrega la fila certification al final del backlog. Así una feature partida o recortada se certifica sin pasos a mano. No se crea si queda otra fila abierta de la feature, si ninguno de sus slices o bugs terminó, o si la fila cancelada es una certification o un [inbox](../../GLOSSARY.md). Mover un slice a otra feature es cancelarlo en la de origen y agregarlo en la de destino con `aquas backlog add`. La regla vive en `certifyIfLast`, en `tools/internal/backlog/backlog.go`.",
 "## La certificación es el último slice\n\n`done` y `cancel` solo archivan: ninguno crea filas. La [certificación](../../GLOSSARY.md) de una feature es su último slice, el que lleva `certification: true` en su `feature.json`, y lo escribe el human-gate al refinar la feature. Su fila entra al backlog con `add`, igual que las demás, y `next` la salta mientras otra fila de su feature siga abierta. Una feature cuenta como certificada para `depends_on` cuando el último de sus slices de certificación está `done` en el archivo y no le quedan filas abiertas. Si un [bug](../../GLOSSARY.md) llega a una feature ya certificada, el human-gate agrega a su `feature.json` un slice nuevo de certificación y su fila detrás del bug: mientras esa fila siga abierta, la feature deja de contar como certificada. Mover un slice a otra feature es cancelarlo en la de origen y agregarlo en la de destino con `aquas backlog add`. Las reglas viven en `certified` y `blocked`, en `tools/internal/backlog/backlog.go`."),
("- **Certificación con regresión** ([ADR 0016](../adr/0016-certification-reruns-dependents.md)): la fila certification incluye las features dependientes ya certificadas.",
 "- **Certificación con regresión** ([ADR 0016](../adr/0016-certification-reruns-dependents.md)): el slice de certificación incluye las pruebas de las features dependientes ya certificadas."),
("- **Implementación:** turno `20261129-213532` (slice S2 de turn-gate), sin commit al escribir esta página.",
 "- **Implementación:** turno `20261130-115446` (slice S5 de turn-gate), sin commit al escribir esta página."),
("- `tools/internal/backlog/backlog.go`: el núcleo en memoria, sin disco: orden, transiciones y certification.",
 "- `tools/internal/backlog/backlog.go`: el núcleo en memoria, sin disco: orden, transiciones, fechas y la regla de certificación."),
("- `backlog.schema.json` vale para los dos archivos de filas: una fila por línea con `id`, `type`, `initiative`, `feature`, `slice`, `turn` y `status`; tipo `bug`, `inbox`, `certification` o `slice`; un `inbox` lleva `initiative`, `feature` y `slice` vacíos y su `turn`; un `bug` lleva su `turn`; `paused` está prohibido en `inbox` y `bug`; a lo sumo una fila `in_progress`. No hay `priority`, `created_at`, `paths` ni `pause_reason`: el orden de las líneas es la prioridad y las rutas se deducen de la fila.\n- `feature.schema.json`: `goal`, `design`, `depends_on`, `integration_tests` (al menos una) y `slices` (al menos uno, cada uno con criterios y pruebas).",
 "- `backlog.schema.json` vale para los dos archivos de filas: una fila por línea con `id`, `type`, `initiative`, `feature`, `slice`, `turn`, `status`, `created_at`, `updated_at` y `path`, y `priority` solo en `backlog.json`; tipo `bug`, `inbox` o `slice` (no existe `certification`); `created_at` y `updated_at` en UTC con `Z`; `path` según el tipo (`inbox`, el `raw.json` de su turno; `bug`, el `turn.json`; `slice`, su `feature.json`); un `inbox` lleva `initiative`, `feature` y `slice` vacíos y su `turn`; un `bug` lleva su `turn`; `paused` está prohibido en `inbox` y `bug`; a lo sumo una fila `in_progress`. Solo `aquas backlog` escribe esos campos; `priority` es la posición de la línea, desde 1.\n- `feature.schema.json`: `goal`, `design`, `depends_on`, `integration_tests` (al menos una) y `slices` (al menos uno, cada uno con criterios y pruebas; al menos uno con `certification: true`)."),
("- [Cerrar fila](close.md): `done` y `cancel`.", "- [Cerrar fila](close.md): `done` y `cancel`, que solo archivan."),
("D --> F([Archivada, con certification si cierra la feature])", "D --> F([Archivada])"),
])
