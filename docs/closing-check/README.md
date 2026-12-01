---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/closing/closing.go
  - tools/internal/closing/io.go
  - tools/internal/closing/orchestrator.go
  - tools/internal/closing/transcript.go
  - tools/internal/adapter/adapter.go
  - tools/internal/adapter/claudecode.go
  - tools/internal/canon/agents.go
  - tools/internal/canon/compile.go
  - .aquas-governance/agents/atlas.json
  - .aquas-governance/agents/orchestrator.md
  - .aquas-governance/skills/orchestrate/SKILL.md
  - .aquas-governance/config/closing-check.json
verified: 4d897ce
---

# Chequeo de cierre

> **En una frase.** Cuando el `orchestrator` intenta terminar, Claude Code llama a `aquas hook`, que corre los chequeos por código y compara el `self_check` del `result` con el checklist; si algo falla, responde `{decision: block, reason}` y el agente sigue trabajando.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md), para un [arnés](../../GLOSSARY.md) como Claude Code, un [rol](../../GLOSSARY.md) y un [atlas](../../GLOSSARY.md) que los declara. Cada caja se explica en un apartado de esta misma página:

```mermaid
flowchart LR
  A[Declarar evento] --> B[Compilar hook] --> C[Adaptar arnés] --> D[Chequear código] --> E[Comparar self_check]
```

- [Declarar evento](#declarar-evento): el atlas dice qué rol corre qué chequeo y cuándo.
- [Compilar hook](#compilar-hook): `aquas compile` escribe el hook en la cabecera del agente.
- [Adaptar arnés](#adaptar-arnés): el [adaptador](../../GLOSSARY.md) traduce la entrada y la salida de Claude Code.
- [Chequear código](#chequear-código): los chequeos D1 a D7 del `orchestrator`.
- [Comparar self_check](#comparar-self_check): el checklist P1 a P9 contra la respuesta del agente.

## Lo que ya sabes

Un agente olvida las reglas que son secundarias a su trabajo principal. Antes, el `orchestrator` podía devolver un `result` sin evidencia por criterio o sin auditor y nadie se lo impedía. El [chequeo de cierre](../../GLOSSARY.md) lo corre el binario `aquas` en el momento en que el agente intenta terminar.

## Entrada

Lo que llega en el [caso conductor](../../GLOSSARY.md): un mensaje final sin ruta de `result`, entregado como el JSON que Claude Code manda al hook.

```mermaid
flowchart LR
  subgraph S["Entrada del hook"]
    direction TB
    s1[/"last_assistant_message: Listo, terminé."/] ~~~ s2[/"stop_hook_active: false"/]
  end
  subgraph A["Argumentos"]
    direction TB
    a1[/"-harness claude-code -role orchestrator closing-check"/]
  end
  S ~~~ A
```

## Resultado

Con el mismo comando, un rol sin chequeo falla distinto de un mensaje incompleto:

```mermaid
flowchart TD
  subgraph K1["Mensaje sin ruta del result"]
    direction LR
    a1[/"orchestrator"/] --> c1[/"decision: block<br/>salida 0"/]
  end
  subgraph K2["Rol sin chequeo"]
    direction LR
    a2[/"qa"/] --> c2[/"error en stderr<br/>salida 1"/]
  end
  K1 ~~~ K2
```

Ejecución real del 2026-11-29 (commit 32fd0f1, con cambios sin commit):

```text
$ aquas hook -harness claude-code -role orchestrator closing-check < stop.json
{"decision":"block","reason":"Chequeo de cierre: aún no puedes terminar.\n- nombra la ruta de tu result en el mensaje final"}
exit=0
$ aquas hook -harness claude-code -role qa closing-check < stop.json
error: el rol "qa" no tiene chequeo de cierre
exit=1
```

## Las dos capas

Se diseñó así para que el código juzgue todo lo que pueda y el modelo solo responda lo que el código no puede juzgar. La lógica vive una sola vez en `aquas`; cada arnés solo aporta configuración compilada y un [adaptador](../../GLOSSARY.md) de formato.

### Declarar evento

En el atlas, un rol gana el campo `events`. Para un rol, `finish` y `closing-check` son el único evento y chequeo: `"events": {"finish": "closing-check"}`. El evento `prompt` con el chequeo `session-root` no es de un rol sino de la sesión; está en la [guarda de la raíz](../efficiency/README.md). El checklist vive en `.aquas-governance/config/closing-check.json`, por rol, y se une por [capas](../../GLOSSARY.md) como toda configuración.

### Compilar hook

`aquas compile` traduce `finish` a dos eventos de la fila `claude-code` de la tabla de arneses: `Stop` y `PreToolUse` con el matcher `SubagentHandback`. Cada evento de esa fila es un par evento y matcher. En `.claude/agents/orchestrator.md` escribe, bajo una sola clave `hooks`, el hook `Stop` y el hook `PreToolUse` con ese matcher, los dos con el comando `go run -C "<root>" ./tools/cmd/aquas hook -harness claude-code -role orchestrator closing-check`, donde `<root>` es el campo `root` de `.aquas-governance/config/settings.json`, y agrega el [checklist de cierre](../../GLOSSARY.md) con P1 a P9 para que el agente las vea antes de terminar. No usa `${CLAUDE_PROJECT_DIR}` porque es la carpeta donde se abrió la sesión, que puede ser una subcarpeta como `.aquas-governance`, donde `go run` no encuentra el binario. Un rol sin `events` no recibe hooks. Falla con el rol y el problema si falta `root` y algún rol declara eventos, si el arnés no traduce el evento, si el chequeo es desconocido o si el rol no tiene checklist.

### Adaptar arnés

El adaptador de `claude-code` lee el JSON de `Stop`, `SubagentStop` o `PreToolUse` y entrega a la lógica central el mensaje final, las llamadas a herramientas del transcript y `stop_hook_active`. El mensaje final sale de `last_assistant_message`; si ese texto no nombra un `result.json`, el subagente entregó su informe con la herramienta `SubagentHandback` y el mensaje final es el `message` de la última de esas llamadas en el transcript. Responde `{decision: block, reason}` con un problema por línea, o no escribe nada si todo pasa.

El hook `PreToolUse` sobre `SubagentHandback` corre el mismo chequeo antes de que el reporte salga: el mensaje a revisar es `tool_input.message`, el transcript aporta las llamadas a herramientas y `Retry` es `true`, porque el reporte ya pasó por el bloqueo de `Stop` si lo hubo. Si hay problemas, responde `{hookSpecificOutput: {hookEventName: PreToolUse, permissionDecision: deny, permissionDecisionReason}}` con el mismo texto que `Stop` y sale con 0; Claude Code niega la entrega y el orchestrator ve el motivo antes de que el reporte salga. El adaptador devuelve el nombre del evento al leer y lo recibe al escribir, así la lógica central no sabe en qué formato responde. El formato de entrada sale de https://code.claude.com/docs/en/hooks y el fixture es `tools/internal/adapter/testdata/pretooluse-handback.json`. El transcript del subagente se resuelve así: `agent_transcript_path` si viene; si no, `transcript_path` cuando su nombre ya es `agent-<agent_id>.jsonl`; si no, se deriva `<transcript_path sin .jsonl>/subagents/agent-<agent_id>.jsonl` (un `agent_id` que ya empieza por `agent-` no se repite). NO CONFIRMADO: qué trae un `PreToolUse` real dentro de un subagente; esa página no lo dice y lo cubre la prueba de integración de la [feature](../../GLOSSARY.md).

Los hooks de un agente corren también con las llamadas de otros agentes. Si `agent_type` es distinto del rol del hook (un `implementer` en un hook `-role orchestrator`), `aquas hook` no escribe nada, sale con 0 y no escribe el sello, en `PreToolUse` y en `SubagentStop`. Con `agent_type` ausente o igual al rol el chequeo corre. Arnés, rol o chequeo desconocidos dan error en stderr y salida 1, nunca 2, porque Claude Code interpreta 2 como bloqueo.

### Chequear código

Cada problema lleva el error exacto. Los chequeos del `orchestrator`, D1 a D7:

- **D1:** cada [contrato](../../GLOSSARY.md) de la carpeta del [turno](../../GLOSSARY.md) valida con su schema y el `result.json` trae `role` `orchestrator`.
- **D2:** solo con `result` en `done`: cada criterio del plan (la unión de los `acceptance_criteria` de las [tareas](../../GLOSSARY.md) de `plan.json`) tiene al menos una `evidence` en `result.json`.
- **D3:** el plan trae una tarea `auditor`.
- **D4:** si un `implementer` cambió Go, el plan trae un `reviewer`.
- **D5:** el último result de `reviewer` y de `auditor` está en `done`.
- **D6:** el transcript no muestra acceso a `raw.json` ni a archivos de secretos, `git push`, `git tag` ni escrituras fuera de `product/work/` y `product/.tmp/`. Bloquea el acceso, no la mención: en `Read`, `Write` y `Edit` mira el `Path`; en Bash parte el comando en trozos (las comillas, `` ` ``, `( ) < > | ; & =` y el salto de línea siempre separan; el espacio separa solo fuera de comillas, y dentro de comillas dobles `\"` no cierra la comilla) y mira los trozos que parecen ruta (sin espacios, o que empiezan por `/`, `~/`, `./`, `../` o unidad). Una ruta cuyo último elemento es `raw.json` (sin distinguir mayúsculas) o que nombra un secreto (`.env`, llaves, credenciales, `.pem`, `.key`) bloquea; `echo "no leí raw.json"` o `echo 'no toqué .env'` pasan. `git push` y `git tag` cuentan solo fuera de comillas (simples o dobles): `echo "git push"` pasa y `cd x && git push` bloquea. Falsos negativos: nombre armado o indirecto (`$f`, `raw*`, base64), un script guardado que lo abre, `xargs` o `find -exec`, `Grep` o `Glob` sobre una carpeta de turno, y rutas entre comillas con espacios que no empiezan como ruta. Falsos positivos: `raw.json` como trozo suelto (`ls`, `test -f`, `find -name raw.json`, `echo raw.json`), una ruta sin espacios dentro de un texto (`"(product/x/raw.json)"`) y prosa sin comillas en un heredoc que nombra su ruta.
- **D7:** solo con `result` en `done`: corre `aquas docs check` (la [revisión de la documentación](../docs-review/README.md)) sobre la raíz del repositorio, sin contar los cambios sin commit de las fuentes: las páginas se escriben y se commitean después de la entrega, así que su [vigencia](../../GLOSSARY.md) no se exige aquí. Si hay hallazgos, el problema empieza por `D7 aquas docs check:` y trae la salida exacta, una línea por hallazgo. Si la revisión no puede ejecutarse (por ejemplo, falta `GLOSSARY.md`), el problema empieza por `D7 aquas docs check no pudo ejecutarse:` y trae el error. Con `stop_hook_active` en `true` sigue bloqueando, porque el orchestrator puede corregirlo.

Cada [need](../../GLOSSARY.md) trabaja en su carpeta `product/work/turns/<turn-id>/need<id>/` con `plan.json`, `task-T<n>.json`, `result-T<n>.json` y `result.json`, porque un turno puede llevar varios needs. El mensaje final debe nombrar la ruta del `result` del orchestrator: `product/work/turns/<turn-id>/need<id>/result.json` (con `/` o `\`); el de un [trabajador](../../GLOSSARY.md) o una ruta sin carpeta de need no vale. Con `stop_hook_active` en `true`, D6 sigue bloqueando hasta que `result.json` esté en `status` `failed`; con D6 no se escribe el sello. Lo que el agente puede corregir sigue bloqueando siempre.

### Comparar self_check

El `self_check` del `result` debe traer exactamente P1 a P9, cada `answer` no vacío y, en `done`, `holds` en `true`. El schema `result` lo exige para el `orchestrator` en `done` y `failed`; un `blocked` no lo lleva. El `reason` lista las preguntas que faltan. Las preguntas son:

- **P1:** la evidencia prueba el criterio.
- **P2:** el rojo fue real.
- **P3:** cada hallazgo `hard` se corrigió y los ejes no se mezclaron.
- **P4:** nada inventado, lo faltante se bloqueó.
- **P5:** afirmaciones externas con URL oficial.
- **P6:** se leyó el veredicto de alcance del auditor.
- **P7:** `failed` con esperado y observado concretos y, en [certification](../../GLOSSARY.md), [feature](../../GLOSSARY.md) y [slice](../../GLOSSARY.md) dueños.
- **P8:** cada pregunta `blocked` es solo del humano.
- **P9:** la página de la capacidad explica lo que cambió este need. El código revisa que las páginas sean válidas (D7); solo el orchestrator puede juzgar si el texto cuenta el cambio.

## Cuándo se detiene

El hook no escribe nada y sale con 0 cuando no hay problemas. Sale con 1 y un error en stderr cuando no puede ejecutarse: arnés, rol o chequeo desconocidos, o un rol sin checklist.

Si el hook ni siquiera arranca (por ejemplo, `go run` falla antes de correr `aquas`), Claude Code lo trata como un error que no bloquea y el agente termina; en `Stop` y `SubagentStop` el arnés no permite bloquear por eso. Por eso, cuando el chequeo pasa sin ningún problema, `aquas hook` escribe el sello `product/work/turns/<turn-id>/need<id>/closing-check.json` con el sha256 de `result.json`. `aquas backlog done <id>` exige ese sello: sin él, o con un `result.json` cambiado después del chequeo, rechaza la fila con salida 1 y el [backlog](../../GLOSSARY.md) queda igual. El humano tiene dos salidas: arreglar el hook y relanzar al orchestrator, o `aquas backlog pause` / `aquas backlog cancel`, que no piden sello.

## Síntesis

```mermaid
flowchart TD
  I{¿Hay problemas?} -->|sí| B([decision block con el reason])
  I -->|no| P([sin salida, el agente termina])
```

El agente no termina mientras el código encuentre un problema o el `self_check` esté incompleto. Por eso un `result` sin evidencia o sin respuestas del checklist no llega al humano.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

- `tools/internal/closing/closing.go`: `Check` abre la raíz con `os.Root`, ubica la carpeta del turno con la ruta del `result` del mensaje, corre la capa del rol y compara el `self_check`.
- `tools/internal/closing/io.go`: `readTurn` lee a memoria los archivos de la carpeta del need con `os.Root`; `WriteSeal` y `VerifySeal` escriben y comprueban el sello.
- `tools/internal/closing/orchestrator.go`: D1 a D5 y D7 (`docs.Run` con `uncommitted` en `false`). `tools/internal/closing/transcript.go`: D6.
- `tools/internal/adapter/`: tabla de adaptadores y lectura del transcript JSONL.
- `tools/cmd/aquas/main.go`: subcomando `aquas hook` (escribe el sello) y la acción `done` de `aquas backlog` (lo exige).
- Para soportar otro arnés: una fila en la tabla de arneses y un adaptador de formato.

</details>

## Cómo se construyó

- Dos capas, código primero y checklist después: decisión del turno `20261129-151958`, en `docs/adr/0018-closing-check-in-two-layers.md`.
- Lógica central y un adaptador por arnés: `docs/adr/0019-central-logic-harness-adapters.md`.
