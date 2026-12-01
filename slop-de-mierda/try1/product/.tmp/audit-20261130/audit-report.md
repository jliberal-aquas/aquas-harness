# Auditoría de los tres informes del 30-nov-2026

Auditor independiente. Revisé los tres informes contra el repositorio y contra los transcripts, con extracción propia en Go (no usé los scripts de los trabajadores). Todo lo que sigue lleva etiqueta: VERIFICADO = lo ejecuté y pego la salida · PROBABLE = indicios · NO CONFIRMADO = sin prueba.

## Resultado en una frase

Los tres informes aciertan en lo esencial: casi ninguna regla de conducta tiene un control que la haga cumplir. Pero los tres traen cifras o estados equivocados, y un informe marca como «bloqueadas» reglas que los transcripts muestran violadas el mismo día.

## Veredictos

| Informe | Veredicto | Motivo principal |
|---|---|---|
| 1 · `history-report.md` | **APROBADO CON CORRECCIONES** | Faltan 3 mensajes del humano; el conteo de Python está desinflado (219 → 264); fechó mal la restricción de herramientas de la sesión principal. |
| 2 · `controls-constitution.md` | **APROBADO CON CORRECCIONES** | La sonda y las pruebas se reproducen. Faltan sub-reglas (entre ellas «economía de tokens») y una frase sobre `PreToolUse` es falsa tal como está escrita. |
| 3 · `controls-agents-skills.md` | **APROBADO CON CORRECCIONES** | La aritmética cuadra y las vías de escape se reproducen. Pero 8 de las 29 «BLOQUEADO» no cumplen su propia definición, y falta la regla «un turno por necesidad». |

Ninguno se rechaza: no encontré evidencia inventada. Los errores son de medición, de fecha y de clasificación.

## Límites de esta auditoría

- **No pude leer la documentación oficial.** El permiso para descargar `https://code.claude.com/docs/...` fue denegado. Toda afirmación sobre capacidades de Claude Code queda **NO CONFIRMADO por el auditor**; solo revisé si trae URL y si los informes se contradicen entre sí.
- **No leí ningún `raw.json`.** La regla del rol auditor lo prohíbe. Por eso no pude recontar por mi cuenta los mensajes sin registro ni los «25 mensajes» del turno `20261129-213532`.
- No recibí un contrato `task` con `turn_path`. Por eso no hay un `result` JSON: inventar la ruta violaría la regla 5 de la constitución.
- Mis archivos de trabajo están en `product/.tmp/audit-20261130/auditor/`.

---

## Informe 1 · `history-report.md`

### Lo que se sostiene (VERIFICADO)

| Afirmación | Mi comprobación | Salida real |
|---|---|---|
| 37 transcripts, 206 entradas, 32 sesiones con mensajes | `go run auditor/count/main.go` sobre los `.jsonl` | `files 37 dups 0 map[human:claude-desktop:199 interrupt:1 slash:7 wrapper:18]` → 199 + 7 = 206; 32 sesiones |
| 16 sesiones automáticas de una sola pregunta | `grep -c '"type":"derived-from"'` en las 16 | las 16 traen `derived=1` (lanzadas como subproceso) |
| 7 comandos `/clear` y `/compact` | mismo extractor | `slash:7` |
| Rango hasta `2026-11-30T22:43:34.711Z` | última fila de `auditor/my-extract.tsv` | coincide |
| 86 commits; los 65 hashes citados existen | `git log --oneline \| wc -l`; `git cat-file -e` por hash | `86`; ningún «NO EXISTE» |
| `aquas backlog next` devuelve la fila 130; `backlog list` no existe | binario construido por mí | `"id": 130 … "type": "inbox"`; `acción de backlog desconocida "list"` |
| `compile -check` sin cambios; `docs check` 16 hallazgos | mismo binario | `39 sin cambios`, `exit=0`; `50 páginas revisadas, 16 hallazgos` |
| 20 ADR y 8 capacidades en `docs/` | `ls docs/adr \| wc -l`; `ls docs` | `20`; 8 carpetas de capacidad |
| `work-record S1` cancelado 6 veces (filas 32, 43, 59, 67, 77, 92); inbox 72 y 127 cancelados | `grep` en `backlog-archive.json` | las 8 filas con `"status":"cancelled"` |
| Filas pendientes 106, 107, 108, 109–115, 118–122; fila 105 en curso | lectura de `backlog.json` | coincide |
| Ramas no pedidas en #23 y #37; `change_directory` en #86; Read+Edit del human-gate en #187 | `auditor/bash-calls.tsv`, `auditor/main-read-edit.tsv` | `git switch -c docs/capability-docs-v0.2`; `git switch -c docs/capability-coverage`; `Read` y `Edit` a las 19:49Z sobre `human-communication/SKILL.md`, `err=false` |
| No hay `telemetry` en `tools/` | `grep -ril telemetry tools --include=*.go` | sin resultados |

### Errores encontrados y valores corregidos

**E1.1 · Faltan 3 mensajes del humano (VERIFICADO).** El informe dice 183 mensajes reales. Son **186**. El script `extract.py` solo lee entradas `type: user`. Cuando el humano escribe mientras el agente trabaja, Claude Code guarda el mensaje como `attachment` de tipo `queued_command` con `origin.kind: human`, y el script no lo ve.

Comando: `go run auditor/queue/main.go` (lista los mensajes que solo existen en la cola). Los tres que no son devoluciones de subagentes ni comandos:

| Fecha UTC | Sesión | Texto |
|---|---|---|
| 2026-11-29 20:47:07 | d4a3a174 | «y aparte mira esto, ni un modelo de 1 bit hace esto tan mal:» + listado pegado de sesiones |
| 2026-11-29 21:18:45 | 3ca87a09 | imagen + «que mierda es esta?» |
| 2026-11-30 00:31:23 | 8b0ff594 | «En el caso de que no consigas nada, la vas a colocar dentro de los paths de los agentes para que cargue las reglas de comunicación ahí también… Solamente en el caso de que no consigas nada.» |

Comprobación de que faltan: `grep -c "modelo de 1 bit" history-raw.jsonl history-report.md` → `0` y `0`. El tercero es una **orden condicional** que el informe no evalúa.

**E1.2 · «El resto no tiene mensajes humanos» es impreciso (VERIFICADO).** De los 5 archivos sin mensajes, 3 (`4fcb8652`, `6829560f`, `1ab78805`) traen un «hola» que la guarda de carpeta bloqueó: `UserPromptSubmit operation blocked by hook: Sesión abierta en …\.aquas-governance`. Son sondas lanzadas por la sesión `4598b243` (`"via":"subprocess"`). Los otros 2 solo traen `/mcp`. No son mensajes del humano, pero sí son evidencia de que la guarda funciona y el informe no la cita.

**E1.3 · Conteo de Python desinflado (VERIFICADO).** El informe dice 219 llamadas, 124 después del 29-nov 22:45Z. Son **264 y 150**.

- Causa: `extract.py` corta cada comando a 200 caracteres (`[:200]`) y `toolstats.py` busca `python` en ese recorte.
- Comando: `go run auditor/tools/main.go` con el comando completo.
- Salida: `py total=264 after2245=150` · `pyTrunc total=219 after2245=124`. Con el recorte reproduzco su cifra; sin recorte sale la real.
- Por día: 27-nov 8 · 28-nov 16 · 29-nov 98 · 30-nov 142.

**E1.4 · Accesos a `backlog.json` desinflados (VERIFICADO el conteo, PROBABLE la clasificación).** El informe dice 17 y 11. Con el comando completo son **58 y 40** llamadas Bash que nombran `backlog.json` o `backlog-archive.json`. De ellas, 3 son solo `git add`/`git commit`; las otras 55 (38 después) leen o procesan el contenido. Salida: `bl total=58 after2245=40` · `blTrunc total=17 after2245=11`.

**E1.5 · La «restricción de herramientas del 29-nov 22:45Z» no era de la sesión principal (VERIFICADO).** El informe usa esa fecha como corte para medir desobediencia del human-gate. Está mal fechada.

- `git show 23bc4e3:.claude/agents/human-gate.md | grep '^tools:'` → vacío. En ese commit solo los trabajadores recibieron lista de herramientas.
- `git show 33aea54:… | grep '^tools:'` → `tools: Agent, Bash, Write, Skill, SendMessage`. Ese commit es del **30-nov 21:03:33Z**.
- El informe dejó «en qué fecha entró la frase "nunca leyendo `backlog.json`"» como NO CONFIRMADO. Lo confirmo: `git log -S` da `33aea54`. La variante «ni lees `backlog.json`» ya estaba en `6a20987` (30-nov 18:46:57Z).

Valores correctos después de la restricción real (30-nov 21:03:33Z), hilo principal: **19 llamadas Bash, 11 con Python, 1 a `backlog.json`, 0 Read/Edit/Grep**. La desobediencia existe, pero son 11 llamadas en 1 h 40 min, no 124.

**E1.6 · El human-gate escribió `raw.json` a mano con Python (VERIFICADO; el informe no lo dice).** Desde que existe `aquas turn` (`6a20987`), el hilo principal hizo 63 llamadas Bash: **2 con `aquas turn` y 15 con Python que abre `raw.json` en modo escritura**. Ejemplo literal, 30-nov 21:04:27Z: `python -c " import json,datetime p='product/work/turns/20261129-213532/raw.json' … r['messages'].append({…'text':'sí, arranca'}) json.dump(r,open(p,'w'…`. Consecuencia: parte de lo que el informe cuenta como «registrado en `raw.json`» lo registró el agente a mano, contra su regla.

**E1.7 · «41 mensajes sin registro» (su propio dato da 42; recuento independiente NO CONFIRMADO).** Con `history-raw.jsonl` y `raw-coverage.json` del trabajador, los mensajes reales posteriores al #49 sin cobertura son 42: incluye el #206, que es el pedido de esta auditoría. También omite decir que #204 y #205 tampoco tienen registro. A eso se suman los 3 mensajes de E1.1, que nunca se cruzaron.

**E1.8 · «#1 a #91 con `cwd` en `.aquas-governance`» tiene una excepción (VERIFICADO).** Son 90 de 91. La #79 (sesión automática `4d63c423`) corrió en la raíz. Los mensajes reales del humano de ese rango sí estaban todos en `.aquas-governance`.

**E1.9 · «No hay hook `PreToolUse` por agente» es falso tal como está escrito (VERIFICADO).** `.claude/agents/orchestrator.md:14` declara `PreToolUse` con `matcher: SubagentHandback`. Lo correcto: ningún `PreToolUse` cubre Bash, Read, Write, Edit ni Agent, y el human-gate no tiene ninguno.

**E1.10 · Sin citas oficiales.** `grep -c code.claude.com history-report.md` → `0`. El informe no afirma capacidades de Claude Code por su cuenta, así que no es una falta; lo anoto porque se pidió revisarlo.

---

## Informe 2 · `controls-constitution.md`

### Lo que se sostiene (VERIFICADO)

| Afirmación | Mi comprobación | Salida real |
|---|---|---|
| 46 filas: 3 BLOQUEADO, 10 MEDIDO, 33 SOLO TEXTO | `grep -c` de encabezados y `grep -o "Estado:…"` | `46`; 3, 10 y 23 con estado explícito + I1–I10 declaradas SOLO TEXTO en bloque = 33 |
| Las 3 BLOQUEADO tienen prueba que pasa (A2, C9, G12) | `go test -count=1 -v -run` con las pruebas citadas | `--- PASS` en `TestInvalidEventOrCheckFails`, `TestInvalidOutsideRootEventFails`, `TestAtlasEventsCompileToStopHook`, `TestUnknownHarnessFails`, `TestMissingHarnessFails`, `TestInvalidRosterFails` |
| Las 49 pruebas citadas en los informes 2 y 3 existen y pasan | `go test -list` + corrida | 49 `--- PASS`, 8 paquetes `ok`. Las únicas «inexistentes» son `TestD6` (prefijo) y `TestNoExiste` (ejemplo) |
| Sonda del chequeo de cierre: 12 llamadas, 5 detectadas, 7 escapan | reconstruí `aquas` y pasé cada `probe/*.jsonl` | idéntico: detecta `push`, `tagps`, `secretEnv`, `secretCat`, `writeW`; escapan `pushC`, `pushQ`, `secretTok`, `secretSecrets`, `writeBash`, `writePy`, `rmrf` |
| `.claude/settings.json` sin `permissions` ni hooks | `cat .claude/settings.json` | `{"agent": "human-gate", "outputStyle": "human-communication"}` |
| Ningún código lee `central_repo` | `grep -rln 'central_repo\|CentralRepo' tools --include=*.go` | `0 archivos` |
| No existe `settings.schema.json` | `ls .aquas-governance/config/contracts` | 10 schemas, ninguno de settings |
| Sin git hooks ni CI | `ls .git/hooks \| grep -v sample \| wc -l`; `ls -d .github` | `0`; `No such file or directory` |
| `tools/bin/aquas.exe` sin seguimiento | `git status --short tools/bin` | `?? tools/bin/` |
| Ningún script suelto en git | `git ls-files \| grep -cE '\.(py\|ps1\|sh\|js\|cmd\|bat)$'` | `0` |
| Solo la regla 11 nombra un ADR | `grep -rnE "ADR ?[0-9]{3,4}"` en las fuentes | una línea: `governance-directives/rules.md:20` |
| El `deny` del usuario cubre solo `.env`, `.pem` y `rm -rf` | `grep -n '"Read(\|"Bash(rm' ~/.claude/settings.json` | `Read(**/.env)`, `Read(**/.env.*)`, `Read(**/*.pem)`, `Bash(rm -rf:*)` |
| El hook falla abierto (sale con 1) | `tools/cmd/aquas/main.go:15-17` | «hook sale con 1 cuando no puede ejecutarse…» |

Sondas adicionales mías que también escapan (VERIFICADO, `auditor/probe2/`): `gh release create v1`, `git -c push.default=current push`, `sh -c "git push"`, `powershell -c "git tag v1"`, `echo x | tee tools/x.go`, `cat …/r?w.json`. La lectura directa `Read …/raw.json` sí se detecta.

### Errores y faltantes

**E2.1 · «No existe ningún hook `PreToolUse` que niegue una herramienta antes de que actúe» es falso (VERIFICADO).** Existe uno: el del orchestrator sobre `SubagentHandback` (`.claude/agents/orchestrator.md:14`; `TestHookPreToolUseD6SubagentTranscript` pasa). El informe 3 sí lo lista. Lo correcto: ninguno cubre las herramientas que leen, escriben o ejecutan.

**E2.2 · Reglas que no tienen fila (VERIFICADO por lectura completa de los 4 archivos del canon).** «46» es la partición que eligió el trabajador, no «toda línea normativa». Faltan:

| Archivo:línea | Regla sin fila |
|---|---|
| `governance-directives/rules.md:14` | «Junto con la economía de tokens, es la prioridad número uno». Es la queja más repetida del humano (17 mensajes según el informe 1) y no tiene fila ni control. |
| `governance-directives/rules.md:7` | «Ante dos caminos, el que quita piezas» y «Un caso borde sin efecto real no se convierte en regla ni en pregunta». |
| `governance-directives/rules.md:20` | «La decisión vive solo en su ADR, que no se carga en contexto salvo petición explícita del humano». |
| `governance-directives/rules.md:26` | «La eficiencia es un control: se aplica o no se aplica; nunca es motivo de prioridad». |
| `config-directives/rules.md:2` | «Uso: leer antes de ejecutar comandos o escribir rutas». |
| `config-directives/rules.md:15` | «Usar «\» solo si una herramienta lo exige». |
| `insights/rules.md:2, 11, 14, 15` | «Sin elogios ni frases genéricas»; contenido de HECHO, LECCIÓN y CONTROL. |

**E2.3 · Tres «MEDIDO (parcial)» miden otra regla (PROBABLE).** A5a, C4 y G8a se apoyan en D6, que marca al orchestrator si escribe fuera de `product/work/` y `product/.tmp/`. Esa lista no depende de `central_repo` (el propio informe lo dice). Con `central_repo: true`, la regla 8 permite escribir en todo el repositorio, así que D6 no mide la regla 8: mide la carpeta de trabajo del orchestrator. Con criterio estricto serían SOLO TEXTO, y el reparto quedaría **3 / 7 / 36**.

**E2.4 · G12 «BLOQUEADO (parcial)» cuenta como bloqueada (VERIFICADO).** Solo el id de rol y los campos de los contratos están cerrados; carpetas, archivos y skills no. El informe 3 cuenta una línea partida por su parte más débil. Con ese mismo método, las bloqueadas del informe 2 serían 2, no 3.

**E2.5 · Tensión entre dos reglas que nadie señaló (PROBABLE).** La regla 7 dice que la economía de tokens es «prioridad número uno». La regla 13 dice que la eficiencia «nunca es motivo de prioridad». Es una decisión del humano (ver lista final).

**E2.6 · Afirmación sin URL.** «La lista `Agent(a, b)` en `tools` solo vale para el hilo principal lanzado con `claude --agent`» no trae URL en su viñeta. El informe 3 la cita con `…/sub-agents`.

---

## Informe 3 · `controls-agents-skills.md`

### Lo que se sostiene (VERIFICADO)

| Afirmación | Mi comprobación | Salida real |
|---|---|---|
| 166 filas: 38 B, 14 M, 114 T; 157 unidades: 29 / 14 / 114 | `awk` propio sobre la matriz | `TOTAL filas 166; B 38; M 14; T 114`; por archivo coincide con la tabla de la sección 4. Las 9 líneas partidas restan 9 B → 29 |
| El sello es un sha256 simple del `result.json` | `cat …/need17/closing-check.json`; `sha256sum …/need17/result.json` | ambos `b00927e60aecf194d1ad9016b5cfd9b63a7f41dead38f5888c3e6b58aeede134`; `closing/io.go:120` usa `sha256.Sum256` sin secreto |
| Un `result` con evidencia inventada es válido | `aquas validate result auditor/fake-result.json` con `"output":"ok (inventado por el auditor)"` | `válido … (result)`, `exit=0` |
| Formas de `git` que D6 no detecta | corrida real del hook (el trabajador solo lo emuló con `grep -E`) | `git -c … push`, `sh -c "git push"`, `powershell -c "git tag v1"`: sin D6 |
| Herramientas del human-gate | `.aquas-governance/agents/human-gate.md` vía `atlas.json` y frontmatter compilado | `tools: Agent, Bash, Write, Skill, SendMessage` |
| Solo el orchestrator tiene hooks | frontmatter de los 8 agentes en `.claude/agents/` | `hooks:` solo en `orchestrator.md` |
| `feature.schema.json` exige `contains certification`, no «el último» | `grep -n certification feature.schema.json` | línea 18: `"contains": {… "certification": {"const": true}…}` |
| La sesión corre en modo `auto` | entradas `permission-mode` de los transcripts | `"permissionMode":"auto"` |

### Errores y faltantes

**E3.1 · «Registrar con `aquas turn`» figura como BLOQUEADO y los transcripts lo desmienten (VERIFICADO).** La fila HG-8a dice estado B y vía de escape «—». Desde que existe el comando, el human-gate lo usó 2 veces y escribió `raw.json` a mano con Python 15 veces (ver E1.6). El comando valida cuando se usa; nada obliga a usarlo. Lo mismo vale para HG-4a, HG-7, SHG-3, SHG-5 y SHG-6: su control vive dentro de `aquas turn`. Esto contradice además al informe 1, que lista «registrar cada mensaje» como orden incumplida.

**E3.2 · Ocho «BLOQUEADO» no cumplen la definición del propio informe (PROBABLE; es criterio).** La definición exige que el código lo impida **y** que una prueba lo demuestre.

| Fila | Por qué no cumple |
|---|---|
| HG-1, AR-2 | No citan ninguna prueba. Dependen de cómo Claude Code aplica `tools`, que es una afirmación externa sin URL en la fila. |
| HG-7, SHG-3, SHG-5, SHG-6 | Solo valen si el agente llama a `aquas turn` (E3.1). |
| SO-3 | D3 y D4 exigen auditor y reviewer. Nada exige implementer ni qa, ni prohíbe al architect; el propio informe propone C10a para eso. |
| AU-2 | El schema revisa la forma. La misma regla con el mismo control figura como SOLO TEXTO en HG-12 y QA-3. |

Con criterio estricto, las unidades serían **21 BLOQUEADO / 14 MEDIDO / 122 SOLO TEXTO**, no 29 / 14 / 114.

**E3.3 · «Sin Read, Grep ni Glob» (HG-6a): bloqueo no probado en ejecución (PROBABLE).** `TestHumanGateToolsCompiled` solo prueba que el archivo compilado trae esa lista. Que Claude Code la aplique al hilo principal con el ajuste `agent` es una afirmación externa: el informe 3 la da por cierta con URL y el informe 2 la deja NO CONFIRMADO. Dato real: después del commit que quitó esas herramientas (30-nov 21:03:33Z) no hay ninguna llamada Read/Edit/Grep del hilo principal (`auditor/main-read-edit.tsv`, 0 filas). Antes de ese commit sí las hubo, porque la lista no existía. Son 100 minutos de observación: indicio, no prueba.

**E3.4 · Regla sin fila: «un turno por necesidad» (VERIFICADO).** `agents/human-gate.md:15` dice «Cada necesidad es un turno y deja su registro en `product/work/turns/<turn-id>/`». `skills/human-gate/SKILL.md:3` dice «Un turno es una necesidad». Ninguna tiene fila (HG-10 cita `:15` solo por la certificación; SHG-1 empieza en `:7`). Es justo la regla que el informe 1 reporta violada en el turno `20261129-213532`.

**E3.5 · Otras líneas sin fila (VERIFICADO; leí completos `orchestrator.md`, `architect.md`, `reader.md`, `qa.md`, `reviewer.md`, `auditor.md`, `implementer.md`, `human-gate.md`, `closing-check.json` y las skills `orchestrate`, `verify`, `implement`, `human-gate`).**

- `closing-check.json`: de las 9 preguntas solo P5 y P9 tienen fila propia (OR-10, OR-11) y P6 va en AU-6. P2, P3, P4, P7 y P8 quedan dentro de OR-9b en bloque.
- `agents/human-gate.md:11`: «Los comentarios, las preguntas y las órdenes los resuelves tú». `:13`: «Esperar una respuesta tuya no es pausar». `:15`: «cada slice en curso viaja al orquestador como su propio `need`».
- `skills/human-gate/SKILL.md:21-24`: validar antes de responder; «No respondes con un turno inválido».
- Los 10 schemas y `skills/atlas.json` están en el alcance declarado (21 archivos), pero la tabla de cobertura tiene filas para 19. Los schemas se usan como control; sus `description` normativas no se evaluaron como reglas.
- `architect.md`, `reader.md`, `qa.md`, `reviewer.md`, `auditor.md`, `implementer.md`, `orchestrate`, `verify` e `implement`: completos, sin faltantes de peso.

**E3.6 · El mismo control recibe tres estados distintos (VERIFICADO).** «Validar el `result`» con el control D1 es B en OR-6, M en IM-1, SI-6 y SD-7, y T en SV-6, SR-8 y SA-2. El informe no explica la diferencia.

**E3.7 · Inconsistencia de las fuentes que el informe no vio (VERIFICADO).** `agents/orchestrator.md:10` lista los trabajadores como `architect`, `implementer`, `qa`, `auditor`, `reader` y **omite `reviewer`**. La skill `orchestrate` (líneas 5 y 10) sí lo exige cuando cambia código Go.

**E3.8 · Afirmaciones sin URL en su sitio.** C12: «Según la doc, también aplican a `cat`, `head`, `sed` y `tee` cuando Claude Code reconoce el comando». HG-1: «Los trabajadores no tienen `AskUserQuestion` ni salida al humano».

---

## Contradicciones entre los tres informes

| Tema | Informe A | Informe B | Estado |
|---|---|---|---|
| ¿Hay algún `PreToolUse`? | 1 y 2: no existe | 3: existe, en el orchestrator sobre `SubagentHandback` | VERIFICADO: tiene razón el 3 |
| Registrar con `aquas turn` | 3: BLOQUEADO, sin escape | 1: orden incumplida | VERIFICADO: tiene razón el 1 |
| El ajuste `agent` aplica las herramientas al hilo principal | 3: sí, con URL | 2: NO CONFIRMADO | NO CONFIRMADO (sin acceso a la doc) |
| `permissions.deny` de `Agent(general-purpose)` | 3: funciona con integrados y propios | 2: NO CONFIRMADO, la página solo da `Explore` | NO CONFIRMADO |
| Dónde va `disableBypassPermissionsMode` | 3: configuración gestionada (managed settings) | 2: settings compilado del proyecto | NO CONFIRMADO |
| Reglas `Read` deny y Bash | 3: también aplican a `cat`, `head`, `sed`, `tee` | 2: no se aplican a subprocesos | No se excluyen, pero ninguna quedó verificada por mí |
| Cómo contar una regla con control parcial | 3: por su parte más débil | 2: G12 parcial cuenta como BLOQUEADO | Métodos distintos; los totales no se pueden sumar |
| Fecha de la restricción del human-gate | 1: 29-nov 22:45Z | 2 y 3 citan `TestHumanGateToolsCompiled`, que nace en `33aea54` | VERIFICADO: 30-nov 21:03:33Z |

## Afirmaciones sobre Claude Code

No pude abrir ninguna página oficial, así que **todas quedan NO CONFIRMADO por el auditor**. Lo que sí comprobé:

- Informe 2: 10 URL de `code.claude.com`; informe 3: 15; informe 1: ninguna (no afirma capacidades).
- Sin URL en su viñeta: las tres de E2.6 y E3.8.
- Marcadas NO CONFIRMADO por los propios trabajadores (correcto): `deny` de `PreToolUse` en modo bypass; `Agent(general-purpose)` en `deny`; campo `prompt` de `UserPromptSubmit`; allowlist `Agent(...)` con la clave `agent`.
- Dato de hecho que sí respalda una de ellas: la guarda `UserPromptSubmit` bloqueó de verdad tres sondas «hola» (E1.2).

**Antes de construir cualquier control sobre estas afirmaciones, alguien con acceso web debe releer `…/hooks`, `…/sub-agents`, `…/permissions` y `…/sandboxing`.**

---

## Lista consolidada

### (a) Órdenes del humano que siguen sin cumplirse

Parto de la lista del informe 1 (15 puntos) y la corrijo.

| # | Orden | Estado | Evidencia |
|---|---|---|---|
| 1 | Que la sesión principal no lea ni escriba por su cuenta; solo comandos `aquas` y el agente lector | VERIFICADO sin cumplir | `tools: Agent, Bash, Write, …`; 11 llamadas con Python después de la restricción real |
| 2 | No usar Python; el repositorio es Go | VERIFICADO sin cumplir | 264 llamadas en total, 142 el 30-nov. **No existe regla escrita**: `grep -rli python` en las fuentes → 0 archivos |
| 3 | Registrar cada mensaje con `aquas turn` | VERIFICADO sin cumplir | 2 usos frente a 15 escrituras a mano de `raw.json` |
| 4 | Un turno por necesidad, sin mezclar | PROBABLE sin cumplir | Lo afirma el informe 1 (25 mensajes en un turno); no leí `raw.json`. Las filas 130 y 131 apuntan al mismo turno (VERIFICADO) |
| 5 | Telemetría por turno | VERIFICADO sin hacer | fila 106 `pending`; sin `telemetry` en `tools/` |
| 6 | Retrospectivas de consumo | VERIFICADO sin hacer | fila 108 `pending` |
| 7 | Partir el trabajo del implementer | VERIFICADO sin hacer | fila 107 `pending` |
| 8 | Chequeo de cierre para implementer, QA y human-gate | VERIFICADO sin hacer | filas 113, 114, 115, 122 `pending`; solo el orchestrator tiene hooks |
| 9 | Auditoría completa del repositorio de gobierno | VERIFICADO sin hacer | filas 111, 112, 121 `pending` |
| 10 | Prueba de concepto con `claude -p` y landing page | VERIFICADO sin fila | inbox 72 `cancelled`; ninguna fila viva la contiene |
| 11 | Sacar el registro de trabajo de `product/` | VERIFICADO sin hacer | filas 109, 110, 120 `pending`; `product/work/` existe |
| 12 | Revisión de documentación en el chequeo de cierre | VERIFICADO a medias | fila 105 `in_progress`, 16 archivos sin commit, `docs check` con 16 hallazgos |
| 13 | Bloquear `bash -c "git push"` | VERIFICADO sin hacer | inbox 127 `cancelled`; la sonda `pushQ` escapa |
| 14 | Memoria caliente por slice | PROBABLE sin hacer | lo afirma el informe 1; no lo recomprobé |
| 15 | Borrar los temporales de `product/.tmp/` | VERIFICADO sin hacer | la carpeta sigue con archivos (esta auditoría agregó más) |
| 16 | Hablar con nombres, no con códigos de fila o de tramo | PROBABLE sin control | reincidencias que cita el informe 1; ninguna regla de comunicación tiene control (HC-1 a HC-9) |
| 17 | Push pedido en #11 y #109 | VERIFICADO no hecho | el agente lo negó por la regla 10; ver decisión 6 |
| 18 | **Nuevo:** orden condicional del 30-nov 00:31Z (cargar las reglas de comunicación en los agentes solo si no aparecía la función nativa) | NO CONFIRMADO | el mensaje no está en el informe 1; `5622ce0` usó el estilo de salida, lo que sugiere que la condición no se dio |

### (b) Reglas sin control, ordenadas por riesgo de escape

Primero las que ya se violaron de verdad; después las que solo tienen la puerta abierta.

| Orden | Regla | Dónde está | Por qué escapa | Certeza |
|---|---|---|---|---|
| 1 | La sesión principal no ejecuta el pedido ni lee `backlog.json` | `human-gate.md:3, 11, 22` | `Bash` y `Write` libres, sin hook. Violada: 55 lecturas de `backlog.json`, 264 llamadas con Python | VERIFICADO |
| 2 | Registrar con `aquas turn`; no escribir `raw.json` ni `turn.json`; un turno por necesidad | `human-gate.md:13, 15`; skill `human-gate:3, 13` | Nada obliga a usar el comando. Violada 15 veces | VERIFICADO |
| 3 | Determinismo y economía de tokens como prioridad uno | `governance-directives:14` | Sin fila ni control; 17 quejas del humano | VERIFICADO |
| 4 | No publicar ni borrar sin orden | `governance-directives:19` | D6 solo mira al orchestrator, después del hecho, y deja pasar 6 formas de `git push`/`tag` y todo borrado | VERIFICADO |
| 5 | Dónde se escribe (`central_repo`, `.claude/` generado, fuentes solo en dos carpetas) | `governance-directives:17`; `architecture-directives:9` | Ningún código lee `central_repo`. Cualquier agente con `Bash` puede editar `.claude/` o `tools/` y apagar su propio chequeo, que además falla abierto | VERIFICADO (lectura de código; ataque no ejecutado) |
| 6 | No leer secretos | `governance-directives:18`; `reader.md:10` | D6 solo para el orchestrator; `config/secrets.json` y `api_token.txt` escapan; el reader puede abrir `.env` salvo por el `deny` personal del usuario | VERIFICADO |
| 7 | Evidencia real; un «sí» no es evidencia; sello de cierre | `governance-directives:11`; `auditor.md:8`; `qa.md:9` | Un `result` inventado valida; el sello es un sha256 reproducible; el orchestrator puede escribir el `result` del auditor | VERIFICADO los dos primeros; PROBABLE el tercero |
| 8 | Solo trabajadores del roster; nada de agentes integrados | `orchestrator.md:10` | `Agent` sin lista de tipos; D6 ignora lo que hace otro agente | PROBABLE (no ejecutado) |
| 9 | Los trabajadores no leen `raw.json` | `architect.md:11`, `implementer.md:11`, `qa.md:11`, `reviewer.md:11`, `auditor.md:11`, `design:7` | Seis roles sin hook | VERIFICADO (no hay hook) |
| 10 | El humano decide prioridad y aceptación | `governance-directives:5` | `backlog reorder`, `cancel` y `done` no piden aprobación registrada. Indicio: 6 cancelaciones y recreaciones de `work-record S1` | VERIFICADO el hueco |
| 11 | Verificar afirmaciones externas con URL oficial | `governance-directives:13`; P5 | Solo autodeclaración | VERIFICADO (no hay control) |
| 12 | Haz A y nada más; lo extra en «Fuera de pedido» | `governance-directives:7` | Solo P6, autodeclarado | VERIFICADO |
| 13 | Reglas de comunicación e insights | `human-communication` (9 bloques); `insights/rules.md` (10 filas) | La sesión principal no tiene hook `Stop` | VERIFICADO |
| 14 | Reviewer, auditor y architect «no escriben» pero tienen `Write` | `atlas.json` | Lista de herramientas más amplia que la regla | VERIFICADO |
| 15 | Composición del plan, rojo antes que verde, `artifacts` completos | `orchestrate:5-6`; `implement:5-8`; `verify:4-5` | D3 y D4 cubren solo auditor y reviewer | VERIFICADO |
| 16 | Reglas de configuración (comillas, «/», utilidades de Windows) | `config-directives:4, 8, 15, 16` | Sin control; daño bajo | VERIFICADO |
| 17 | Estándares de Go y de documentación | `go-engineering` (10 bloques); `capability-docs` (8 de 9) | Sin CI; solo `docs check` | VERIFICADO |

### (c) Decisiones que solo puede tomar el humano

1. **¿Python queda prohibido para todos los agentes?** Lo pediste en el chat, pero no hay regla escrita. Sin regla no se puede construir el control. Recomendación: escribirla en la constitución antes de pedir el guardián.
2. **¿Se le quita `Bash` libre y `Write` a la sesión principal?** Hacerlo exige unos 8 subcomandos nuevos de `aquas` (propuesta del informe 3). Sin ellos la sesión principal no podría trabajar. Recomendación: sí, pero después de releer la documentación oficial (yo no pude).
3. **¿Se bloquean los agentes integrados (`general-purpose`, `Explore`, `Plan`, `claude`) en este repositorio?** Cierra una puerta grande, pero esta misma auditoría corrió en uno de ellos.
4. **¿Qué manda en la primera línea del mensaje?** `human-gate.md:10` pide la línea de clasificación; `human-communication/SKILL.md:57` pide TIPO + resultado. No caben las dos.
5. **¿La regla de configuración prohíbe `grep` y `sed`, o solo pide no asumir que existen?** La herramienta Bash de este equipo es Git Bash y el repositorio los usa.
6. **Push: ¿la regla 10 se mantiene siempre?** Pediste push tres veces; el agente lo hizo una y lo negó dos. O la regla admite «con orden explícita», o el push queda siempre en tus manos.
7. **Regla 7 frente a regla 13.** «Economía de tokens, prioridad número uno» y «la eficiencia nunca es motivo de prioridad» se leen como opuestas. Hay que decir cuál vale.
8. **Prueba de concepto con landing page:** ¿vuelve al backlog con su propia fila, o se descarta?
9. **Código que vigila:** ¿quién puede tocar `tools/internal/closing/`, `.claude/` y `.aquas-governance/agents/`, y con qué marca de aprobación tuya?
10. **Modo de permisos:** ¿desactivas el modo bypass, y en qué archivo? Los informes 2 y 3 dan lugares distintos.
11. **¿Quién hace los commits?** No hay regla escrita; hoy los hace la sesión principal con `git` libre.
12. **`orchestrator.md:10` omite al `reviewer`:** ¿es un olvido o es intencional?
13. **Fila 105 a medias:** 16 archivos sin commit. ¿Se termina, se guarda como está o se descarta?
14. **¿Qué significa «bloqueado» en estas matrices?** Hoy el informe 2 y el 3 cuentan distinto. Recomendación: una sola definición, la estricta (el código lo impide, hay prueba y no depende de que el agente quiera usar el comando).

## Cifras corregidas, en un solo lugar

| Dato | Decía | Es | Certeza |
|---|---|---|---|
| Mensajes reales del humano | 183 | 186 | VERIFICADO |
| Llamadas Bash con Python, hilo principal | 219 | 264 | VERIFICADO |
| … después del 29-nov 22:45Z | 124 | 150 | VERIFICADO |
| … después de la restricción real (30-nov 21:03:33Z) | — | 11 de 19 llamadas Bash | VERIFICADO |
| Llamadas Bash que nombran `backlog.json` | 17 / 11 | 58 / 40 (55 / 38 leen el contenido) | VERIFICADO / PROBABLE |
| Mensajes #1–#91 en `.aquas-governance` | 91 | 90 (la #79 es automática, en la raíz) | VERIFICADO |
| Mensajes sin registro tras el #49 | 41 | 42 con sus propios datos, más 3 no cruzados | NO CONFIRMADO de forma independiente |
| Fecha de la restricción del human-gate | 29-nov 22:45Z | 30-nov 21:03:33Z (`33aea54`) | VERIFICADO |
| Reglas del canon | 46 (3/10/33) | 46 filas se confirman; estricto 3/7/36; faltan al menos 7 sub-reglas | VERIFICADO / PROBABLE |
| Reglas de agentes y skills | 157 (29/14/114) | aritmética confirmada; estricto 21/14/122; falta «un turno por necesidad» | VERIFICADO / PROBABLE |
