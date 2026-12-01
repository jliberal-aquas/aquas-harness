# Libro de pedidos · aquas-harness · 2026-11-29

Base: main 7af1332 (50 commits, 16 sin push). Solo lectura. Controles corridos en esta sesión:
- `go test ./tools/...` -> PASA (7 paquetes ok).
- `go vet ./tools/...` -> PASA (sin salida).
- `aquas compile -check` -> PASA (exit 0, todo «sin cambios»).
- `aquas docs check` -> PASA (47 páginas revisadas, 0 hallazgos).
- `aquas validate backlog` (backlog.json y backlog-archive.json) y `validate feature` (efficiency) -> PASA.
- `aquas hook ... closing-check` con entrada vacía -> bloquea con «nombra la ruta de tu result» (comportamiento esperado, PASA).
- `gofmt -l tools` -> FALLA: lista 9 archivos (probable fin de línea CRLF; no hay control que lo exija).
- `aquas backlog next` -> devuelve la fila 21 (inbox), no efficiency S2.

Omitidos por no ser pedidos: confirmaciones («Sí», «Sí, las cuatro»: U2, U9, U10, U17, U30, U32, U41, U45, U47, U51, U62, U63, U69, U71, U73, U74, U85), el mensaje de prueba U76, resúmenes de compactación (U53, U72), quejas puras y la pregunta 10 de U28 (descartada en el mismo mensaje).

| U# | pedido | estado | evidencia | control determinista | ¿funciona? |
|---|---|---|---|---|---|
| U1 | Compilar el canon a la carpeta del arnés (.claude), sin carpeta central de distribución, con buenas prácticas Go/SOLID | HECHO | 2eed916, e898626; `.claude/` generado | `aquas compile -check`, go test canon | PASA |
| U4 | Identificadores en inglés y comentario de máx. 2 líneas por función, escrito en la skill de Go | HECHO | 74eb64a; `.aquas-governance/skills/go-engineering/SKILL.md:40,86` | ninguno (solo texto de skill; `go vet` no lo exige) | NO PROBADO |
| U3,U5,U22,U27,U34,U37,U42,U54,U56,U58,U77,U79,U84,U87,U88 | Hacer commit cuando el dueño lo pide | HECHO | `git log` (50 commits, pares código+docs) | ninguno | NO PROBADO |
| U6 | Empujar al repo remoto | HECHO | remoto `origin` configurado; hoy `ahead 16` (push lo corre el humano, regla 10) | ninguno | NO PROBADO |
| U7,U8 | Skill `capability-docs` en el canon, docs en `docs/` con resumen, diagramas Mermaid, enlaces y ejemplo end-to-end | HECHO | 018d405, 852a1c0; `skills/capability-docs/SKILL.md:3,16` | `aquas docs check` | PASA |
| U8 | Parámetro de config que permita escribir docs fuera de product (central_repo) y docs fuera de la compilación | HECHO | `.aquas-governance/config/settings.json` (`central_repo: true`); regla 8; docs/adr/0001 | ninguno (la regla 8 es texto; ningún hook impide escribir fuera de product en instancias) | NO PROBADO |
| U11 | Sin referencias a ADR en archivos de contexto; regla permanente | HECHO | `governance-directives/rules.md` regla 11; grep de «ADR n» en canon/skills/rules: 0 coincidencias | ninguno (solo el grep manual de esta auditoría) | NO PROBADO |
| U12,U13,U39,U59 | Borrar temporales de `product/.tmp` y mantenerla limpia | PARCIAL | hoy hay 41 entradas, incluye 6 `.py`; 0 rastreadas por git (.gitignore sin commit) | ninguno | FALLA (41 entradas) |
| U18,U19,U20,U21 | Docs como manual de referencia (sin preguntas de predicción), cambio a la skill y páginas rehechas | HECHO | 852a1c0, 4335afa; docs/canon-compilation/ | `aquas docs check` (no detecta preguntas de predicción) | PASA |
| U26 | Texto legible en las cajas amarillas de los diagramas | HECHO | 4335afa | ninguno | NO PROBADO |
| U28 | Modelos y esfuerzo por rol: HG medium, orquestador medium, arquitecto high, implementador medium, QA medium, lector low | HECHO | atlas.json y frontmatter `.claude/agents/*.md`: HG opus-5-5 medium, orch opus-5-5 medium, architect opus-5-5 high, impl sonnet-5-5 medium, qa sonnet-5-5 medium, reader haiku-5-5 low (coinciden atlas y frontmatter) | `aquas compile -check` (sincroniza atlas y frontmatter; no valida que el ID exista) | PASA |
| U28 | «El editor queda en High» | NO HECHO | rol «editor» no existe en el roster; ambiguo (¿reviewer?). El reviewer quedó en medium por U43 | ninguno | NO PROBADO |
| U29,U43 | Auditor en Fable medium; reviewer en Opus medium; ID de modelo exacto | PARCIAL | auditor `claude-fable-5-2` (el dueño dijo «Fable es 5.5»), reviewer `claude-opus-5-5` medium (b299e62). Discrepancia del ID de Fable sin verificar | ninguno | NO PROBADO |
| U28 | Compilación crea los archivos de cada arnés (settings.json con agente por defecto) | HECHO | `.claude/settings.json` = `{"agent":"human-gate"}` | `aquas compile -check` | PASA |
| U28 | Nombres técnicos en inglés (nada de `pedidos/`); regla en directivas | HECHO | regla 12, 6a9ea10; `product/work/turns/` | ninguno | NO PROBADO |
| U28 | Cada turno en `work/turns/<id>/` con raw, refinamiento, need y respuesta, todo tipado y validado | HECHO | `product/work/turns/*/raw.json,turn.json`; contratos; 27a6037, 917cee3 | `aquas validate <tipo>` y go test contract | PASA |
| U28 | Tipos de contrato definidos; «tarea» en vez de «tramo»; slice reservado | HECHO | docs/adr/0005, 0009; `config/contracts/` (10 schemas) | go test contract | PASA |
| U28 | Validador `aquas validate` como control que bloquea | HECHO | 917cee3, e898626 | `aquas validate`, go test contract | PASA |
| U29 | Compilar siempre el canon completo y sellado para el arnés configurado | HECHO | `compile.go`; compile -check | `aquas compile -check` | PASA |
| U29 | Un commit por unidad de trabajo probada; un push general al final | HECHO | patrón de `git log` | ninguno | NO PROBADO |
| U29 | «Anota el cambio de la regla con el archivo método» | NO HECHO | sin evidencia; el pedido es ambiguo | ninguno | NO PROBADO |
| U31,U33,U44 | Documentar turno, refinamiento, human-gate, orquestadores; ADR de lo hecho | HECHO | docs/request-cycle/{README,receive-message,refinement,orchestration}.md; docs/adr/0001-0020 | `aquas docs check` (exige página a cada rol, atlas y skill) | PASA |
| U36,U37 | Mensajes de `docs check` en palabras y legibles | HECHO | e8510e1 (probable) | go test docs | PASA |
| U38 | Regla nueva en la skill capability-docs | HECHO | a391126 (probable) | ninguno | NO PROBADO |
| U40,U41,U42 | Skill de revisión de código Go (SOLID) comparada con go-engineering | HECHO | e1e2713; `skills/review/SKILL.md` | ninguno (el rol reviewer la aplica por skill) | NO PROBADO |
| U43 | Directiva: validar todo claim externo con fuente oficial vigente | HECHO | `governance-directives/rules.md` regla 6; b299e62 | ninguno (probabilístico; P5 del checklist del orquestador) | NO PROBADO |
| U43 | Un subagente puede llamar a otro (orquestador despacha workers) | HECHO | ADR 0013/0017; ciclo con workers en turno 20261129-022738 | ninguno | NO PROBADO |
| U46 | Comentario de documentación en `lineKind` | HECHO | ac2aef8 (probable) | ninguno | NO PROBADO |
| U48,U49,U50,U52 | AQUAS Driven Development: Initiative/Feature/Slice/Bug, backlog con un ítem en curso, orden bug>inbox>cert>slice, filas solo con paths | HECHO | f92dda8; docs/adr/0011-0016; `tools/internal/backlog/` | go test backlog, `aquas validate backlog` | PASA |
| U48,U50 | Certificación por feature con regresión de dependientes; roles por nivel (implementer rojo/verde, qa, reviewer, auditor; architect en ambas esquinas) | HECHO | ADR 0016, 0017; skills design/implement/verify/review/audit | go test backlog (certificación automática); el rojo real solo lo cubre P2, probabilístico | PASA |
| U55 | Hueco F3: campo para la propuesta del architect en result | HECHO | 8f8e287 | go test contract | PASA |
| U57 | Hallazgo F2: evidencia con el criterio correcto | HECHO | 32fd0f1 | ninguno | NO PROBADO |
| U60,U61,U62 | Hook de cierre del orquestador con checklist probabilístico en 2 capas (código + self_check) | PARCIAL | 094f150, 01a8aa0, b746f5d; `.claude/agents/orchestrator.md` frontmatter con hook Stop; `config/closing-check.json` P1-P8; prueba manual del hook bloqueó/pasó. Falta la prueba real dentro de Claude Code (certification fila 16 pausada, bug fila 17 pausado) | `aquas hook ... closing-check`, go test closing/adapter | PASA (unidad); NO PROBADO en Claude Code real |
| U61 | Mismo chequeo de cierre para implementer, qa y human-gate | EN BACKLOG (filas 12, 13, 14) | `closing-check.json` solo tiene la clave `orchestrator`; implementer/qa/human-gate sin hook; `.claude/settings.json` sin hook Stop | ninguno hoy | FALLA (3 roles sin hook) |
| U61,U75 | Lógica central en el binario, adaptador por arnés, regla en directrices de arquitectura | HECHO | `architecture-directives/rules.md` reglas 1-5; ADR 0019; `tools/internal/adapter/` | go test adapter; nada impide duplicar lógica por arnés | PASA (adaptador) |
| U64 | Prohibido usar acrónimos/códigos sin explicar al hablar con el dueño | PARCIAL | `.claude/rules/human-communication/rules.md` («Códigos siempre con descripción»); el dueño se queja otra vez en U82; checklist del human-gate pendiente (fila 14) | ninguno | FALLA (sin control; reincidió) |
| U65,U66,U67 | Eficiencia como directiva permanente: sin topes, anotar, evaluar, retrospectiva, sin bajar calidad | PARCIAL | ADR 0020; memoria `efficiency-not-caps.md`; initiative efficiency (S1 hecha 7fd0ef4; S2-S5 filas 8-11). No está en canon ni en reglas (grep «eficien» en canon/skills: 0) | ninguno | NO PROBADO |
| U68 | Optimizar contratos y partir el trabajo del implementer para no arrastrar «mochila» | EN BACKLOG (fila 10, efficiency S4) | feature.json de efficiency S4; sin código | ninguno | NO PROBADO |
| U69,U70 | Identificador del turno en todos los contratos (`turn_path`) | HECHO | 7fd0ef4; `contracts/{need,plan,task,result,answer}.schema.json` con `turn_path` | `aquas validate`, go test contract | PASA |
| U70 | Telemetría: JSON por turno, programa determinista que lea la telemetría del arnés (arnés, modelo, agente, tokens, herramientas, iteraciones, padre) | EN BACKLOG (fila 8, efficiency S2; retrospectiva fila 11, S5) | grep «telemetry» en tools/: 0 coincidencias; no existe `docs/efficiency/` | ninguno | NO PROBADO |
| U70 | Quitar la dependencia de efficiency sobre closing-check (partir closing-check) | HECHO | 8f57888, 7fd0ef4; filas 2-4 canceladas; feature cancel-certification (filas 6 y 15 hechas) | go test backlog | PASA |
| U75 | Leer la raíz desde el archivo de configuración y las otras 3 correcciones propuestas | HECHO | 01a8aa0 («el hook de cierre toma la raíz de settings.json») | go test closing | PASA |
| U75 | Auditoría de todo el gobierno con informe al auditor y luego POC con `claude -p` (landing page) midiendo directivas | EN BACKLOG (fila 20, inbox pausada) | turn 20261129-201031 en `refining`, sin refinar | ninguno | NO PROBADO |
| U77,U78 | Todo pedido queda como fila de backlog, nada solo en la memoria del chat | PARCIAL | filas 19, 20, 21 existen; U83, U86, U88, U89, U90, U93 no están en ningún `raw.json` ni backlog | ninguno (solo la skill human-gate; ningún hook registra cada mensaje) | FALLA (6 mensajes sin turno) |
| U77,U80 | Dar prioridad a tokens y atacar esa feature ya | PARCIAL | efficiency S1 hecha; S2 fila 8 priority 3 pendiente; `aquas backlog next` devuelve fila 21 (inbox) primero | `aquas backlog next` | FALLA (no devuelve efficiency) |
| U81 | Sin «trabas» entre features: la prioridad manual manda, no el bloqueo por dependencia | PARCIAL | `backlog.go:107-117` sigue bloqueando slices si la feature de la que dependen no está certificada; closing-check-roles (filas 12-14) depende de closing-check (cert fila 16 pausada) | go test backlog (prueba el bloqueo) | FALLA (el bloqueo sigue) |
| U82 | Usar siempre las reglas de comunicación; checklist para el human-gate | EN BACKLOG (fila 14 el checklist; fila 21 inbox) | `.claude/rules/human-communication/` compilado; sin hook en human-gate | ninguno | FALLA |
| U82,U91 | No repetir el resultado del turno 2 o 3 veces cuando lo manda un subagente | EN BACKLOG (fila 21, turn 20261129-204757) | sin refinar | ninguno | NO PROBADO |
| U82 | Confirmar que se compilan todos los archivos | HECHO | compile -check | `aquas compile -check` | PASA |
| U83,U86,U88,U93 | Explicar/investigar el cambio de directorio y evitar que vuelva a pasar con controles | PARCIAL | `audit-report.md:31,37`: el cwd nunca cambió; 1 intento de `change_directory` bloqueado. Ningún control ni fila de backlog para impedirlo | ninguno | NO PROBADO |
| U89 | Auditar el repo con workers y pasar el informe a Fable | PARCIAL | `product/.tmp/audit-20261129/audit-report.md` (3 workers de lectura); sin evidencia del paso a Fable | ninguno | NO PROBADO |
| U90,U93 | Analizar tokens llamada por llamada y los chats; momento del cambio de directorio | PARCIAL | `calls.csv`, `tokens.py`, `agentcalls.go` en `product/.tmp/audit-20261129/`; contenido no verificado aquí | ninguno | NO PROBADO |
| U91 | Usar Go y no Python (regla del repo) | NO HECHO | 6 `.py` en `product/.tmp` (edit*.py, mk.py, audit-20261129/tokens.py); la regla no está escrita en canon ni skills (grep «python»: 0) | ninguno | FALLA |
| U91 | Eficiencia de iteraciones por rol (orquestador, worker, QA); mejores prácticas | NO HECHO | turn 20261129-213532 sin commit y sin fila de backlog (solo S4 cubre un trozo) | ninguno | NO PROBADO |
| U91,U92 | Auditar el repo correcto (aquas-harness), no otro | HECHO | `audit-report.md` cabecera con la ruta correcta | ninguno | NO PROBADO |
| U91,U93 | Revisar todo lo pedido: hecho, documentado, controles, checklists por agente | PARCIAL | este libro (ledger.md) | los de arriba | PASA (compile/docs/test); faltan controles |
| U93 | Tools mínimas por rol (prometido hace ~8 h) | EN BACKLOG (fila 9, efficiency S3) | solo `reader` tiene `tools: Read, Grep, Glob`; architect, auditor, human-gate, implementer, orchestrator, qa, reviewer no tienen campo `tools` | ninguno | FALLA |
| U93 | Controles para que el agente no se salga de lo pedido | NO HECHO | sin evidencia ni fila | ninguno | NO PROBADO |
| U23 | Cuidado con los assets de escena (Higgsfield) | DESCARTADO POR EL DUEÑO | U25 («olvida lo del mensaje de higgsfield, no era aquí») | ninguno | NO PROBADO |

## Puntos pedidos explícitamente
- (a) Tools mínimas: no hecho. Atlas y frontmatter solo tienen `tools` en reader. Fila 9. VERIFICADO.
- (b) Checklist de cierre: solo orchestrator (P1-P8 en `closing-check.json`, hook en su frontmatter). Implementer, qa y human-gate: filas 12, 13, 14 pendientes; closing-check-roles depende de closing-check (fila 16 pausada) y el bloqueo de dependencias sigue activo. VERIFICADO.
- (c) Capacidades en docs/: 5 capacidades (request-cycle, canon-compilation, contract-validation, docs-review, aquas-driven-development) más closing-check; `docs check` PASA. No hay `docs/efficiency/` (la feature aún no tiene código). VERIFICADO.
- (d) Human-gate único que habla y registro de turnos: settings.json `agent: human-gate`, turnos en `product/work/turns/`; «único que habla» solo por texto de rol, sin control determinista; 6 mensajes del dueño (U83, U86, U88, U89, U90, U93) no quedaron en ningún turno. VERIFICADO.
- (e) Telemetría: `turn_path` hecho, `aquas telemetry` no existe (filas 8 y 11). VERIFICADO.
- (f) Lógica central y adaptadores: HECHO en regla, ADR 0019 y `tools/internal/adapter`; sin control que impida copiar lógica por arnés. VERIFICADO.
- (g) Modelos y esfuerzo: coinciden con U28/U29/U43; salvedad: ID de Fable `claude-fable-5-2` vs «5.5» dicho por el dueño (NO CONFIRMADO cuál es el correcto). VERIFICADO el frontmatter.
