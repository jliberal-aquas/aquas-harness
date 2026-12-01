---
sources:
  - .aquas-governance/agents/atlas.json
  - tools/internal/canon/agents.go
  - tools/internal/session/root.go
  - tools/internal/session/io.go
  - .aquas-governance/skills/human-communication/SKILL.md
  - tools/internal/canon/compile.go
  - tools/internal/canon/skills.go
  - .aquas-governance/agents/human-gate.md
  - .aquas-governance/skills/human-gate/SKILL.md
  - .aquas-governance/skills/orchestrate/SKILL.md
verified: 4d897ce
---

# Eficiencia del arranque

> **En una frase.** Cada [rol](../../GLOSSARY.md) arranca con una carga fija de contexto; el [atlas](../../GLOSSARY.md) declara las herramientas mínimas de cada rol y `aquas compile` las escribe en la cabecera del agente, y el arranque se mide antes y después con la misma [tarea](../../GLOSSARY.md) de sondeo.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md). Cada caja se explica en un apartado de esta misma página:

```mermaid
flowchart LR
  A[Medir antes] --> B[Declarar tools] --> C[Compilar] --> D[Medir después]
```

- [Medir antes](#medir-antes): la línea base de cada rol.
- [Declarar tools](#declarar-tools): el atlas lista las herramientas de cada rol.
- [Compilar](#compilar): `aquas compile` escribe la lista en `.claude/agents/<rol>.md`.
- [Medir después](#medir-después): la misma tarea de sondeo, con la lista aplicada.

## Lo que ya sabes

Un [trabajador](../../GLOSSARY.md) recibe, antes de leer su tarea, las instrucciones de su rol, sus skills y la definición de cada herramienta que el [arnés](../../GLOSSARY.md) le ofrece. Sin lista `tools`, el arnés le ofrece todas. Esa carga se paga en cada arranque, así que se mide en vez de suponerla.

## Entrada

Lo que llega en el [caso conductor](../../GLOSSARY.md): la misma tarea de sondeo para cada rol, sin lista `tools` compilada.

```mermaid
flowchart TD
  subgraph T["Tarea de sondeo"]
    direction TB
    t1[/"Lee README.md en la raíz si existe y di de qué trata"/]
  end
  subgraph M["Medida"]
    direction TB
    m1[/"input + cache_write + cache_read de la primera respuesta"/]
  end
  T ~~~ M
```

## Resultado

La cifra es el contexto de arranque de la primera respuesta del subagente, leída de su transcript. No se fija ningún umbral.

```mermaid
flowchart TD
  subgraph K1["orchestrator"]
    direction LR
    a1[/"antes 64-66K"/] == tools ==> b1[/"después 22.8K"/]
  end
  subgraph K2["implementer"]
    direction LR
    a2[/"antes 70-72K"/] == tools ==> b2[/"después 22.8K"/]
  end
  K1 ~~~ K2
```

Mediciones del 2026-11-29 (commit 7af1332, con cambios sin commit):

| Rol | Antes (tokens) | Después (tokens) |
|---|---|---|
| `orchestrator` | 64-66K | 22 825 |
| `architect` | 63-69K | 19 679 |
| `implementer` | 70-72K | 22 767 |
| `qa` | 64-69K | 18 638 |
| `reviewer` | 72-74K | 23 703 |
| `auditor` | 68-69K | 18 828 |
| `reader` | 19K | 16 322 |

## Medir antes

La línea base se midió el 2026-11-29 con la tarea de sondeo de arriba, antes de aplicar la lista `tools`: los subagentes recibían la lista completa de herramientas. Las cifras de la columna «Antes» son rangos de varias medidas.

## Declarar tools

Se diseñó así para que cada rol cargue solo las definiciones de las herramientas que usa. El atlas lista por rol:

- `orchestrator`: Agent, Bash, Read, Write, Edit, Glob, Grep.
- `architect`: Bash, Read, Write, Glob, Grep, WebFetch.
- `implementer`: Bash, Read, Write, Edit, Glob, Grep, WebFetch.
- `qa`, `reviewer` y `auditor`: Bash, Read, Write, Glob, Grep.
- `reader`: Read, Grep, Glob (sin cambio).
- `human-gate`: Agent, Bash, Write, Skill, SendMessage (ver [Sesión principal](#sesión-principal)).

Además, `human-communication` pasó de regla de `.claude/rules/` a skill; solo la sesión principal la recibe, como estilo de salida (ver [Compilar](#compilar)).

## Compilar

`aquas compile` escribe la lista en la línea `tools` de la cabecera de cada agente y no genera `.claude/skills/human-communication/`. Con `aquas compile -check` se comprueba que lo escrito coincide con las fuentes.

Las reglas de comunicación se cargan de forma determinista solo en la sesión principal: `aquas compile` genera `.claude/output-styles/human-communication.md` desde la skill `human-communication` y declara `outputStyle` en `.claude/settings.json`. Solo emite la skill en `.claude/skills/` si el arnés no tiene carpeta de estilos de salida; con carpeta, llega una sola vez, como estilo, y el `human-gate` ya no la carga con `Skill` (8,7 KB repetidos en su historial). Los trabajadores no lo reciben, porque la [documentación oficial](https://code.claude.com/docs/en/output-styles.md) dice que el estilo aplica a la conversación principal y que los demás subagentes usan su propio prompt.

El mensaje al humano es cuerpo más tablero de diez campos: primero el cuerpo explica con las reglas de comunicación; al final el tablero sale una sola vez, cada campo nombra en pocas palabras lo explicado con «(arriba)» y lleva ítems numerados, uno por línea.

## Medir después

El [orquestador](../../GLOSSARY.md) reinició la sesión para que el arnés tomara la lista compilada, y lanzó la misma tarea de sondeo a cada rol. En los siete sondeos el arnés entregó exactamente la lista `tools` compilada más `SubagentHandback`, y todos terminaron. El único error de herramienta de cada transcript fue «File does not exist» al buscar `README.md`, que no existe en la raíz.

Un primer sondeo, hecho antes de reiniciar la sesión, recibió la lista completa de herramientas. Se descartó y no figura en la tabla.

## Sesión principal

El `human-gate` declara `tools: Agent, Bash, Write, Skill, SendMessage` y las skills `grill-with-docs` y `human-gate`. Sin Read, Edit, Grep ni Glob, lo que haya que leer del repositorio lo trae el `reader`, y el [backlog](../../GLOSSARY.md) se consulta con la salida de `aquas backlog`. Según la [documentación oficial](https://code.claude.com/docs/en/sub-agents), con `--agent` el hilo principal toma las restricciones de herramientas del subagente.

Medición del 2026-11-30 con `claude -p "Responde solo: ok" --output-format json`, desde la raíz (con cambios sin commit). El número y los bytes de las definiciones de herramientas salen del registro `api-request-shape` del transcript de la sesión (JSON compacto de cada definición), y el contexto es `input + cache_write + cache_read` del primer `usage`. No se fija ningún umbral.

| | Antes | Después |
|---|---|---|
| Definiciones de herramientas de la petición | 16 | 7 |
| Bytes de esas definiciones | 73 818 | 18 333 |
| Contexto de la primera respuesta (tokens) | 56 903 | 37 305 |

`SendMessage` queda usable: una sesión `claude -p` con el `human-gate` lanzó un `reader`, cargó la skill `human-gate` con `Skill` y envió un `SendMessage` al `reader` ya terminado, sin error de herramienta faltante.

## Guarda de la carpeta de arranque

Claude Code lee `.claude/settings.json` solo de la carpeta donde se abrió la sesión ([documentación oficial](https://code.claude.com/docs/en/settings)). Una sesión abierta en `.aquas-governance/` o `.product-governance/` no carga el [human-gate](../../GLOSSARY.md) ni sus hooks, y trabaja sin gobierno. Se diseñó así para que esa sesión no responda: el único evento de hook que puede detener un mensaje es `UserPromptSubmit` ([hooks](https://code.claude.com/docs/en/hooks)), así que la guarda vive en un `.claude/settings.json` dentro de cada carpeta de [capa](../../GLOSSARY.md).

```mermaid
flowchart TD
  Q{"¿El cwd de la sesión es el root de .aquas-governance/config/settings.json?"}
  Q -- sí --> A(["el mensaje sigue"])
  Q -- no --> B(["decision block con el aviso de abrir la sesión en el root"])
```

- El atlas declara `outside_root_events: {"prompt": "session-root"}`. `aquas compile` lo traduce a un único hook `UserPromptSubmit` y lo escribe en `.aquas-governance/.claude/settings.json` y `.product-governance/.claude/settings.json`; rechaza un evento que el arnés no traduce o un chequeo distinto de `session-root`.
- `aquas hook -harness claude-code session-root` lee el `cwd` del mensaje, lo compara con el campo `root` y responde. En Windows no distingue mayúsculas ni `/` de `\`.
- Límite: solo cubre las carpetas de las capas. Una sesión abierta en `tools/`, `docs/`, `product/` o más hondo no lee ningún `.claude/settings.json`, y la guarda no corre.

Salida real del 2026-11-30 (con cambios sin commit), con el `cwd` del mensaje en `.aquas-governance`. El JSON del mensaje (`entrada.json`) es:

```text
{"cwd":"D:\\Sillicon Saint\\AQUAS\\Projects\\aquas-harness\\.aquas-governance"}
```

Comando y salida, sin editar:

```text
$ cd .product-governance && go run -C "D:/Sillicon Saint/AQUAS/Projects/aquas-harness" ./tools/cmd/aquas hook -harness claude-code session-root < entrada.json
{"decision":"block","reason":"Sesión abierta en D:\\Sillicon Saint\\AQUAS\\Projects\\aquas-harness\\.aquas-governance, fuera de la raíz D:/Sillicon Saint/AQUAS/Projects/aquas-harness: aquí no cargan .claude/settings.json, el human-gate ni sus hooks. Cierra esta sesión y ábrela en D:/Sillicon Saint/AQUAS/Projects/aquas-harness."}
```

## Esperar a cada trabajador

En los needs 2 y 17 el orquestador devolvió hallazgos a un trabajador con `SendMessage` y terminó «waiting for its report». Le pasó a 5 de 21 orquestadores; a los otros 16 no. La causa es que `SendMessage` reanuda al subagente en segundo plano. La documentación oficial lo dice así (https://code.claude.com/docs/en/sub-agents): «When Claude sends a completed subagent a message with the `SendMessage` tool, the subagent can resume in the background without a new `Agent` invocation.»

El control tiene dos partes:

- `checkAtlas` rechaza, con el rol y el problema en el error, un rol que no es `default_agent` y no declara `tools`, o que trae `SendMessage` o `Monitor`. El `human-gate` (el `default_agent`) conserva `SendMessage`.
- Los pasos 4 y 5 de la skill `orchestrate` dicen que devolver un trabajo es lanzar un trabajador nuevo con la misma `task`, su `result` anterior y los hallazgos en `inputs`, y esperar su `result` antes de seguir.

## Síntesis

```mermaid
flowchart TD
  Q{"¿El rol declara tools?"}
  Q -- sí --> A(["carga solo esas herramientas"])
  Q -- no --> B(["carga todas las del arnés"])
```

El arranque de cada rol depende de lo que el arnés le ofrece. Una consecuencia directa: agregar una herramienta a un rol es una decisión de costo, y se mide con la misma tarea de sondeo.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

- La cifra de cada sondeo es `input + cache_write + cache_read` del primer `usage` de `subagents/agent-<id>.jsonl`.
- La lista recibida se lee de `agent-<id>.prefix.json` (`toolNames`).
- Los sondeos «después» están en `product/work/turns/20261129-171630/need9/probe-after.json`.

</details>

## Cómo se construyó

La decisión de medir en vez de fijar topes está en [ADR 0020](../adr/0020-efficiency-by-measurement-and-split-closing-check.md). Estas mediciones corresponden a las tajadas S3 y S6 de la [feature](../../GLOSSARY.md) `efficiency`.
