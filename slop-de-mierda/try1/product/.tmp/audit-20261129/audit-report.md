# Auditoría aquas-harness · 2026-11-29

Repo: D:/Sillicon Saint/AQUAS/Projects/aquas-harness · main 7af1332 · 50 commits.
Hecha por tres workers de solo lectura. Nada se modificó.

## A. Funcionamiento (todo con comandos ejecutados)
- `go build ./...`, `go vet ./...` y `go test ./...` PASAN. Son 7 paquetes ok.
- `aquas compile -check`: los 20 archivos salen sin cambios, así que `.claude/` está sincronizado con las fuentes.
- `aquas docs check`: 47 páginas, 0 hallazgos.
- `backlog.json` y `backlog-archive.json` pasan su schema. Hay 0 ítems in_progress, 8 pending, 4 paused, 6 done y 4 cancelled.
- `settings.json`: root y product existen; central_repo es true.
- `aquas validate` sobre 133 JSON de product/work: pasan 53 y fallan 80 (7 plan, 48 result, 30 task). Todos los fallidos están en turns/20261129-*.
  - Causa: el commit 7fd0ef4 hizo turn_path obligatorio en task y result, y los registros anteriores no lo traen.
  - Un archivo, turns/20261129-015155/result.json, además falla en allOf (probablemente le falta self_check).
- No se validaron los raw.json ni los closing-check.json, que no tienen tipo en validate.

## B. Estructura y git
- Hay 5 commits de renombre o borrado, todos de migraciones deliberadas:
  - canon pasó a .aquas-governance;
  - dist pasó a .claude;
  - de dos binarios quedó uno, aquas;
  - las docs pasaron del castellano al inglés, por la regla 12.
- No hay referencias a rutas inexistentes.
- .product-governance es una capa real del compilador (tools/internal/canon/compile.go:25-28), pero casi vacía: 5 archivos placeholder.
- Ningún commit toca .claude/ sin tocar también las fuentes.
- La rama docs/capability-coverage ya está contenida en main; está 28 commits detrás.
- product/.tmp/ pesa 48 MB, no está versionada ni en .gitignore, así que un `git add .` la subiría.
- Hay 3 commits de backlog sin cambio en tools/ (7af1332, ac348cf, 8f57888). Las transcripciones muestran que se hicieron con `aquas backlog`.

## C. Conversaciones (14 transcripciones)
- El cwd nunca cambió dentro de una sesión.
- Las 11 sesiones de trabajo (26-nov a 29-nov 21:08Z) arrancaron todas en `aquas-harness/.aquas-governance`, no en la raíz. No se sabe quién eligió esa carpeta en la app.
- Efecto PROBABLE de arrancar ahí:
  - CLAUDE.md y las reglas sí cargaban, porque Claude Code los busca subiendo de carpeta.
  - `.claude/settings.json` de la raíz, con agent=human-gate y los hooks, no cargaba.
  - Por eso faltó la línea de clasificación en 9 sesiones seguidas. Aparece por primera vez el 29-nov 20:48Z.
- Hubo un solo intento de cambiar el directorio: `change_directory` el 29-nov 20:53Z, y el modo automático lo bloqueó.
- No hay ninguna frase culpando al usuario. El asistente le dio la razón dos veces (21:03Z y 21:08Z).
- No hubo Edit ni Write directos al backlog; todo fue con `aquas backlog`.
- Sí hubo ediciones con python, en la sesión d4a3a174 a las 20:43Z, por orden del usuario:
  - en feature.json de efficiency, para quitar depends_on: closing-check;
  - en needs/7.json;
  - en un raw.json.
- Costo ponderado por sesión: 8f80c440 ≈16.3M, 0f5231e5 ≈7.1M, d4a3a174 ≈4.4M (en 28 minutos) y el resto entre 0.2M y 2.6M.
  - Lo que más gasta es la cadena orquestador → QA → auditor y reanudar subagentes, porque cada vuelta recarga el contexto de caché.
  - El % del plan no se puede verificar desde los registros.
