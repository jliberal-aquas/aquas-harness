---
sources:
  - .aquas-governance/skills/human-gate/SKILL.md
  - .aquas-governance/skills/orchestrate/SKILL.md
  - .aquas-governance/agents/atlas.json
verified: 4d897ce
---

# Caso conductor: un comentario en type lineKind

> **En una frase.** Un [turno](../../GLOSSARY.md) real recorrió el ciclo completo: un mensaje sin destino claro, una pregunta de [refinamiento](../../GLOSSARY.md), un [contrato](../../GLOSSARY.md) `need` con tres criterios, tres [tareas](../../GLOSSARY.md) despachadas a tres modelos distintos y un `result` final `done`, con una línea agregada a `tools/internal/docs/check.go`.

## Estás aquí

Este es el [caso conductor](../../GLOSSARY.md) del [Ciclo del pedido](README.md). Recorre todo el mapa:

```mermaid
flowchart LR
  A[Recibir mensaje] --> B[Refinar necesidad] --> C[Orquestar tareas] --> D[Revisar y auditar]
```

- [Recibir mensaje](receive-message.md): paso 1.
- [Refinar necesidad](refinement.md): pasos 2 y 3.
- [Orquestar tareas](orchestration.md): paso 4.
- [Revisar y auditar](review-and-audit.md): paso 5.

## Lo que ya sabes

La [página principal](README.md) explica que la conversación y la ejecución van separadas. Aquí se ve con un pedido pequeño, elegido para pasar por todos los [roles](../../GLOSSARY.md) que cambian código: implementador, revisor y auditor.

Ejecución real del 2026-11-29, turno `20261129-015155`, commit `ac2aef8`. El primer mensaje es un texto de prueba que el humano aprobó en el chat («un pedido pequeño, por ejemplo agrega un comentario a una función»); el segundo mensaje es la respuesta literal del humano. El papel del [human gate](../../GLOSSARY.md) lo hizo la sesión principal siguiendo la skill `human-gate`.

## Entrada

`raw.json` al cerrar el turno, sin editar:

```text
{
  "turn_id": "20261129-015155",
  "messages": [
    { "at": "2026-11-29T01:51:55Z", "text": "Agrega un comentario a una función." },
    { "at": "2026-11-29T01:57:16Z", "text": "type lineKind" }
  ]
}
```

## Resultado

Salida real, sin editar.

**Paso 1 · se abre el turno.** El human gate guarda el mensaje en `raw.json`, lo clasifica como `need` en `turn.json` y valida los dos archivos:

```text
20261129-015155
válido product/work/turns/20261129-015155/raw.json (raw)
código: 0
válido product/work/turns/20261129-015155/turn.json (turn)
código: 0
```

**Paso 2 · el pedido se contrasta con el código.** Una búsqueda de declaraciones de Go sin comentario en `tools/` encontró que todas las funciones ya lo tienen y que faltan solo dos declaraciones:

```text
tools/internal/canon/compile.go: var layers = []layer{
tools/internal/docs/check.go: type lineKind int
```

**Paso 3 · una pregunta y el contrato.** Q1 «¿Qué declaración se comenta?», con la recomendación `type lineKind`. El humano respondió «type lineKind». El turno pasó a `status: ready` con un `need` de tres criterios (AC1, AC2 y AC3), y los dos archivos volvieron a validar:

```text
válido product/work/turns/20261129-015155/raw.json (raw)
código: 0
válido product/work/turns/20261129-015155/turn.json (turn)
código: 0
```

**Paso 4 · el orquestador despacha.** Recibió solo el `need`, escribió `plan.json` con T1 (implementer), T2 (reviewer) y T3 (auditor), y lanzó a cada [trabajador](../../GLOSSARY.md). Metadatos de los cuatro agentes:

```text
"agentType":"orchestrator" "spawnDepth":1 "model":"claude-opus-5-5"
"agentType":"implementer" "spawnDepth":2 "model":"claude-sonnet-5-5"
"agentType":"reviewer" "spawnDepth":2 "model":"claude-opus-5-5"
"agentType":"auditor" "spawnDepth":2 "model":"claude-fable-5-2"
```

**Paso 5 · revisión, auditoría y cierre.** Revisor y auditor no reportaron hallazgos, y el orquestador devolvió `status: done`. El cambio completo es una línea:

```text
@@ -89,6 +89,7 @@ type line struct {
 	blockID int // índice del bloque de código al que pertenece, si es de código
 }
 
+// lineKind clasifica cada línea de la página: prosa, título, cerca de bloque de código, código o mermaid.
 type lineKind int
 
 const (
```

Los diez contratos del turno pasan `aquas validate`:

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

## Síntesis

```mermaid
flowchart TD
  Q{¿El pedido tenía destino?} -->|no| P([Una pregunta de refinamiento])
  P --> N([need con 3 criterios])
  N --> D([3 tareas y result done])
```

Un pedido ambiguo de una línea se convirtió en un contrato comprobable con una sola pregunta, y su ejecución quedó revisada por dos roles distintos del que la hizo. Todos los archivos del turno están en `product/work/turns/20261129-015155/`.

**Siguiente:** [Ciclo del pedido](README.md). La vista completa de la [capacidad](../../GLOSSARY.md).
