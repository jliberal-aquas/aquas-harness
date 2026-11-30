---
sources:
  - .aquas-governance/agents/orchestrator.md
  - .aquas-governance/agents/atlas.json
  - .aquas-governance/skills/orchestrate/SKILL.md
  - .aquas-governance/config/contracts/plan.schema.json
  - .aquas-governance/config/contracts/task.schema.json
  - .aquas-governance/config/contracts/result.schema.json
  - .aquas-governance/config/contracts/answer.schema.json
verified: f3ef25f
---

# Orquestar tareas

> **En una frase.** El [orquestador](../../GLOSSARY.md) recibe solo el [contrato](../../GLOSSARY.md) `need`, escribe un `plan` de [tareas](../../GLOSSARY.md), despacha cada una a su [trabajador](../../GLOSSARY.md) en el orden de sus dependencias y valida cada `result` que le devuelven.

## Estás aquí

```mermaid
flowchart LR
  A[Recibir mensaje] --> B[Refinar necesidad] --> C[Orquestar tareas] --> D[Revisar y auditar]
  style C fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recibir mensaje](receive-message.md): abre el [turno](../../GLOSSARY.md) y clasifica el mensaje.
- [Refinar necesidad](refinement.md): pregunta lo que falta hasta cerrar el contrato `need`.
- [Orquestar tareas](#orquestar-tareas): esta página.
- [Revisar y auditar](review-and-audit.md): exige evidencia de cada criterio.

## Lo que ya sabes

En [Refinar necesidad](refinement.md), el [human gate](../../GLOSSARY.md) cerró un `need` con tres criterios: AC1 (el comentario empieza con `lineKind`), AC2 (`go vet` y `go test` con código 0) y AC3 (solo cambia `check.go` dentro de `tools/`). Aquí empieza la ejecución, y el que ejecuta no conoce la conversación que produjo ese contrato.

## Entrada

Lo único que recibe el orquestador, más la ruta donde guardar los contratos del turno:

```mermaid
flowchart LR
  subgraph N["need"]
    direction TB
    n1[/"goal: type lineKind tiene un comentario"/] ~~~ n2[/"AC1, AC2, AC3"/] ~~~ n3[/"scope_out: var layers, código ejecutable, docs/"/]
  end
  subgraph X["Lo que no recibe"]
    direction TB
    x1[/"raw.json"/] ~~~ x2[/"el chat"/]
  end
  N ~~~ X
```

## Resultado

Un bloque por paso: el plan; a quién se despachó cada tarea, con el modelo que el [atlas](../../GLOSSARY.md) fija para cada [rol](../../GLOSSARY.md); y lo que volvió:

```mermaid
flowchart TD
  subgraph K1["plan.json · 3 tareas con dependencias"]
    direction LR
    a1[/"need"/] --> b1[/"T1 implementer<br/>T2 reviewer, depende de T1<br/>T3 auditor, depende de T1 y T2"/]
  end
  subgraph K2["Despacho · el modelo de cada rol sale del atlas"]
    direction LR
    a2[/"task T1, T2, T3"/] --> b2[/"implementer: claude-sonnet-5-5<br/>reviewer: claude-opus-5-5<br/>auditor: claude-fable-5-2"/]
  end
  subgraph K3["Vuelta · cada result validado"]
    direction LR
    a3[/"result-T1, T2, T3"/] --> b3[/"result.json: done"/]
  end
  K1 ~~~ K2 ~~~ K3
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

El orquestador corrió como subagente de la sesión (profundidad 1) y lanzó a cada trabajador como subagente suyo (profundidad 2), con el modelo que fija el [atlas](../../GLOSSARY.md). Salida real de los metadatos de esos cuatro agentes, el 2026-11-29:

```text
"agentType":"orchestrator" "spawnDepth":1 "model":"claude-opus-5-5"
"agentType":"implementer" "spawnDepth":2 "model":"claude-sonnet-5-5"
"agentType":"reviewer" "spawnDepth":2 "model":"claude-opus-5-5"
"agentType":"auditor" "spawnDepth":2 "model":"claude-fable-5-2"
```

## La orquestación convierte criterios en tareas

Recién aquí el nombre: la **orquestación** reparte los criterios del `need` en tareas, cada una con un solo [rol](../../GLOSSARY.md), sus criterios (`AC…`) y de qué tareas depende (`depends_on`). Se diseñó así para que cada trabajador reciba solo su tarea y nada de la conversación, y para que el orquestador sea el único que ve el trabajo completo.

```mermaid
flowchart TD
  Q{¿El need alcanza para planificar?} -->|no| B([result blocked con preguntas])
  Q -->|sí| P([plan y despacho en el orden de depends_on])
  P --> V{¿Cada result valida?}
  V -->|no| W([Vuelve al trabajador con el error exacto])
  V -->|sí| F[Revisar y auditar]
```

- [Revisar y auditar](review-and-audit.md): el paso que sigue a la vuelta de los trabajadores.

El orquestador nunca te habla ([ADR 0002](../adr/0002-human-gate-only-agent-that-talks-to-human.md)). Si le falta una decisión, devuelve `blocked` con preguntas tipadas; el human gate te las plantea y le responde con un contrato `answer`, y el orquestador continúa desde donde quedó.

## Cuándo se detiene

Un `result` con `status: blocked` debe traer al menos una pregunta, porque sin ella el human gate no tiene nada que plantearte. Ejecución real con un archivo de prueba:

```text
> aquas validate result product/.tmp/request-cycle/result-blocked-without-questions.json
inválido product/.tmp/request-cycle/result-blocked-without-questions.json: no cumple result.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/result.schema.json#'
- at '': 'allOf' failed
  - at '': missing property 'questions'
código de salida: 1
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Falta una decisión del humano?} -->|sí| B([blocked, y el human gate pregunta])
  Q -->|no| D([Tareas despachadas en orden y result validado])
```

El orquestador trabaja solo con lo que está escrito en el `need`. Una consecuencia directa: un `need` incompleto no se completa adivinando, sino con una pregunta que vuelve a ti.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** directrices en `.aquas-governance/agents/orchestrator.md`; pasos en `.aquas-governance/skills/orchestrate/SKILL.md`; formatos en `plan.schema.json`, `task.schema.json`, `result.schema.json` y `answer.schema.json`.

**Campos de una tarea:** `turn_path` (ruta `product/work/turns/<turn-id>/turn.json`, copiada del contrato recibido), `id` (`T<n>`), `role` (`architect`, `auditor`, `implementer`, `qa`, `reader` o `reviewer`), `goal`, `acceptance_criteria` (IDs `AC<n>` del `need`), y opcionales `inputs` y `depends_on`.

**Estados del `result`:** `done` exige evidencia (criterio, comando y salida); `blocked` exige preguntas; `failed` exige lo esperado y lo observado. El `result` del `orchestrator` en `done` o `failed` exige además `self_check`, y su mensaje final nombra la ruta del `result` (paso 7 de la skill, «Cerrar»; lo comprueba el [chequeo de cierre](../closing-check/README.md)).

**Dónde se guardan:** cada need tiene su carpeta `product/work/turns/<turn-id>/need<id>/` (`<turn-id>` sale del `turn_path` del need e `<id>` del nombre de su archivo en `product/work/needs/`), con `plan.json`, `task-T<n>.json`, `result-T<n>.json` y `result.json`. La fijan el agente y la skill `orchestrate`. El [caso conductor](driving-case.md), del 2026-11-29, es anterior y guardó todo suelto en `product/work/turns/20261129-015155/`.

</details>

**Siguiente:** [Revisar y auditar](review-and-audit.md). Recibe los `result` de los trabajadores.
