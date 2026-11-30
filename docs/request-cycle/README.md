---
sources:
  - .aquas-governance/agents/atlas.json
  - .aquas-governance/agents/human-gate.md
  - .aquas-governance/agents/orchestrator.md
  - .aquas-governance/agents/implementer.md
  - .aquas-governance/agents/reviewer.md
  - .aquas-governance/agents/auditor.md
  - .aquas-governance/agents/architect.md
  - .aquas-governance/agents/qa.md
  - .aquas-governance/agents/reader.md
  - .aquas-governance/skills/human-gate/SKILL.md
  - .aquas-governance/skills/human-communication/SKILL.md
  - .aquas-governance/skills/grill-with-docs/SKILL.md
  - .aquas-governance/skills/orchestrate/SKILL.md
  - .aquas-governance/skills/review/SKILL.md
  - .aquas-governance/skills/audit/SKILL.md
  - .aquas-governance/skills/implement/SKILL.md
  - .aquas-governance/skills/go-engineering/SKILL.md
  - .aquas-governance/skills/design/SKILL.md
  - .aquas-governance/skills/verify/SKILL.md
verified: d2d1948
---

# Ciclo del pedido

> **En una frase.** Tu mensaje entra por el [human gate](../../GLOSSARY.md), que lo clasifica y lo refina con preguntas hasta tener un [contrato](../../GLOSSARY.md) `need`; el [orquestador](../../GLOSSARY.md) lo parte en [tareas](../../GLOSSARY.md) que hacen los [trabajadores](../../GLOSSARY.md), y el auditor exige evidencia de cada criterio antes de devolver un `result`.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md). Las dos primeras cajas las hace el human gate; las dos últimas, el orquestador y los trabajadores:

```mermaid
flowchart LR
  A[Recibir mensaje] --> B[Refinar necesidad] --> C[Orquestar tareas] --> D[Revisar y auditar]
```

- [Recibir mensaje](receive-message.md): abre el [turno](../../GLOSSARY.md), guarda tus palabras exactas y clasifica cada parte del mensaje.
- [Refinar necesidad](refinement.md): pregunta lo que falta hasta cerrar el contrato `need`.
- [Orquestar tareas](orchestration.md): convierte el `need` en un plan y despacha cada tarea a su trabajador.
- [Revisar y auditar](review-and-audit.md): revisa el código y comprueba que cada criterio tenga evidencia.

## Lo que ya sabes

Si un mismo agente conversa contigo y ejecuta a la vez, tus palabras, sus supuestos y sus decisiones quedan mezclados en el mismo chat: después nadie sabe qué pediste y qué decidió él. El gobierno separa las dos cosas. Un [rol](../../GLOSSARY.md) conversa y deja por escrito lo que se decidió; otros ejecutan solo eso, y cada entrega entre ellos es un JSON que valida el código con `aquas validate` (la [Validación de contratos](../contract-validation/README.md)).

## Entrada

Lo que llegó en el [caso conductor](driving-case.md): dos mensajes del humano en un mismo [turno](../../GLOSSARY.md).

```mermaid
flowchart TD
  m1[/"Mensaje 1: Agrega un comentario a una función."/] ~~~ m2[/"Mensaje 2: type lineKind"/]
```

## Resultado

Un bloque por etapa. Cada una deja archivos en `product/work/turns/20261129-015155/`:

```mermaid
flowchart TD
  subgraph K1["Human gate · el turno queda listo"]
    direction LR
    a1[/"raw.json: 2 mensajes"/] --> b1[/"turn.json: Q1 respondida<br/>need con AC1, AC2, AC3"/]
  end
  subgraph K2["Orquestador · 3 tareas"]
    direction LR
    a2[/"plan.json"/] --> b2[/"T1 implementer<br/>T2 reviewer<br/>T3 auditor"/]
  end
  subgraph K3["Trabajadores · el cambio"]
    direction LR
    a3[/"check.go: 1 línea agregada"/] --> b3[/"result.json: done<br/>evidencia de AC1, AC2, AC3"/]
  end
  K1 ~~~ K2 ~~~ K3
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

El orquestador nunca vio tus dos mensajes: recibió solo el `need`. Los diez archivos del turno pasan `aquas validate`. Ejecución real del 2026-11-29, commit `ac2aef8`:

```text
válido product/work/turns/20261129-015155/plan.json (plan)
válido product/work/turns/20261129-015155/raw.json (raw)
válido product/work/turns/20261129-015155/result-T1.json (result)
válido product/work/turns/20261129-015155/result-T2.json (result)
válido product/work/turns/20261129-015155/result-T3.json (result)
válido product/work/turns/20261129-015155/result.json (result)
válido product/work/turns/20261129-015155/task-T1.json (task)
válido product/work/turns/20261129-015155/task-T2.json (task)
válido product/work/turns/20261129-015155/task-T3.json (task)
válido product/work/turns/20261129-015155/turn.json (turn)
```

## La conversación y la ejecución van separadas

Recién aquí el nombre: el **ciclo del pedido** es el camino de una necesidad desde tu mensaje hasta un `result` con evidencia, con la conversación en un solo rol y la ejecución en otros. Se diseñó así para que tengas un solo interlocutor, para que el orquestador planifique sobre lo decidido y no sobre una frase ambigua, y para que los trabajadores no carguen la conversación y gasten menos tokens.

Quién habla con quién en el caso conductor:

```mermaid
sequenceDiagram
  participant H as Humano
  participant G as human-gate
  participant O as orchestrator
  participant W as implementer, reviewer, auditor
  H->>G: Agrega un comentario a una función.
  G->>H: Q1 ¿Qué declaración? Recomiendo type lineKind
  H->>G: type lineKind
  G->>O: need (sin tus palabras)
  O->>W: task T1, T2, T3
  W->>O: result T1, T2, T3
  O->>G: result done con evidencia
```

## Cuándo se detiene

El ciclo se detiene a propósito cuando un contrato no cumple su schema, porque el agente que lo escribió debe corregirlo antes de seguir. Cada caso tiene su página:

```mermaid
flowchart TD
  subgraph C1["Recibir mensaje"]
    s1[/"un error sin error_evidence"/]
  end
  subgraph C2["Refinar necesidad"]
    s2[/"status ready sin need"/]
  end
  subgraph C3["Orquestar tareas"]
    s3[/"blocked sin preguntas"/]
  end
  subgraph C4["Revisar y auditar"]
    s4[/"done con un hallazgo hard"/]
  end
  C1 ~~~ C2 ~~~ C3 ~~~ C4
```

Ejecución real del primero, con un archivo de prueba en `product/.tmp/request-cycle/`:

```text
> aquas validate turn product/.tmp/request-cycle/turn-error-without-evidence.json
inválido product/.tmp/request-cycle/turn-error-without-evidence.json: no cumple turn.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/turn.schema.json#'
- at '': 'allOf' failed
  - at '': missing property 'error_evidence'
código de salida: 1
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Quedan preguntas abiertas?} -->|sí| R([El human gate te pregunta])
  Q -->|no| N[Orquestar tareas]
  N --> E{¿Cada criterio tiene evidencia?}
  E -->|sí| D([result done])
  E -->|no| B([Vuelve al trabajador o queda blocked])
```

- [Orquestar tareas](orchestration.md): el orquestador recibe solo el `need`.

Una necesidad pasa a ejecución solo cuando no queda ninguna pregunta abierta, y termina solo cuando cada criterio tiene evidencia producida por un agente. Una consecuencia directa: tu «sí» decide qué se hace, pero nunca cuenta como prueba de que se hizo.

## Cómo se construyó

- **Roster de agentes** (`27a6037`, 2026-11-28): el [atlas](../../GLOSSARY.md), el human gate como agente por defecto y la compilación de cada rol en `.claude/agents/`. Decisiones: [ADR 0002](../adr/0002-human-gate-only-agent-that-talks-to-human.md) (solo el human gate te habla), [ADR 0003](../adr/0003-raw-words-never-reach-orchestrator.md) (tus palabras no llegan al orquestador), [ADR 0004](../adr/0004-one-turn-one-need.md) (un turno es una necesidad), [ADR 0006](../adr/0006-atlas-single-source-of-models.md) (el atlas fija los modelos) y [ADR 0009](../adr/0009-task-is-the-unit-of-work.md) (la unidad es la tarea).
- **Contratos tipados** (`917cee3`, 2026-11-28): siete schemas y su validador. Decisión: [ADR 0005](../adr/0005-typed-contracts-validated-by-code.md).
- **Revisor separado del auditor** (`e1e2713` y `b299e62`, 2026-11-28). Decisión: [ADR 0008](../adr/0008-reviewer-separate-from-auditor.md).
- **Primer turno real** (`ac2aef8`, 2026-11-29): el caso conductor de esta página, el primero que recorrió el ciclo completo.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Dónde vive cada rol.** Cada rol tiene sus directrices en `.aquas-governance/agents/<rol>.md` y su procedimiento en una skill. El modelo y el esfuerzo salen solo de `agents/atlas.json`; la compilación une todo en `.claude/agents/<rol>.md`.

| Rol | Procedimiento | Modelo en el atlas | Contratos que produce |
|---|---|---|---|
| `human-gate` | skills `human-gate`, `grill-with-docs` y `human-communication` | `claude-opus-5-5`, medium | `raw`, `turn`, `need`, `answer` |
| `orchestrator` | skill `orchestrate` | `claude-opus-5-5`, medium | `plan`, `task`, `result` |
| `implementer` | skills `implement` y `go-engineering` | `claude-sonnet-5-5`, medium | `result` |
| `reviewer` | skills `review` y `go-engineering` | `claude-opus-5-5`, medium | `result` |
| `auditor` | skill `audit` | `claude-fable-5-2`, medium | `result` |
| `architect` | skill `design` | `claude-opus-5-5`, high | `result` |
| `qa` | skill `verify` | `claude-sonnet-5-5`, medium | `result` |
| `reader` | sin skill; solo las herramientas `Read`, `Grep` y `Glob` | `claude-haiku-5-5`, low | `result` |

El `architect` define una [feature](../../GLOSSARY.md) y la parte en [slices](../../GLOSSARY.md) cuando lo consulta el human gate, y la revisa contra ese diseño cuando se certifica (su propuesta viaja en el campo `proposal` del `result`, que se valida con el schema de `feature.json`); `qa` prueba una tarea contra sus criterios de aceptación; `reader` lee el repositorio y responde preguntas concretas, también las que el human gate necesita para contestarte. El caso conductor no usó estos tres roles: su comportamiento está descrito en sus instrucciones, pero ningún turno real lo ha ejecutado todavía.

**Límites conocidos (2026-11-29)**
- La prohibición de leer `raw.json` vive solo en la instrucción del orquestador; ningún gancho la hace cumplir.
- La skill `orchestrate` no dice dónde guardar `plan`, `task` y `result`. En el caso conductor, la carpeta del turno se indicó al despachar al orquestador.
- En el caso conductor, el papel del human gate lo hizo la sesión principal siguiendo la skill `human-gate`. No está comprobado que esa sesión corriera como el agente `human-gate` que declara `.claude/settings.json`.

**Recorrido completo**

```mermaid
flowchart TD
  S([Mensaje del humano]) --> A[Recibir mensaje]
  A --> B[Refinar necesidad]
  B --> C[Orquestar tareas]
  C --> D[Revisar y auditar]
  D --> F([result final])
```

- [Recibir mensaje](receive-message.md): pasos 1 a 3 de la skill `human-gate`.
- [Refinar necesidad](refinement.md): pasos 4 a 7 y 10 a 11 de la skill `human-gate` y la skill `grill-with-docs`.
- [Orquestar tareas](orchestration.md): pasos 1 a 4 y 6 a 8 de la skill `orchestrate`.
- [Revisar y auditar](review-and-audit.md): paso 5 de la skill `orchestrate` y las skills `review` y `audit`.

</details>

**Siguiente:** [Recibir mensaje](receive-message.md). Lo primero que pasa con tu mensaje.
