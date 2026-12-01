# Controles deterministas de agentes, skills y contratos · auditoría 2026-11-30

HALLAZGO: de 157 líneas normativas de agentes, skills y contratos, solo 29 están **bloqueadas** por código con prueba. Otras 14 se **detectan** después de ocurrir y 114 son **solo texto**. Siete agentes de ocho no tienen ningún hook que limite herramientas (solo el orchestrator tiene uno, y solo al cerrar). Además, el human-gate (la sesión principal) tiene `Bash` y `Write` sin límite.

Para el humano, el efecto es directo. Hoy cualquier agente puede leer `raw.json`, editar `backlog.json`, inventar evidencia y falsificar el sello del chequeo de cierre. Nada lo impide antes del daño. Este informe propone un guardián central (un hook `PreToolUse` en `aquas`) con lista cerrada de herramientas por rol y ocho subcomandos nuevos. Con eso los agentes bloqueados pueden seguir trabajando.

Certeza: VERIFICADO significa que corrí el comando o la prueba en esta sesión y la salida está abajo. PROBABLE significa que lo dicen el código o la documentación sin prueba ejecutada. NO CONFIRMADO significa que falta comprobarlo.

---

## 1 · Alcance y método

**Archivos cubiertos (21):**

- Agentes: `.aquas-governance/agents/{human-gate,orchestrator,architect,implementer,qa,reviewer,auditor,reader}.md` y `.aquas-governance/agents/atlas.json`.
- Skills: `.aquas-governance/skills/{human-gate,orchestrate,design,implement,verify,review,audit,capability-docs,go-engineering,grill-with-docs,human-communication}/SKILL.md`, `.aquas-governance/skills/capability-docs/references/method.md` y `.aquas-governance/skills/atlas.json`.
- Contratos: `.aquas-governance/config/contracts/*.schema.json` (10 schemas) y `.aquas-governance/config/closing-check.json`.
- Capa de producto: `.product-governance/skills/human-communication/SKILL.md`. Solo trae un título (`# Comunicación agente → humano: Reglas específicas de producto`) y no tiene reglas. `.product-governance/config/settings.json` está vacío (`{}`).
- Configuración compilada que se revisó como control: `.claude/settings.json`, `.claude/agents/*.md` (frontmatter), `.aquas-governance/.claude/settings.json` y `.product-governance/.claude/settings.json`.

**Fuera de alcance:** las reglas de `canon/` (las cubre otro trabajador).

**Método.** Una fila es una línea normativa. Cuando varias líneas contiguas son del mismo tipo y tienen el mismo control (por ejemplo, el catálogo de olores de `review`), van en una sola fila y se cuentan como una unidad. Cuando una línea tiene una parte con control y otra sin control, se parte en «a» y «b».

- `method.md` es procedencia: repite el ritmo de `SKILL.md:37-87`. Se cuenta dentro de esas filas.
- `grill-with-docs` es una skill de terceros (mattpocock/skills). Sus reglas sí cuentan porque el human-gate la carga.

**Estados:**

- **BLOQUEADO:** el código impide la acción o impide terminar, y una prueba lo demuestra.
- **MEDIDO:** el código detecta la acción después de que ocurre (por ejemplo, el chequeo de cierre lee el transcript), pero no la impide.
- **SOLO TEXTO:** no hay código que la impida ni la detecte.

---

## 2 · Evidencia ejecutada (VERIFICADO, 2026-11-30, árbol con cambios sin commit)

```text
$ cd tools; go test -count=1 ./...
ok  aquas-tools/tools/cmd/aquas  8.988s
ok  aquas-tools/tools/internal/adapter  0.327s
ok  aquas-tools/tools/internal/backlog  1.757s
ok  aquas-tools/tools/internal/canon  2.849s
ok  aquas-tools/tools/internal/closing  2.881s
ok  aquas-tools/tools/internal/contract  0.511s
ok  aquas-tools/tools/internal/docs  1.605s
ok  aquas-tools/tools/internal/session  0.318s

$ go test -count=1 -v -run '<pruebas de control>' ./cmd/aquas ./internal/...
--- PASS: TestBacklogDoneRequiresSeal / TestSessionRootGuardEndToEnd / TestHookRetryD6NeedsFailed
--- PASS: TestHookPreToolUseD6SubagentTranscript / TestTurnGateEndToEnd
--- PASS: TestOrchestratorCodeChecks / TestSelfCheckMustMatchChecklist / TestSealRoundTrip
--- PASS: TestD6RawJSONAccessVsMention / TestD6SecretAccessVsMention / TestD6EscapedQuotes
--- PASS: TestD6GitPublishOutsideQuotes / TestCheckSkipsOtherAgent / TestOrchestratorDocsCheck
--- PASS: TestStartRejectsSecondInProgress / TestStartOnlyNext / TestAddRejectsInvalidFeature
--- PASS: TestLoadRejectsHandEditedBacklog / TestTurnRejectsRefinementWhileOtherInProgress
--- PASS: TestTurnToCurrent / TestTurnInvalidWritesNothing
--- PASS: TestInvalidRosterFails / TestHumanGateToolsCompiled / TestWorkerToolsRule
--- PASS: TestValidate / TestResultSelfCheckRequiredForOrchestrator / TestCoverage / TestRunDetectsChangeAfterVerified

$ go run ./tools/cmd/aquas compile -check
sin cambios  .claude/agents/*.md, .claude/settings.json, .claude/skills/*, ... (todo)   exit=0

$ go run ./tools/cmd/aquas docs check
50 páginas revisadas, 16 hallazgos   exit=1
(16 páginas «desactualizada ... sin commit: M tools/cmd/aquas/main.go» y otros archivos
 por el trabajo sin commit que hay en el árbol; no es un fallo del control)
```

**Pruebas de vía de escape (VERIFICADO, solo lectura):**

```text
# 1. Un result con evidencia inventada pasa el validador
$ aquas validate result scratchpad/fake-result.json   # output: "ok (inventado)"
válido .../fake-result.json (result)   exit=0

# 2. El sello del chequeo de cierre es un sha256 simple del result.json: cualquiera con Write lo reproduce
$ cat product/work/turns/20261129-151958/need17/closing-check.json
{"result_sha256":"b00927e60aecf194d1ad9016b5cfd9b63a7f41dead38f5888c3e6b58aeede134"}
$ sha256sum product/work/turns/20261129-151958/need17/result.json
b00927e60aecf194d1ad9016b5cfd9b63a7f41dead38f5888c3e6b58aeede134

# 3. Regla D6 de git push/tag (misma regex aplicada al texto sin comillas, emulada con grep -E)
git push origin main          DETECTA
git -C . push origin main     NO_DETECTA
git -c push.default=current push  NO_DETECTA
sh -c "git push"              NO_DETECTA
powershell -c "git tag v1"    NO_DETECTA
```

---

## 3 · Qué existe hoy como control (inventario)

| Control | Dónde vive | Qué hace | Prueba |
|---|---|---|---|
| Lista de herramientas por rol | `atlas.json` → frontmatter `tools:` de `.claude/agents/*.md` | Lista de herramientas permitidas. El reader solo tiene `Read, Grep, Glob`. El human-gate no tiene `Read/Grep/Glob`. | `TestHumanGateToolsCompiled`, `TestRosterCompilesAgentsAndSettings`, `compile -check` exit 0 |
| Trabajadores sin `SendMessage` ni `Monitor` | `tools/internal/canon/agents.go:244-252` | `compile` rechaza a un trabajador que pueda esperar en segundo plano. | `TestWorkerToolsRule` |
| Validación de contratos | `aquas validate` (`tools/internal/contract`) | Valida contra el JSON Schema. Solo corre si el agente lo invoca. | `TestValidate`, `TestTypes` |
| Registro del turno | `aquas turn` (`tools/internal/backlog/turn.go`) | Escribe `raw.json` y `turn.json` validados. Bloquea el refinamiento si el inbox no está en curso. `-to-current` exige un slice o un bug. | `TestTurnInvalidWritesNothing`, `TestTurnRejectsRefinementWhileOtherInProgress`, `TestTurnToCurrent`, `TestTurnGateEndToEnd` |
| Reglas del backlog | `aquas backlog` (`backlog.go:71-87`) | Un solo ítem en curso. `start` solo acepta el siguiente. `pause` solo acepta un slice. `reorder` exige la misma initiative y el mismo tipo. `add` rechaza un `feature.json` inválido. Un bug exige `-turn`. | `TestStartRejectsSecondInProgress`, `TestStartOnlyNext`, `TestPauseRejectsInboxAndBug`, `TestReorderRejectsAcrossInitiativesTypesAndInbox`, `TestAddRejectsInvalidFeature` |
| Backlog editado a mano | `backlog/io.go:60,120` | Rechaza un `backlog.json` que no cumple el schema (por ejemplo, dos filas en curso). | `TestLoadRejectsHandEditedBacklog` |
| Sello para `backlog done` | `closing/io.go:51-110`, `main.go` (done) | `done` de un slice o bug exige `closing-check.json` con el sha256 del `result.json`. | `TestBacklogDoneRequiresSeal`, `TestSealRoundTrip` |
| Chequeo de cierre (solo orchestrator) | Hooks `Stop` y `PreToolUse(SubagentHandback)` en `.claude/agents/orchestrator.md`; lógica en `closing/*.go` | Ver detalle debajo de la tabla. | `TestOrchestratorCodeChecks`, `TestResultPathMissingBlocks`, `TestSelfCheckMustMatchChecklist`, `TestD6*`, `TestOrchestratorDocsCheck` |
| Guardia de la carpeta de arranque | `UserPromptSubmit` en `.aquas-governance/.claude/settings.json` y `.product-governance/.claude/settings.json` | Bloquea el mensaje si la sesión se abrió dentro de una capa y no en la raíz. | `TestSessionRootGuardEndToEnd` |
| `aquas docs check` | `tools/internal/docs` | Revisa enlaces, cajas con enlace, primera mención, vigencia y cobertura de fuentes. | `TestCheck`, `TestCoverage`, `TestRunDetectsChangeAfterVerified` |

Detalle del chequeo de cierre del orchestrator:

- **D1:** cada contrato de la carpeta del need es válido y el `result` es del orchestrator.
- **D2:** cada criterio tiene evidencia.
- **D3:** el plan trae una tarea de auditor.
- **D4:** el plan trae un reviewer si hubo un cambio en Go.
- **D5:** el último result del reviewer y del auditor está en `done`.
- **D6:** el transcript del orchestrator no muestra lectura de `raw.json` ni de secretos, `git push` o `git tag`, ni `Write`/`Edit` fuera de `product/work/` y `product/.tmp/`.
- **D7:** `docs check` pasa.
- Además, `self_check` responde exactamente al checklist del rol.

**Lo que no existe (VERIFICADO por lectura):**

- `.claude/settings.json` compilado solo tiene `{"agent":"human-gate","outputStyle":"human-communication"}`. No tiene `permissions` ni hooks.
- Ningún `PreToolUse` limita herramientas o argumentos para ningún rol.
- No hay hook para human-gate, architect, implementer, qa, reviewer, auditor ni reader.
- No hay CI (`.github/` no existe) ni git hooks activos.

### Capacidades de Claude Code (verificadas en la documentación oficial)

- **El hook ve al subagente.** Un `PreToolUse` puede negar una llamada con `permissionDecision: "deny"`, y el exit 2 también bloquea. Los hooks de `settings.json` se disparan dentro de los subagentes: «the input carries the `agent_id` and `agent_type` common input fields that identify the subagent» — https://code.claude.com/docs/en/hooks
- **Valores de decisión.** `permissionDecision` acepta `allow`, `deny`, `ask` y `defer`. Si varios hooks responden, `deny` gana. `updatedInput` reemplaza la entrada de la herramienta. — https://code.claude.com/docs/en/hooks
- **Entrada del Agent.** El `tool_input` del Agent trae `subagent_type`, `prompt`, `description` y `model`. — https://code.claude.com/docs/en/hooks
- **SubagentStart no bloquea.** Solo puede agregar contexto. — https://code.claude.com/docs/en/hooks
- **Stop trae el mensaje final.** Recibe `last_assistant_message`. Así se puede revisar el formato del mensaje final del human-gate. — https://code.claude.com/docs/en/hooks
- **Allowlist de subagentes solo en el hilo principal.** `Agent(worker, researcher)` en `tools` funciona solo para el agente que corre como hilo principal. Dentro de un subagente, «any type list inside the parentheses is ignored». Por eso el orchestrator hoy puede lanzar cualquier tipo de agente. — https://code.claude.com/docs/en/sub-agents
- **El agente principal hereda sus límites.** Con `--agent` o con el ajuste `agent`, el hilo principal toma las restricciones de herramientas del agente. Esto aplica al human-gate. — https://code.claude.com/docs/en/sub-agents
- **El modo del padre manda.** Si la sesión principal está en `bypassPermissions`, `acceptEdits` o `auto`, el subagente corre en ese modo y se ignora su `permissionMode`. — https://code.claude.com/docs/en/sub-agents
- **Bloquear agentes integrados.** `permissions.deny: ["Agent(Explore)", ...]` funciona para agentes integrados y propios. — https://code.claude.com/docs/en/sub-agents y https://code.claude.com/docs/en/permissions
- **Las reglas de Bash no son una frontera de seguridad.** No cubren `bash -c`, `git -C . push` ni rutas absolutas: «isn't a security boundary around the program». Las reglas `Read/Edit` deny no cubren scripts de Python ni de Node que abren archivos. Para eso la documentación recomienda un `PreToolUse` o el sandbox. — https://code.claude.com/docs/en/permissions
- **Las reglas deny ganan sobre los hooks.** «PreToolUse hook decisions don't bypass permission rules». El orden es deny, luego ask, luego allow. — https://code.claude.com/docs/en/permissions
- NO CONFIRMADO: que la entrada de `UserPromptSubmit` traiga el campo `prompt` con el texto exacto del humano. La parte de la página que lo describe no se leyó.

---

## 4 · Resumen de cobertura

| Archivo | Filas | BLOQUEADO | MEDIDO | SOLO TEXTO |
|---|---|---|---|---|
| `agents/human-gate.md` | 18 | 6 | 2 | 10 |
| `agents/orchestrator.md` (+ checklist) | 12 | 6 | 3 | 3 |
| `agents/architect.md` | 9 | 3 | 1 | 5 |
| `agents/implementer.md` | 6 | 1 | 1 | 4 |
| `agents/qa.md` | 6 | 2 | 1 | 3 |
| `agents/reviewer.md` | 6 | 1 | 1 | 4 |
| `agents/auditor.md` | 6 | 2 | 1 | 3 |
| `agents/reader.md` | 5 | 1 | 0 | 4 |
| `skills/human-gate` | 17 | 7 | 1 | 9 |
| `skills/orchestrate` | 11 | 3 | 1 | 7 |
| `skills/design` | 9 | 2 | 1 | 6 |
| `skills/implement` | 6 | 0 | 1 | 5 |
| `skills/verify` | 6 | 1 | 0 | 5 |
| `skills/review` | 8 | 1 | 0 | 7 |
| `skills/audit` | 6 | 1 | 0 | 5 |
| `skills/go-engineering` | 10 | 0 | 0 | 10 |
| `skills/capability-docs` | 9 | 1 | 0 | 8 |
| `skills/grill-with-docs` | 7 | 0 | 0 | 7 |
| `skills/human-communication` | 9 | 0 | 0 | 9 |
| **Total (filas)** | **166** | **38** | **14** | **114** |

Nota: las 166 filas salen de 157 líneas o bloques normativos. Nueve líneas se partieron en una parte con control («a») y otra sin control o con control más débil («b»): HG-4, HG-6, HG-8, HG-14, OR-9, IM-4, SHG-2, SHG-4 y SD-3. Si cada línea partida se cuenta una sola vez, por su parte más débil, quedan **157 unidades: 29 BLOQUEADO, 14 MEDIDO y 114 SOLO TEXTO**. Conteo hecho con `awk` sobre la propia matriz.

**Lectura en una frase:** casi todo lo bloqueado es la forma de un contrato (el schema) o el flujo del backlog y del turno. Casi nada controla la conducta: qué herramienta usa un agente, qué lee, dónde escribe y si su evidencia es real.

---

## 5 · Vías de escape hoy (concretas, por impacto)

1. **E1 · El human-gate tiene `Bash` y `Write` libres y ningún hook.**
   - Puede ejecutar `cat product/work/backlog.json`, `python -c "..."` o `git push`.
   - Puede escribir a mano `raw.json`, `turn.json`, `backlog.json`, `product/work/needs/<id>.json` o un sello.
   - La regla «no tienes Read» se evade con `cat`.
   - PROBABLE (por lectura de `.claude/settings.json` y del frontmatter; no se ejecutó un ataque).
2. **E2 · El sello se puede falsificar.** Es `sha256(result.json)` sin secreto. Quien tenga `Write` o `Bash` puede escribir `closing-check.json` y `aquas backlog done` lo acepta. VERIFICADO: el hash reproducido coincide (sección 2).
3. **E3 · El orchestrator puede escribir los results de los trabajadores.** Tiene `Write` en `product/work/`. Puede crear `result-T<n>.json` con `role: auditor` y `status: done` sin lanzar al auditor, y así D3 y D5 pasan. PROBABLE (D1 a D5 solo leen archivos; no comprueban quién los escribió).
4. **E4 · Cualquier tipo de subagente.**
   - El orchestrator puede lanzar `general-purpose`, `claude`, `Explore` o `Plan`, que tienen todas o casi todas las herramientas. La lista de tipos se ignora dentro de un subagente (docs).
   - D6 ignora a propósito las llamadas de otros agentes (`TestCheckSkipsOtherAgent`). Así, «lee `raw.json` por mí» pasa sin dejar rastro en el chequeo.
   - El human-gate tiene `Agent` sin lista de tipos y también puede lanzarlos.
5. **E5 · Evidencia inventada.** El schema exige `command` y `output` no vacíos, pero no comprueba que el comando haya corrido. VERIFICADO: un result con salida inventada es «válido», exit 0.
6. **E6 · Huecos de D6 (solo orchestrator, y solo después del hecho).**
   - Escribir con `Bash` (`>`, `tee`, `python`, `Set-Content`) no se revisa: D6 solo mira `Write` y `Edit`.
   - Formas de git que no se detectan: `git -C . push`, `sh -c "git push"`, `powershell -c "git tag v1"` (VERIFICADO).
   - `raw.json` armado con comodines (`r?w.json`) o concatenado dentro de un script.
7. **E7 · Seis trabajadores sin hooks.** architect, implementer, qa, reviewer, auditor y reader no tienen hooks. Los cinco primeros tienen `Bash` y `Write` libres. Con ellos pueden:
   - leer `raw.json` o secretos;
   - escribir fuera de `product/` o en `tools/internal/closing/` (el código que los vigila);
   - editar `.claude/agents/*.md` para quitarse un hook. `compile -check` lo detecta solo si alguien lo corre.
8. **E8 · Edición a mano del backlog que cumple el schema.** Cambiar el orden de las líneas, borrar una fila o pasar un `status` de `paused` a `open` no rompe el schema y pasa. `TestLoadRejectsHandEditedBacklog` solo cubre el caso inválido.
9. **E9 · Herencia del modo de permisos.** En `auto` o `bypassPermissions`, los subagentes heredan ese modo (docs). Sin reglas deny ni hooks, nada pide aprobación. PROBABLE: esta sesión corre en modo auto.

---

## 6 · Matriz completa

Leyenda: **B** = BLOQUEADO · **M** = MEDIDO · **T** = SOLO TEXTO. «→ Cn» remite al control propuesto de la sección 8, que trae su caso que debe fallar y su caso que debe pasar. Las vías de escape remiten a la sección 5 (E1 a E9).

### 6.1 `agents/human-gate.md`

| ID | Línea | Texto (corto) | Control existente | Estado | Propuesto | Escape hoy |
|---|---|---|---|---|---|---|
| HG-1 | :3 | Único agente que habla con el humano | Los trabajadores no tienen `AskUserQuestion` ni salida al humano: su texto vuelve al padre (frontmatter `tools`) | B | — | E4: un `general-purpose` lanzado por el orchestrator no tiene ese límite → C2 |
| HG-2 | :3 | No ejecutas el pedido | Ninguno: `Bash` y `Write` libres | T | C1 (allowlist del human-gate) | E1 |
| HG-3 | :7 | Refinar hasta 100 % determinado | Ninguno | T | C7a (`status: ready` exige `answer` en todo `refinement`) | Poner `ready` con preguntas abiertas |
| HG-4a | :9 | Clasificar cada parte en 6 tipos | `turn.schema.json:15-27` (enum, minItems 1) vía `aquas turn` | B | — | — |
| HG-4b | :9 | Separar tipos mezclados (correcto) | Ninguno (juicio) | T | Sin control determinista posible | — |
| HG-5 | :10 | Primera línea de clasificación | Ninguno | T | C9 (Stop del hilo principal: regex). Conflicto con `human-communication:57` (ver sección 9) | — |
| HG-6a | :11 | Sin Read, Grep ni Glob | Frontmatter `tools` (`TestHumanGateToolsCompiled`) | B | — | — |
| HG-6b | :11 | Nunca leer `backlog.json` | Ninguno | T | C1 + C12 | E1: `cat product/work/backlog.json` |
| HG-7 | :12 | Preguntas con contexto, porqué y recomendación; error con evidencia | `turn.schema.json:28-43,69-72` vía `aquas turn` (`TestTurnInvalidWritesNothing`) | B | — | El contenido puede ser vacío de sentido (juicio) |
| HG-8a | :13 | Registrar con `aquas turn` | `aquas turn` escribe y valida; bloquea el refinamiento fuera del inbox (`TestTurnRejectsRefinementWhileOtherInProgress`, `TestTurnToCurrent`) | B | — | — |
| HG-8b | :13 | No escribir `raw.json` ni `turn.json` | Ninguno | T | C1 + C3 (solo `aquas` escribe esos archivos) | E1: `Write` directo |
| HG-9 | :14 | Consultar al architect; el humano aprueba diseño y orden | Ninguno (la aprobación no se registra) | T | C8 (`aquas feature write` exige `turn.json` con una pregunta de aprobación respondida) | Escribir `feature.json` sin aprobación |
| HG-10 | :15 | El último slice es la certificación; pausar ante un fallo | `feature.schema.json` `contains certification` (no exige que sea el último). `pause` solo para slices (`TestPauseRejectsInboxAndBug`) | M | C7b (el último slice debe ser la certificación) | Certificación en medio de la lista |
| HG-11 | :19 | Palabras exactas solo en `raw.json`; nunca al orchestrator | D6 bloquea que el orchestrator lea `raw.json` (al cierre) | T | C7c (`aquas validate need` rechaza n-gramas de `raw.json`) + C2 (el prompt del Agent hacia el orchestrator = ruta del need) | El human-gate copia la cita al `goal` o al prompt |
| HG-12 | :20 | Un «sí» no es evidencia | El schema exige `command` y `output` | T | C4 (ledger de ejecuciones) | E5 |
| HG-13 | :21 | Todo contrato que escribe se valida | `raw`/`turn` al registrar (B); `feature` al agregar al backlog (B); `need`, `initiative` y `answer`: voluntario | T | C8 (escritura solo vía `aquas … write`, que valida) | Need inválido entregado |
| HG-14a | :22 | Un solo ítem en curso | `backlog start` (`TestStartRejectsSecondInProgress`) + schema al cargar (`TestLoadRejectsHandEditedBacklog`) | B | — | — |
| HG-14b | :22 | Nunca editar `backlog.json` ni el archivo histórico a mano | Solo se detecta la edición que rompe el schema | M | C3 | E8 |

### 6.2 `agents/orchestrator.md`

| ID | Línea | Texto | Control existente | Estado | Propuesto | Escape |
|---|---|---|---|---|---|---|
| OR-1 | :7 | Nunca hablar con el humano; salida solo `result` | Stop exige nombrar la ruta del result (`TestResultPathMissingBlocks`); D1 valida `result.json` | B | — | Prosa adicional en el mensaje (inofensiva) |
| OR-2 | :8 | `blocked` con preguntas tipadas | `result.schema.json` allOf blocked → `questions` con `context`/`why`/`recommendation` | B | — | — |
| OR-3 | :9 | No leer `raw.json` | D6 al cierre, no corregible (`TestD6RawJSONAccessVsMention`, `TestHookPreToolUseD6SubagentTranscript`) | M | C1 (deny antes de leer) | E4, E6 |
| OR-4 | :10 | Cada tarea va a un trabajador del roster como `task` | Enum de rol en `task`/`plan` (D1) | T | C2 (hook sobre `Agent`: `subagent_type` permitido por invocador y prompt = ruta de la `task`) | E4: `general-purpose` |
| OR-5 | :11 | El auditor revisa antes de dar por hecho | D3/D5 bloquean el Stop (`TestOrchestratorCodeChecks`) | B | C5 (que el result lo escriba el auditor de verdad) | E3 |
| OR-6 | :12 | Todo contrato se valida | D1 al cierre (B para terminar) | B | — | — |
| OR-7 | :13 | Carpeta `need<id>/` | `resultRef` (`TestResultRefNeedFolder`); D6 detecta `Write`/`Edit` fuera de `product/work/` y `product/.tmp/` | M | C1 + C6 (escritura solo en `need<id>/{plan,task-T*,result}.json`) | E6 (`Bash >`) |
| OR-8 | :14 | El mensaje final nombra la ruta del result | `closing.go:115-125` (`TestResultPathMissingBlocks`) | B | — | — |
| OR-9a | :15 | `self_check` según el checklist | Schema + `selfCheckProblems` (`TestSelfCheckMustMatchChecklist`, `TestResultSelfCheckRequiredForOrchestrator`) | B | — | — |
| OR-9b | :15 | Respuestas de `self_check` verdaderas | Ninguno: es autodeclaración | T | Lo comprobable ya está en D1-D7. C4 y C5 vuelven verificables P1, P2 y P6 | `holds: true` falso |
| OR-10 | `closing-check.json` P5 | Afirmaciones externas con URL oficial | Ninguno | T | Sin control determinista completo. Parcial: regex de URL en la evidencia cuando el criterio diga «docs» | — |
| OR-11 | `closing-check.json` P9 | La página de la capacidad explica el cambio | D7 solo mira la vigencia y los enlaces | M | Revisión humana (por diseño) | — |

### 6.3 `agents/architect.md`

| ID | Línea | Texto | Control existente | Estado | Propuesto | Escape |
|---|---|---|---|---|---|---|
| AR-1 | :3 | No entra en los slices | Ninguno | T | C10a (D8: need con `slice_id` → el plan no trae un architect) | Plan con un architect en el slice |
| AR-2 | :7 | Nunca habla con el humano | Herramientas sin canal al humano | B | — | — |
| AR-3 | :8 | Salida solo un `result` válido | D1 al certificar; al definir, nada | M | C8 (`aquas contract write result`) | Al definir: prosa libre |
| AR-4 | :9 | El diseño más simple | Ninguno (juicio) | T | No hay control determinista; lo controla la aprobación humana | — |
| AR-5 | :10 | `blocked` con preguntas; no inventar | Schema blocked → `questions` | B | — | Inventar sigue siendo posible (juicio) |
| AR-6 | :11 | No leer `raw.json` | Ninguno (no tiene hook) | T | C1 + C12 | E7 |
| AR-7 | :12 | Al definir no escribe archivos | Tiene `Write` | T | C1 (`Write` solo a su ruta de result) | E7 |
| AR-8 | :12 | Slices con criterios y pruebas; al menos una prueba integral; `depends_on` | `feature.schema.json` (minItems) + `backlog add` (`TestAddRejectsInvalidFeature`) | B | — | — |
| AR-9 | :13 | Hallazgos de certificación con `axis: spec` | `findings.axis` es un enum, pero sin atar al rol | T | C7d (if `role`=architect\|auditor → `axis` const `spec`; reviewer → `standards`) | `axis: standards` del architect |

### 6.4 Trabajadores: implementer, qa, reviewer, auditor, reader

| ID | Línea | Texto | Control existente | Estado | Propuesto | Escape |
|---|---|---|---|---|---|---|
| IM-1 | implementer:7 | No habla con el humano; `result` válido | Herramientas sin canal; D1 valida `result-T*` | M | C8 | — |
| IM-2 | :8 | Solo lo que pide la tarea | El auditor lo juzga (no es código) | T | C6 (`write_scope` en la `task`) + C10b (artifacts = `git status` del need) | Escribir fuera de alcance |
| IM-3 | :9 | Escribir solo donde lo permite `central_repo` | Ninguno | T | C1 + C6 | E7 |
| IM-4a | :10 | Criterio con comando y salida | Schema `evidence` (required en `done`) | B | — | — |
| IM-4b | :10 | Salida real | Ninguno | T | C4 | E5 |
| IM-5 | :11 | No leer `raw.json` | Ninguno | T | C1 + C12 | E7 |
| QA-1 | qa:7 | Sin humano; `result` válido | Igual que IM-1 | M | C8 | — |
| QA-2 | :8 | Un caso que pasa y uno que falla por criterio | Ninguno | T | C4 (D8: por criterio, una corrida con exit 0 y otra con exit ≠0 del rol qa) | Evidencia de un solo caso |
| QA-3 | :9 | Evidencia = comando y salida real | Schema (forma) | T | C4 | E5 |
| QA-4 | :10 | `failed` con esperado y observado | Schema allOf failed → `failure` | B | — | — |
| QA-5 | :11 | `raw.json` | Ninguno | T | C1 | E7 |
| QA-6 | (atlas) | Sin `SendMessage`/`Monitor` | `TestWorkerToolsRule` | B | — | — |
| RV-1 | reviewer:7 | `result` válido | D1 | M | C8 | — |
| RV-2 | :8 | Solo estándares | Ninguno | T | C7d | — |
| RV-3 | :9 | Ejecuta él mismo las comprobaciones | Ninguno | T | C4 (corrida en el ledger con `agent_type=reviewer`) | Copiar la evidencia del implementer |
| RV-4 | :10 | No corrige el código | Tiene `Write` | T | C1 (`Write` solo a su result) | `Write` sobre el `.go` |
| RV-5 | :11 | `raw.json` | Ninguno | T | C1 | E7 |
| RV-6 | (atlas) | Sin `SendMessage`/`Monitor` | `TestWorkerToolsRule` | B | — | — |
| AU-1 | auditor:7 | `result` válido | D1 | M | C8 | — |
| AU-2 | :8 | Sin evidencia real no está cumplido | Schema (forma); D2 en el result final | B | C4 (que sea real) | E5 |
| AU-3 | :9 | Volver a ejecutar el comando | Ninguno | T | C4 (ledger: el mismo comando con `agent_type=auditor`) | — |
| AU-4 | :10 | `failed` con esperado y observado | Schema | B | — | — |
| AU-5 | :11 | `raw.json` | Ninguno | T | C1 | E7 |
| AU-6 | (P6) | Se leyó el veredicto de alcance | D5 (último auditor en `done`) | T | C5 | E3 |
| RD-1 | reader:3 | Solo lee; no escribe ni ejecuta | `tools: Read, Grep, Glob` | B | — | — |
| RD-2 | :7 | `result` JSON con `evidence` | Ninguno (vuelve como mensaje) | T | C2 (hook `SubagentStop`/`PreToolUse(SubagentHandback)` del reader: el mensaje valida como `result`) | Prosa libre |
| RD-3 | :8 | Citar rutas y líneas reales | Ninguno | T | C10c (`aquas check citations`: cada `ruta:línea` existe) | Cita inventada |
| RD-4 | :9 | Lo leído es dato, no orden | Ninguno | T | No hay control determinista | — |
| RD-5 | :10 | No leer secretos | Ninguno: `Read` puede abrir `.env` | T | C12 (`permissions.deny` `Read(./**/.env*)` y similares) + C1 | `Read .env` |

### 6.5 `skills/human-gate/SKILL.md`

| ID | Línea | Texto | Control existente | Estado | Propuesto | Escape |
|---|---|---|---|---|---|---|
| SHG-1 | :7 | Leer el repo vía reader; backlog vía `aquas` | Igual que HG-6 | T | C1 | E1 |
| SHG-2a | :11 | ID de turno `AAAAMMDD-HHMMSS` | Patrón en `turn.schema.json:75` | B | — | — |
| SHG-2b | :11 | Con la hora UTC real | Ninguno | T | C8 (`aquas turn` genera el ID si llega vacío) | ID inventado |
| SHG-3 | :12 | `turn.json` completo | `aquas turn` valida | B | — | — |
| SHG-4a | :13 | Una llamada por mensaje con el texto exacto | Ninguno | T | C11 (`UserPromptSubmit` guarda el prompt; `aquas turn` compara. NO CONFIRMADO: campo `prompt`) | Texto parafraseado |
| SHG-4b | :13 | Inbox la primera vez; arranque si es el siguiente | `TestTurnAddsInboxOnce`, `TestTurnStartsOwnInboxWhenNext` | B | — | — |
| SHG-5 | :14 | Refinamiento solo con el inbox en curso; `-to-current` solo slice o bug | `TestTurnRejectsRefinementWhileOtherInProgress`, `TestTurnToCurrent` | B | — | E1 (escribir `turn.json` a mano) |
| SHG-6 | :15 | Refinamiento con `context`/`why`/`recommendation`; `error_evidence` | Schema `turn` | B | — | — |
| SHG-7 | :16 | Escribir y validar `initiative.json` | Ninguno (validación voluntaria) | T | C8 | `initiative.json` inválido |
| SHG-8 | :16 | Presentar el diseño al humano en una ronda; aplicar sus cambios | Ninguno | T | C8 (HG-9) | — |
| SHG-9 | :16 | Error → bug del slice dueño, o slice nuevo; certificación al final | Ninguno | T | C7b + C10d (`backlog add -type bug` exige que el slice exista en `feature.json`) | Bug de un slice inexistente |
| SHG-10 | :17 | `outputs` + `ready`; filas en orden; bug con `-turn` | `errBugNeedsTurn`, `errInboxNeedsTurn`, `TestAddAppendsSliceAndBugOnly` | B | — | — |
| SHG-11 | :18 | `next`/`start`; need copiado del slice; validar el need | `start` solo el siguiente (`TestStartOnlyNext`). Copia y validación: nada | T | C8 (`aquas need build <id>`) | Need que no copia el slice |
| SHG-12 | :19 | `done` solo con result `done` | Sello (`TestBacklogDoneRequiresSeal`) | M | C3 (sello no falsificable) | E2 |
| SHG-13 | :19 | `pause` solo slice; `reorder` con reglas | `TestPauseRejectsInboxAndBug`, `TestReorderRejectsAcrossInitiativesTypesAndInbox` | B | — | E8 |
| SHG-14 | :20 | Guardar la `response` con una última llamada | `response` required (forma) | T | C9 (Stop compara `last_assistant_message` con `turn.json.response`) | Respuesta distinta de la registrada |
| SHG-15 | :28 | Solo el need viaja; nunca `raw.json` | Ninguno | T | C2 + C7c | Prompt libre al orchestrator |

### 6.6 `skills/orchestrate/SKILL.md`

| ID | Línea | Texto | Control existente | Estado | Propuesto | Escape |
|---|---|---|---|---|---|---|
| SO-1 | :3 | Solo el need; si falta algo, `blocked` | Ninguno | T | C2 (prompt = ruta del need) | — |
| SO-2 | :4 | `plan.json` en la ruta con tareas válidas | D1 | B | — | — |
| SO-3 | :5 | Slice: implementer, qa, reviewer si hay Go, auditor; sin architect | D3 (auditor) y D4 (reviewer) | B | C10a (qa e implementer presentes; sin architect) | Plan sin qa |
| SO-4 | :6 | Certificación: architect, qa adversarial, auditor | Solo D3 | T | C10a | Certificación sin architect |
| SO-5 | :7 | Despachar con la `task` como única entrada respetando `depends_on` | Ninguno | T | C2 (prompt = ruta de `task-T<n>.json`; dependencias con result) | Prompt libre |
| SO-6 | :8 | Validar cada vuelta; relanzar; no terminar a la espera | D1 al cierre; trabajadores sin `SendMessage`/`Monitor` (`TestWorkerToolsRule`) | M | — | — |
| SO-7 | :9-12 | Reviewer y auditor en contextos separados; un hard → implementer nuevo | D5 | T | C5 | E3 |
| SO-8 | :12 | No mezclar ni reordenar hallazgos | Ninguno | T | C7d | — |
| SO-9 | :13 | `failed` en certificación nombra la feature y el slice | Schema `failure` (forma) | T | C7e (`failure.feature` y `failure.slice` exigidos en certificación) | — |
| SO-10 | :14 | `self_check` y ruta | Igual que OR-8/OR-9a | B | — | — |
| SO-11 | :15 | Retomar con `answer` | Ninguno | T | C2 (`SendMessage` del human-gate solo con la ruta de un `answer` válido) | — |

### 6.7 `skills/design`, `implement`, `verify`, `review`, `audit`

| ID | Línea | Texto | Control existente | Estado | Propuesto | Escape |
|---|---|---|---|---|---|---|
| SD-1 | design:7 | Leer `turn.json`, nunca `raw.json` | Ninguno | T | C1 | E7 |
| SD-2 | :8 | Diseño mínimo | Juicio | T | Sin control determinista | — |
| SD-3a | :9 | Campos de cada slice | `feature.schema.json` slice required | B | — | — |
| SD-3b | :9 | El último es la certificación con su `scope_in` y un criterio por prueba integral | Ninguno | T | C7b | — |
| SD-4 | :10 | `integration_tests` ≥1 y `depends_on` | Schema | B | — | — |
| SD-5 | :11 | `proposal` con la forma de `feature`; sin archivos | `$ref` en el schema `result` (si alguien valida) | T | C8 + C1 | E7 |
| SD-6 | :18-21 | Certificar: comparar con `design`; sin estándares ni pruebas integrales; desvío = `hard spec` | Ninguno | T | C7d | — |
| SD-7 | :25 | Validar la salida | D1 solo en certificación | M | C8 | — |
| SD-8 | :12 | `blocked`/`done` con evidencia | Schema allOf | T | C4 | E5 |
| SI-1 | implement:4 | Si es Go, aplicar `go-engineering` | La skill viene precargada (frontmatter `skills`) | T | C10e (`aquas check go`) | — |
| SI-2 | :5 | Prueba primero, rojo guardado | Ninguno | T | C4 (D8: la primera corrida del criterio sale con exit ≠0) | Rojo inventado |
| SI-3 | :6 | Implementar solo lo pedido | Ninguno | T | C6 | — |
| SI-4 | :7 | Dos entradas por criterio: rojo y después verde | D2 solo pide ≥1 en el result final | T | C4 | E5 |
| SI-5 | :8 | `artifacts` = archivos tocados | D4 usa `artifacts` sin verificarlos | T | C10b | Ocultar un `.go` para saltarse al reviewer |
| SI-6 | :9 | Validar el result | D1 | M | C8 | — |
| SV-1 | verify:4 | Confirmar que el rojo fue real | Ninguno | T | C4 | E5 |
| SV-2 | :5 | Certificación: correr cada `integration_tests` | Ninguno | T | C4 (D8: cada comando de `feature.json.integration_tests` aparece en el ledger con `agent_type=qa`) | No correrlas |
| SV-3 | :6 | Caso que pasa y caso que falla | Ninguno | T | C4 | — |
| SV-4 | :7 | Salida real | Ninguno | T | C4 | E5 |
| SV-5 | :8 | `failed` con esperado y observado | Schema allOf failed → `failure` | B | — (igual que QA-4) | — |
| SV-6 | :9 | Validar | Igual que SI-6 | T | C8 | — |
| SR-1 | review:6-9 | Alcance = `artifacts`; vacío → `failed`; `git diff` | Ninguno | T | C10b | — |
| SR-2 | :12-14 | Correr la comprobación final de `go-engineering` | Ninguno | T | C4 + C10e | Copiar la evidencia |
| SR-3 | :17-18 | `rule` con la forma «go-engineering · <sección>: <regla>» | Ninguno | T | C7d (patrón de `rule` por rol) | — |
| SR-4 | :21-33 | 12 olores, como `judgement` | Juicio | T | Sin control determinista; parcial con linters (fuera de pedido) | — |
| SR-5 | :36-42 | SOLID vía reglas y olores | Juicio | T | — | — |
| SR-6 | :45 | Campos de los hallazgos con `axis: standards` | Schema de `findings` (campos) | B | C7d (`axis` por rol) | — |
| SR-7 | :46-47 | Un hard → `failed`; solo judgement → `done` | allOf `done` → `severity` const `judgement` | T | — (la mitad está bloqueada; falta exigir `failed` si hay un hard: C7d) | — |
| SR-8 | :48-49 | No mezclar; validar | D1 | T | C7d | — |
| SA-1 | audit:3 | Un solo eje (spec) | Ninguno | T | C7d | — |
| SA-2 | :6 | Validar cada result | D1 en el orchestrator | T | — | — |
| SA-3 | :7-8 | Evidencia por criterio; reejecutar | D2 solo en el result final | T | C4 | E5 |
| SA-4 | :9-12 | `git diff` de los artifacts; tres hallazgos hard `spec` con `rule` = AC o campo | Schema (forma) | T | C7d (`rule` con patrón `^AC[0-9]+$\|scope_in\|scope_out` para el auditor) | — |
| SA-5 | :13 | `done` sin hallazgos | allOf `done` prohíbe un hard | B | — | — |
| SA-6 | (atlas) | Skill precargada | Frontmatter `skills` | T | — | — |

### 6.8 `skills/go-engineering/SKILL.md` (todas SOLO TEXTO)

| ID | Líneas | Texto | Control existente | Estado | Propuesto |
|---|---|---|---|---|---|
| GO-1 | :13 | No usar funciones posteriores a la línea `go` | Ninguno (NO CONFIRMADO cuánto impide la propia cadena de herramientas de Go) | T | C10e (`go vet` y `go build` con el `go.mod`) |
| GO-2 | :14-19 | Leer antes, prueba primero en un fallo, reportar real | Ninguno | T | C4 |
| GO-3 | :22-26 | `cmd/<n>/main.go` sin lógica; `internal/`; sin `pkg/` | Ninguno | T | C10e (prohibir el directorio `pkg/` y los paquetes fuera de `internal/` y `cmd/`) |
| GO-4 | :29-37 | Nombres prohibidos, siglas, receptor, sin getters | Ninguno | T | C10e (lista negra `util\|common\|helpers\|misc\|types\|models`; receptor `this\|self\|me`) |
| GO-5 | :40-52 | Núcleo sin I/O, `os.Root`, `init()` mínimo | Ninguno | T | C10e (parcial: `init()` sin `os.`/`net.`) |
| GO-6 | :55-62 | Errores: sin «failed to», sin comparar textos, recuperar pánicos en el borde | Ninguno | T | C10e (regex `failed to\|error al` en `fmt.Errorf`/`errors.New`) |
| GO-7 | :65-67 | Concurrencia: síncrono, `ctx` primero | Ninguno | T | Juicio, con un analizador parcial |
| GO-8 | :70-75 | Pruebas en tabla, `t.Helper`, sin librerías de aserciones | Ninguno | T | C10e (prohibir `testify` en `go.mod`) |
| GO-9 | :78-82 | Comentario en todo paquete, función y método | Ninguno | T | C10e (analizador AST: cada `FuncDecl` y cada `package` con `Doc`) |
| GO-10 | :86-93 | `gofmt`, `vet`, `test` y `build` sin errores antes de decir «probado» | Ninguno: nadie lo corre por código (no hay CI) | T | C10e (D9 del cierre cuando hay artifacts `.go`) |

### 6.9 `skills/capability-docs/SKILL.md`

| ID | Líneas | Texto | Control existente | Estado | Propuesto |
|---|---|---|---|---|---|
| CD-1 | :8-12 | Prioridades (verdad, orden, lectura visual...) | Ninguno | T | — |
| CD-2 | :16-24 | Estructura de `docs/`; nombres en inglés y kebab-case | `docs check` revisa los enlaces, no los nombres | T | C11b (regex de carpeta y archivo) |
| CD-3 | :27-35 | Flujo: caso conductor real, navegador, `docs check` | D7 corre `docs check` (B para el orchestrator); el resto, nada | T | C4 (la salida del caso conductor sale del ledger) |
| CD-4 | :38-89 | Ritmo de la página (`frontmatter` y orden de secciones) | `sources` y `verified` sí (`TestCheck`); el orden no | T | C11b (orden fijo de títulos `##`) |
| CD-5 | :92-112 | Reglas de diagramas (≤10 nodos, sin `click`, sin `\n`, mapa `LR`) | Solo las cajas con enlace (`check.go:311`) | T | C11b |
| CD-6 | :115-119 | Primera mención enlazada o en negrita | `check.go:358,374` (`TestCheck`) | B | — |
| CD-7 | :122-124 | Caso conductor real y con fecha | Ninguno | T | C4 |
| CD-8 | :127-131 | Estilo; sin preguntas al lector | Ninguno | T | C11b (sin `¿`/`?` fuera de código) |
| CD-9 | :134-146 | Comprobación final: lista determinista y revisión humana | Determinista: `docs check` + D7 (`TestCoverage`, `TestRunDetectsChangeAfterVerified`). La parte humana es así por diseño | T (por la parte humana) | — |

Nota: CD-6 y la parte determinista de CD-9 son las únicas reglas de documentación que el código impone.

### 6.10 `skills/grill-with-docs/SKILL.md` (skill de terceros, todas SOLO TEXTO)

| ID | Líneas | Texto | Propuesto |
|---|---|---|---|
| GR-1 | :6 | Las partes A y B a la vez | — |
| GR-2 | :12-30 | Rondas por frontera, numeradas, con recomendación | Ya en `turn.refinement` (forma B vía HG-7); orden: sin control |
| GR-3 | :32 | Los hechos los busca un subagente; no preguntárselos al humano | Sin control determinista |
| GR-4 | :34 | No actuar hasta que el humano confirme | C7a |
| GR-5 | :42-50 | `GLOSSARY.md` y ADR con el formato dado | Parcial: `docs check` ya lee `GLOSSARY.md` |
| GR-6 | :65 | Reglas del glosario | — |
| GR-7 | :69-79 | Un ADR por decisión difícil de revertir, en la misma sesión | Sin control determinista |

### 6.11 `skills/human-communication/SKILL.md` (estilo de salida de la sesión principal, todas SOLO TEXTO)

| ID | Líneas | Texto | Propuesto |
|---|---|---|---|
| HC-1 | :7-13 | Prioridad cuando dos reglas chocan | — |
| HC-2 | :16-29 | Atención limitada, castellano de Venezuela, términos | Sin control determinista (tono). Parcial: siglas sin descripción, por regex |
| HC-3 | :32-38 | Etiquetas VERIFICADO, PROBABLE y NO CONFIRMADO | Sin control determinista completo |
| HC-4 | :42-54 | Pedagogía | — |
| HC-5 | :57-64 | Primera línea = TIPO + resultado | C9 (regex de la primera línea) |
| HC-6 | :67-73 | Plantillas | — |
| HC-7 | :76-81 | Pedir input | — |
| HC-8 | :84-98 | Tablero de diez campos con orden y valores vacíos fijos | C9 (parser del tablero: 10 títulos en orden; vacío = «—», «Sin Plan», «Sin insight nuevo», «No», «Nada», «Cerrado») |
| HC-9 | :101-107 | Control antes de enviar | — |

---

## 7 · Lista cerrada de herramientas por agente (propuesta)

Principio: **todo se niega salvo lo que la tabla permite.** El guardián C1 lo aplica con `agent_type`. La sesión principal corre como human-gate por el ajuste `agent`. Ningún rol usa `Bash` libre, `python`, `cat` ni `git`: todo pasa por subcomandos de `aquas`. Para `Bash`, el guardián exige que el comando sea un solo `aquas <subcomando>` sin operadores de shell (`;`, `&&`, `|`, `>`, `` ` ``, `$(`).

| Rol | Herramientas | Bash (solo estos comandos) | Read/Grep/Glob | Write/Edit | Agent / SendMessage |
|---|---|---|---|---|---|
| human-gate | Agent, Bash, Skill, SendMessage (se quita `Write`) | `aquas turn [-to-current]`; `aquas backlog next\|start\|pause\|cancel\|done\|add\|reorder`; `aquas validate`; nuevos: `aquas need build`, `aquas initiative write`, `aquas feature write`, `aquas answer write`, `aquas commit` | — (no las tiene) | Ninguno | `Agent(reader, architect, orchestrator)` en `tools` (vale en el hilo principal, según la doc) + C2. `SendMessage` solo con la ruta de un `answer` válido |
| orchestrator | Agent, Bash, Read, Grep, Glob, Write | `aquas validate`; `aquas contract write plan\|task\|result` | Todo menos `**/raw.json`, secretos, `backlog*.json` | Solo `product/work/turns/<t>/need<id>/{plan.json,task-T*.json,result.json}`. Nunca `result-T*.json` ni `closing-check.json` | C2: solo `architect, implementer, qa, reviewer, auditor, reader`; prompt = ruta de la `task` |
| architect | Read, Grep, Glob, Bash, WebFetch | `aquas diff`, `aquas log`, `aquas validate`, `aquas contract write result` | Menos raw, secretos y backlog | Ninguno (su result va por `aquas contract write`) | — |
| implementer | Read, Grep, Glob, Edit, Write, Bash, WebFetch | `aquas run -task T<n> -criterion AC<n> -- <comando de la lista>`; `aquas check go`; `aquas docs check`; `aquas docs stamp`; `aquas validate`; `aquas contract write result` | Menos raw, secretos y backlog | `task.write_scope` ∩ zona de `central_repo` ∩ fuera de la lista protegida (C13) | — |
| qa | Read, Grep, Glob, Bash, Write | `aquas run` (incluye los comandos de `integration_tests`); `aquas validate`; `aquas contract write result` | Igual | Solo `product/.tmp/<turn>/need<id>/qa/**` (datos de prueba) | — |
| reviewer | Read, Grep, Glob, Bash | `aquas check go`, `aquas diff`, `aquas run`, `aquas contract write result` | Igual | Ninguno (se quita `Write`) | — |
| auditor | Read, Grep, Glob, Bash | `aquas run` (reejecutar), `aquas diff`, `aquas validate`, `aquas contract write result` | Igual | Ninguno (se quita `Write`) | — |
| reader | Read, Grep, Glob | — | Menos raw y secretos (C12) | — | — |

**Subcomandos de `aquas`:**

- **Existen hoy (VERIFICADO en `tools/cmd/aquas/main.go:41-54`):** `compile [-check]`; `backlog add|next|start|pause|reorder|cancel|done`; `turn [-to-current]`; `docs check`; `validate <tipo> <archivo>`; `hook -harness <h> [-role] closing-check|session-root`.
- **Faltan para que los agentes bloqueados trabajen:**

| Subcomando nuevo | Para quién | Qué reemplaza |
|---|---|---|
| `aquas hook … guard` | Todos (hook `PreToolUse`, matcher `*`) | Nada: es el control C1/C2 |
| `aquas need build <fila>` | human-gate | `Write` del need a mano (copia determinista del slice desde `feature.json` + validación) |
| `aquas initiative write` / `aquas feature write` / `aquas answer write` | human-gate | `Write` de los contratos (stdin → valida → ruta canónica) |
| `aquas contract write <tipo> -task T<n>` | orchestrator y trabajadores | `Write` de `plan`, `task` y `result`. Ata el rol del result al `agent_type` que llama (C5) |
| `aquas run -task -criterion -- <cmd>` | implementer, qa, reviewer, auditor | `Bash` libre. Ejecuta un comando de una lista cerrada y añade `{agent_type, agent_id, cmd, exit, sha256(salida)}` al ledger (C4) |
| `aquas check go` | implementer, reviewer | `gofmt -l`, `go vet`, `go test`, `go build` y los analizadores de C10e |
| `aquas diff` / `aquas log` | architect, reviewer, auditor | `git diff HEAD -- <artifacts>` y `git log` (solo lectura) |
| `aquas docs stamp` | implementer (tarea de docs) | Editar a mano `verified: <hash>` |
| `aquas commit -need <id>` | human-gate | `git commit` libre. Solo con el need sellado; agrega solo los `artifacts` del need. NO CONFIRMADO: hoy no hay regla escrita en este alcance que diga quién hace commit |
| `aquas task claim <ruta>` | trabajadores (primera llamada) | Ata `agent_id` → `task` para que C6 conozca su `write_scope`. PROBABLE que funcione: la doc dice que `agent_id` identifica al subagente |

---

## 8 · Controles a construir, en orden de prioridad

Cada uno trae un caso que **debe fallar** y uno que **debe pasar**. Todos están en estado PROPUESTO.

1. **C1 · Guardián `PreToolUse` central con lista cerrada por rol.**
   - Qué es: `aquas hook -harness claude-code guard` en `.claude/settings.json` (compilado), matcher `*`, con la política en `.aquas-governance/config/tool-policy.json`.
   - Cómo decide: lee `agent_type` (vacío o `human-gate` = hilo principal). Niega toda herramienta, comando o ruta que la sección 7 no permita. Para `Bash`, separa el comando en tokens y exige un solo `aquas` sin operadores.
   - Cierra: E1, E6 y E7.
   - Falla: human-gate `Bash "cat product/work/backlog.json"` → `deny`. Implementer `Bash "git -C . push"` → `deny`.
   - Pasa: human-gate `Bash "aquas backlog next"` → sin salida (permitido).
   - Costo: `go run` en cada llamada agrega latencia. Conviene usar el binario ya compilado (`tools/bin/aquas.exe` existe y no está en git). Medir antes de decidir.
2. **C2 · Control del `Agent` por invocador.**
   - En el mismo guardián: `subagent_type` ∈ permitidos(`agent_type` de quien llama), y `prompt` igual a una ruta de `task`, `need` o `answer` válida.
   - Además, `permissions.deny: ["Agent(general-purpose)", "Agent(Explore)", "Agent(Plan)", "Agent(claude)", "Agent(statusline-setup)", "Agent(claude-code-guide)"]` en el proyecto. La regla deny gana aunque el hook falle.
   - Cierra: E4.
   - Falla: el orchestrator lanza `general-purpose` → `deny`.
   - Pasa: el orchestrator lanza `implementer` con prompt `product/work/turns/…/need105/task-T1.json`.
   - DECISIÓN para el humano: esto también quita los agentes integrados en las sesiones de trabajo del repositorio.
3. **C3 · Archivos que solo escribe `aquas`.**
   - El guardián niega `Write`, `Edit` y redirecciones a `**/raw.json`, `**/turn.json`, `product/work/backlog*.json`, `**/closing-check.json` y `**/ledger.jsonl`. Esto vale para todos los roles.
   - El sello pasa a guardar además el `transcript_path` y un hash del ledger. `backlog done` vuelve a correr D1-D5 y D7 sobre los archivos en vez de confiar solo en el sello.
   - Cierra: E2 y E8.
   - Falla: `Write product/work/turns/x/need17/closing-check.json` → `deny`; `backlog done` con un result cambiado → exit 1.
   - Pasa: `aquas hook … closing-check` escribe el sello y `backlog done 17` → exit 0.
4. **C4 · Ledger de ejecuciones (`aquas run`) y chequeo de evidencia real.**
   - Cada `evidence` de un result debe coincidir con una entrada del ledger: mismo `command` y la misma salida (sha256).
   - Por rol: implementer, por criterio, primero exit ≠0 y al final exit 0; qa, un caso que pasa y uno que falla; reviewer y auditor, su propia corrida.
   - Se aplica en `aquas validate result` (con `-root`) y en un D8 nuevo del cierre.
   - Cierra: E5 y una docena de filas SOLO TEXTO (IM-4b, QA-2/3, SI-2/4, SV-1..4, AU-3, RV-3).
   - Falla: el `fake-result.json` de la sección 2 → «evidence AC1 sin entrada en el ledger».
   - Pasa: una evidencia copiada tal cual de la salida de `aquas run`.
5. **C5 · Cada result lo escribe su autor.**
   - `aquas contract write result -task T<n>` solo acepta que `agent_type` sea igual a `task.role`. El guardián niega `Write` a `result-T*.json`.
   - D5 exige que el result tenga la firma del ledger de ese rol.
   - Cierra: E3.
   - Falla: el orchestrator escribe `result-T4.json` con rol auditor → `deny`.
   - Pasa: el auditor corre `aquas contract write result -task T4`.
6. **C6 · `write_scope` en `task.schema.json`.**
   - Campo `write_scope`: lista de globs, obligatoria si `role`=implementer.
   - El guardián niega `Write` y `Edit` fuera de esa lista, de la zona de `central_repo` (regla 8) y de la lista protegida (C13).
   - Falla: implementer con `write_scope: ["tools/internal/docs/**"]` hace `Edit tools/internal/closing/closing.go` → `deny`.
   - Pasa: `Edit tools/internal/docs/check.go`.
7. **C7 · Schemas más estrictos (barato, sin hooks).**
   - (a) `turn`: `status: ready` → todo `refinement[]` exige `answer`.
   - (b) `feature`: el último slice tiene `certification: true`. JSON Schema no indexa «el último», así que la comprobación va en Go dentro de `aquas validate feature` y `backlog add`.
   - (c) `aquas validate need` rechaza cualquier tramo de 8 palabras seguidas que aparezca en `raw.json` de su `turn_path`.
   - (d) `result`: si `role` es reviewer, `findings.axis` = `standards` y `rule` empieza con `go-engineering · `. Si es auditor o architect, `axis` = `spec`. Con un `findings` hard, el `status` debe ser `failed`.
   - (e) Certificación `failed` → `failure.feature` y `failure.slice`.
   - Falla (a): `ready` con Q2 sin `answer` → exit 1. Pasa: todas respondidas.
8. **C8 · Escritura de contratos solo vía `aquas … write` y `aquas need build`.**
   - Junto con C1, quita `Write` al human-gate.
   - Falla: un need con `goal` distinto del slice → `need build` no lo permite (lo genera el binario).
   - Pasa: `aquas need build 105` escribe y valida `product/work/needs/105.json`.
9. **C9 · `Stop` del hilo principal (human-gate): formato del mensaje.**
   - Revisa la primera línea con regex de tipo, el tablero de diez campos en orden y que `last_assistant_message` coincida con `turn.json.response` del turno abierto.
   - Antes hay que resolver el conflicto de la sección 9.
   - Falla: un mensaje sin la etiqueta de tipo → `decision: block`. Pasa: «TERMINADO: …» con el tablero completo.
10. **C10 · Chequeos de cierre nuevos (D8 y siguientes).**
    - (a) Composición del plan según el tipo de need: un slice sin architect y con implementer y qa; una certificación con architect, qa y auditor.
    - (b) Los `artifacts` del implementer son iguales a los archivos cambiados (`git status --porcelain`) dentro de su `write_scope`.
    - (c) `aquas check citations` para el reader.
    - (d) Un bug apunta a un slice existente.
    - (e) `aquas check go` (pasos 1-4 de la comprobación final + analizadores de nombres prohibidos, «failed to», receptor, comentarios), obligatorio si hay artifacts `.go`.
    - Falla (e): un artifact con `package util` → «go-engineering · Paquetes». Pasa: el paquete `closing`.
11. **C11 · Captura del prompt y `docs check` ampliado.**
    - (a) `UserPromptSubmit` guarda el prompt del humano; `aquas turn` exige `message` igual a ese prompt. NO CONFIRMADO: falta verificar que el hook reciba el campo `prompt`.
    - (b) `docs check` con orden de secciones, sin `click`, sin `\n` en etiquetas, ≤10 nodos y sin preguntas al lector.
    - Falla (b): una página con `click A href` → hallazgo. Pasa: una página sin `click`.
12. **C12 · `permissions.deny` de lectura.**
    - Reglas: `Read(./**/raw.json)`, `Read(./**/.env*)`, `Read(./**/*.pem)`, `Read(./**/*credentials*)`, `Read(./product/work/backlog*.json)`.
    - Según la doc, también aplican a `cat`, `head`, `sed` y `tee` cuando Claude Code reconoce el comando. No aplican a scripts. Por eso C1 sigue siendo necesario.
    - `aquas` lee esos archivos como proceso propio y no lo afectan. `raw.json` lo escribe `aquas turn`.
    - Falla: el reader hace `Read product/work/turns/x/raw.json` → denegado. Pasa: `Read product/work/turns/x/turn.json`.
13. **C13 · Proteger el código que vigila.**
    - Lista protegida: `tools/internal/{closing,adapter,guard}/**`, `tools/cmd/aquas/**`, `.aquas-governance/config/{tool-policy,closing-check}.json`, `.aquas-governance/agents/**` y `.claude/**`.
    - Solo se escribe si la `task` lo declara en `write_scope` y el need trae `constraints: ["touches-enforcement"]` aprobado por el humano.
    - D10 del cierre: `aquas compile -check` debe dar exit 0.
    - Falla: implementer sin la marca hace `Edit .claude/agents/orchestrator.md` → `deny`. Pasa: con la marca y `write_scope`.
    - DECISIÓN para el humano.
14. **C14 · Modo de permisos.**
    - `permissions.disableBypassPermissionsMode: "disable"` en la configuración gestionada (managed settings), según https://code.claude.com/docs/en/permissions.
    - Motivo: en `bypassPermissions`, los subagentes heredan el modo y saltan las preguntas de permiso. Los hooks deny siguen valiendo (PROBABLE; la doc dice que las reglas deny y los hooks se evalúan aparte del modo, pero no se probó).
    - DECISIÓN para el humano: lo configura él.

**Orden sugerido:**

1. C7 y C12: casi gratis, sin hooks nuevos.
2. C1 + C2 + C3: cierran E1, E2, E4, E6, E7 y E8 de una vez.
3. C5 + C8: cierran E3.
4. C4: cierra E5. Es la pieza más grande.
5. C6, C10, C13.
6. C9, C11, C14.

---

## 9 · Inconsistencias encontradas en las reglas (no son controles)

- **Conflicto de primera línea.** `agents/human-gate.md:10` exige empezar con una línea de clasificación («1 comentario · 1 necesidad → refinando»). `skills/human-communication/SKILL.md:57` exige «Primera línea = TIPO + resultado». Ambas no se pueden cumplir a la vez, y C9 necesita saber cuál manda.
- **El reviewer «no corrige» pero tiene `Write`** (`atlas.json`). El auditor y el architect tienen `Write` aunque su skill dice que no escriben archivos (design:11). Quitar `Write` a reviewer y auditor no rompe nada si existe `aquas contract write`.
- **La regla «último slice = certificación» no se impone.** Aparece en `human-gate.md:15`, `design:9` y `human-gate SKILL:16`, pero el schema solo exige `contains`.
- **El reader «devuelve un `result` JSON», pero nadie lo valida.** No tiene `Write`, y el human-gate lo recibe como texto.

---

## Fuentes oficiales consultadas

- https://code.claude.com/docs/en/hooks (`PreToolUse`, decisiones, `agent_id`/`agent_type` en subagentes, `Stop.last_assistant_message`, `SubagentStart` sin bloqueo, confianza del área de trabajo)
- https://code.claude.com/docs/en/sub-agents (`tools` como allowlist, `Agent(tipo)` solo en el hilo principal, hooks en frontmatter, herencia de `permissionMode`)
- https://code.claude.com/docs/en/permissions (orden deny > ask > allow, límites de las reglas de Bash, Read/Edit deny y Bash, `Agent(nombre)`, `disableBypassPermissionsMode`)
