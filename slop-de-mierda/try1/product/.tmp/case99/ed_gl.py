import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
edit('D:/Sillicon Saint/AQUAS/Projects/aquas-harness/GLOSSARY.md', [
("el orden de las líneas es la prioridad y `next` impone el tipo (bug, inbox, certification, slice). Cada fila guarda ids y el turn_id, nunca rutas ni contenido; las rutas se deducen de la fila.",
 "el orden de las líneas es la prioridad y `next` impone el tipo (bug, inbox, slice). Cada fila guarda ids, el turn_id, sus fechas `created_at` y `updated_at`, su `priority` y el `path` del archivo que lee quien la ejecuta, nunca contenido; solo `aquas backlog` escribe esos campos."),
("La fila del backlog que cierra una feature cuando terminan todos sus slices: pruebas integrales, QA adversarial y revisión del arquitecto.",
 "El último slice de cada feature, marcado con `certification: true` en su `feature.json`; no es un tipo de fila. Corre las pruebas integrales, la QA adversarial y la revisión del arquitecto, y su fila espera mientras otra fila de su feature siga abierta. Ante un fallo se agrega el bug del slice dueño y se pausa su fila."),
])
