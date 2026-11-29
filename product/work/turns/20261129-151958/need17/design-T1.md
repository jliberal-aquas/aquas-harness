# Diseño T1 · need 17 (bug del slice S1 de closing-check)

Decisiones para AC2 y AC4, más la captura de AC3. AC1 ya está decidido: la raíz sale del campo `root` de `.aquas-governance/config/settings.json`.

## AC4 · Una sola convención de rutas del orquestador

Cada need tiene su propia carpeta dentro del turno, porque un turno puede llevar varios needs (hoy `20261129-151958` mezcla archivos sueltos con `need16/` y `need17/`, y `20261129-171630` usa `plan-need2.json` y `result-need2.json`). Con archivos sueltos, los chequeos D1 a D5 leerían planes y results de needs distintos.

- Carpeta: `product/work/turns/<turn-id>/need<id>/`. `<turn-id>` sale del `turn_path` del need; `<id>` es el nombre del archivo del need (`product/work/needs/<id>.json`), que es el id de la fila del backlog.
- Contenido: `plan.json`, `task-T<n>.json`, `result-T<n>.json` y el `result.json` del orquestador. Sin otros nombres (nada de `plan-need2.json`).
- `resultRef` en `tools/internal/closing/closing.go` reconoce solo el result del orquestador:

  ```go
  var resultRef = regexp.MustCompile(`product/work/turns/[0-9]{8}-[0-9]{6}/need[0-9]+/result\.json`)
  ```

  Se quita la alternativa `(?:-T[0-9]+)?`: el mensaje final nombra el result del orquestador, no el de un trabajador. La ruta suelta `product/work/turns/<turn-id>/result.json` deja de valer y da «nombra la ruta de tu result en el mensaje final». Se conserva el reemplazo de `\` por `/` y el uso de la última coincidencia.
- `turn.dir` pasa a ser la carpeta del need; su comentario dice «carpeta del need».

Texto exacto en `.aquas-governance/agents/orchestrator.md`. Reemplaza la línea «Tu mensaje final nombra la ruta de tu `result` (por ejemplo, ...)» por estas dos:

```
- Trabajas en la carpeta `product/work/turns/<turn-id>/need<id>/`: `<turn-id>` sale del `turn_path` del need y `<id>` del nombre de su archivo (`product/work/needs/<id>.json`). Ahí van `plan.json`, `task-T<n>.json`, `result-T<n>.json` y tu `result.json`.
- Tu mensaje final nombra la ruta de tu `result`: `product/work/turns/<turn-id>/need<id>/result.json`.
```

Texto exacto en `.aquas-governance/skills/orchestrate/SKILL.md`:

- Paso 2, primera oración: «Escribe un `plan` en `product/work/turns/<turn-id>/need<id>/plan.json` (`<turn-id>` sale del `turn_path` del need; `<id>`, del nombre de su archivo en `product/work/needs/`): tareas `task` con ...» (el resto igual).
- Paso 3: «Lanza a cada trabajador con su `task` como única entrada, respetando `depends_on`. Su `task` va en `task-T<n>.json` y su `result` en `result-T<n>.json`, en la misma carpeta del need.»
- Paso 7, última oración: «Tu mensaje final nombra la ruta del `result` (`product/work/turns/<turn-id>/need<id>/result.json`); sin eso el chequeo de cierre no te deja terminar.»

Pruebas (`tools/internal/closing/closing_test.go`):
- `TestResultRefNeedFolder`: debe pasar `product/work/turns/20261129-151958/need16/result.json` (también con `\`), con `dir` = `.../need16`; debe fallar con «nombra la ruta...» `product/work/turns/20261129-151958/result.json` y `.../need16/result-T1.json`.
- Las pruebas existentes que usan `turnDir = "product/work/turns/20261129-000000"` pasan a `.../20261129-000000/need1`.

## AC2 · Un hook que no corre deja rastro que el código detecta

Por qué no basta el arnés (VERIFICADO en https://code.claude.com/docs/en/hooks): `onFailure: "block"` no tiene efecto en `Stop` ni `SubagentStop`, porque «Claude can't repair a hook that won't run»; y un exit distinto de 0 y 2 es un error no bloqueante. Por eso, si `go run` falla, `aquas` nunca corre y no puede registrar su propio error. La detección tiene que ser la prueba positiva de que el chequeo sí corrió, comprobada después por código.

Diseño: sello del chequeo de cierre, comprobado en `aquas backlog done`.

1. Registro (dónde). Cuando el chequeo deja terminar al orchestrator sin ningún problema, `aquas hook` escribe el sello `product/work/turns/<turn-id>/need<id>/closing-check.json`:

   ```json
   {"result_sha256": "<sha256 hex de result.json de esa carpeta>"}
   ```

   - `closing.Verdict` gana el campo `Dir string`: la carpeta del need, solo si no hubo ningún problema, ni siquiera de los que la guarda Retry deja pasar (un D6 tolerado en el reintento no sella). Si no, vacío.
   - `closing.WriteSeal(root, dir string) error` escribe el sello. `runHook` en `tools/cmd/aquas/main.go` la llama si `len(v.Problems) == 0 && v.Dir != ""`. Si falla, es un error del hook (stderr, exit 1, sin decision): no atrapa al agente y queda sin sello.
   - El sello no coincide con `turnPatterns` de `readTurn`, así que D1 no lo lee. No lleva schema.
2. Chequeo (cómo). `runBacklog` en `tools/cmd/aquas/main.go`, acción `done`, llama a `closing.VerifySeal(root string, id int) error` antes de `backlog.Done`. `VerifySeal` lee `turn_path` de `product/work/needs/<id>.json`, arma la carpeta `<dir del turno>/need<id>/` y exige el sello con el sha256 del `result.json` actual. Errores, con salida 1 (fila rechazada) y el backlog sin cambios:
   - Sin sello: `el chequeo de cierre del orchestrator no corrió para el need <id>: falta <ruta del sello>; revisa el hook en el transcript del orchestrator y vuelve a lanzarlo`.
   - Hash distinto: `<ruta de result.json> cambió después del chequeo de cierre del need <id>; vuelve a lanzar al orchestrator`.
   El paquete `tools/internal/backlog` no cambia: la composición vive en `main.go`.
3. Sin bloqueo sin salida. El hook sigue saliendo con 1 cuando no puede ejecutarse, así que el orchestrator termina. El fallo aparece cuando el human-gate cierra la fila. Tiene dos salidas: arreglar el hook y relanzar al orchestrator, o `aquas backlog pause -reason ... <id>` / `aquas backlog cancel <id>`, que no exigen sello.

Casos (que deben fallar y que deben pasar):
- `TestVerdictDirOnlyWhenClean` (`closing_test.go`): pasa limpio, `Dir` = carpeta del need; con un problema corregible, `Dir` vacío; con Retry y solo un D6, `Problems` vacío y `Dir` vacío.
- `TestHookWritesSeal` (`tools/cmd/aquas/main_test.go`): el fixture que pasa deja el sello con el sha256 de `result.json`; el que bloquea no deja sello.
- `TestBacklogDoneRequiresSeal` (`main_test.go`): debe fallar sin sello (exit 1, stderr con la ruta del sello, `backlog.json` igual); debe fallar con hash distinto (exit 1); debe pasar con el sello que escribió `aquas hook` (exit 0, fila archivada).

Descartados: `onFailure` (sin efecto en SubagentStop, ver arriba); que `aquas` registre sus propios errores (no cubre `go run` fallando antes de correr `aquas`, que es el caso observado); leer el aviso `hook_non_blocking_error` del transcript de Claude Code (formato no documentado y exige otro hook que sí corra).

## AC3 · Captura de un SubagentStop real en este equipo

Desde la raíz del repositorio, en una sesión interactiva: `claude --settings product/.tmp/capture-settings.json` con `{"hooks":{"SubagentStop":[{"hooks":[{"type":"command","command":"cat > product/.tmp/subagent-stop.json"}]}]}}`, lanzar un subagente cualquiera (p. ej. `reader`), y copiar `product/.tmp/subagent-stop.json` y el archivo que nombra su `agent_transcript_path` a `tools/internal/adapter/testdata/`. VERIFICADO: `--settings` acepta una ruta a un JSON de settings (https://code.claude.com/docs/en/cli-reference); en Windows el comando corre en Git Bash si está instalado (https://code.claude.com/docs/en/hooks). NO CONFIRMADO: que un `claude -p` dispare el mismo hook; si no, lo corre el humano.
