import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
ROW = '{"id":1,"type":"slice","initiative":"users","feature":"users-write","slice":"S1","turn":"","status":"pending","created_at":"2026-11-30T12:37:51Z","updated_at":"2026-11-30T12:37:51Z","priority":1,"path":"product/work/initiatives/users/features/users-write/feature.json"}'
edit('D:/Sillicon Saint/AQUAS/Projects/aquas-harness/docs/aquas-driven-development/add.md', [
("verified: d9690f4", "verified: eeb6d0e"),
("y la guarda al final del [backlog](../../GLOSSARY.md) como `pending` con el siguiente id libre.",
 "y la guarda al final del [backlog](../../GLOSSARY.md) como `pending`, con el siguiente id libre, sus fechas `created_at` y `updated_at` en UTC, su `priority` y su `path`; ninguno de esos campos se pasa por bandera."),
("- [Cerrar fila](close.md): archiva la fila y crea la fila de [certification](../../GLOSSARY.md).",
 "- [Cerrar fila](close.md): archiva la fila; no crea filas."),
("Cada una trae un [slice](../../GLOSSARY.md) `S1`.", "Cada una trae un [slice](../../GLOSSARY.md) `S1` y otro `S2`, su [certificación](../../GLOSSARY.md), el último de la feature."),
('c3[/"add certification users-read"/]', 'c3[/"add certification users-read (tipo que no existe)"/]'),
("hay tres features con su `feature.json`: `users-read`, `users-write` y `users-broken`, esta última sin pruebas integrales.", "hay tres features con su `feature.json`: `users-read`, `users-write` y `users-broken`, esta última sin pruebas integrales ni slices."),
('a1[/"add slice users-read S1"/] --> b1[/"fila 1 agregada al final, status: pending"/]', 'a1[/"add slice users-write S1"/] --> b1[/"fila 1 agregada al final, status: pending, con fechas, priority y path"/]'),
('subgraph K3["Certification a mano"]', 'subgraph K3["Tipo certification"]'),
('a3[/"add certification users-read"/] --> b3[/"rechazado, código 1"/]', 'a3[/"add certification users-read"/] --> b3[/"rechazado, código 1: el tipo no existe"/]'),
])
