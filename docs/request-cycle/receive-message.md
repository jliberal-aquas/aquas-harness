---
sources:
  - .aquas-governance/agents/human-gate.md
  - .aquas-governance/skills/human-gate/SKILL.md
  - .aquas-governance/config/contracts/raw.schema.json
  - .aquas-governance/config/contracts/turn.schema.json
verified: 33aea54
---

# Recibir mensaje

> **En una frase.** El [human gate](../../GLOSSARY.md) abre un [turno](../../GLOSSARY.md), clasifica cada parte de tu mensaje y llama a `aquas turn` ([compuerta determinista](../deterministic-gate/README.md)), que guarda el mensaje sin cambiar una letra en `raw.json`, escribe la clasificación en `turn.json` y valida ambos, para decidir qué resuelve él y qué hay que refinar.

## Estás aquí

Primera de cuatro etapas; las dos últimas reparten el trabajo en [tareas](../../GLOSSARY.md):

```mermaid
flowchart LR
  A[Recibir mensaje] --> B[Refinar necesidad] --> C[Orquestar tareas] --> D[Revisar y auditar]
  style A fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recibir mensaje](#recibir-mensaje): esta página.
- [Refinar necesidad](refinement.md): pregunta lo que falta hasta cerrar el [contrato](../../GLOSSARY.md) `need`.
- [Orquestar tareas](orchestration.md): convierte el `need` en un plan de tareas.
- [Revisar y auditar](review-and-audit.md): exige evidencia de cada criterio.

## Lo que ya sabes

El [Ciclo del pedido](README.md) separa la conversación de la ejecución. Esta es la primera etapa: lo que hace el human gate en cuanto llega un mensaje tuyo, antes de preguntarte nada. En el [caso conductor](driving-case.md), el mensaje es «Agrega un comentario a una función.».

## Entrada

```mermaid
flowchart TD
  m1[/"2026-11-29T01:51:55Z<br/>Agrega un comentario a una función."/]
```

## Resultado

Un bloque por archivo. El primero guarda el texto tal cual; el segundo, lo que el human gate entendió:

```mermaid
flowchart TD
  subgraph K1["raw.json · tus palabras exactas"]
    direction LR
    a1[/"turn_id: 20261129-015155"/] --> b1[/"text: Agrega un comentario a una función."/]
  end
  subgraph K2["turn.json · la clasificación"]
    direction LR
    a2[/"status: refining"/] --> b2[/"kind: need<br/>Agregar un comentario de documentación a una declaración de Go en tools/."/]
  end
  K1 ~~~ K2
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
```

El ID del turno es la hora UTC en formato `AAAAMMDD-HHMMSS`. La clasificación encontró una sola parte, de tipo `need`, así que el turno pasa a refinarse. Ejecución real del 2026-11-29:

```text
válido product/work/turns/20261129-015155/raw.json (raw)
código: 0
válido product/work/turns/20261129-015155/turn.json (turn)
código: 0
```

## La clasificación decide quién responde

Si la parte es `need` o `error` y ya hay un ítem en curso en el [backlog](../../GLOSSARY.md), la necesidad entra como una fila de [inbox](../../GLOSSARY.md) y se refina después.

Recién aquí el nombre: la **clasificación** separa cada parte del mensaje en uno de seis tipos (`comment`, `question`, `answer`, `need`, `error`, `order`). Se diseñó así para que un mensaje que mezcla un comentario y un pedido no termine con el comentario ejecutado como si fuera trabajo.

```mermaid
flowchart TD
  Q{¿De qué tipo es la parte?} -->|comment, question, order| R([La resuelve el human gate])
  Q -->|answer| T([Se agrega al turno abierto])
  Q -->|need, error| P{¿Hay un ítem en curso?}
  P -->|sí| H([fila inbox en el backlog])
  P -->|no| F[Refinar necesidad]
```

- [Refinar necesidad](refinement.md): la parte `need` o `error` entra al [refinamiento](../../GLOSSARY.md).

Si para responder una pregunta hay que leer el repositorio, el human gate se lo pide al [rol](../../GLOSSARY.md) `reader`. Las palabras exactas quedan solo en `raw.json`: el [orquestador](../../GLOSSARY.md) nunca las recibe ([ADR 0003](../adr/0003-raw-words-never-reach-orchestrator.md)).

## Cuándo se detiene

Si una parte se clasifica como `error`, `turn.json` exige `error_evidence`: qué se esperaba, qué pasó y cómo reproducirlo. Ejecución real con un archivo de prueba que no la trae:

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
  Q{¿La parte es need o error?} -->|no| R([El human gate responde y no hay turno nuevo])
  Q -->|sí| T([Turno nuevo con raw.json y turn.json validados])
```

Tus palabras se guardan una sola vez y no se tocan; lo que circula después es la interpretación del human gate. Una consecuencia directa: si la interpretación sale mal, se puede comparar con el texto original en `raw.json`.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** directrices en `.aquas-governance/agents/human-gate.md`; pasos 1 a 3 en `.aquas-governance/skills/human-gate/SKILL.md`; formatos en `raw.schema.json` y `turn.schema.json` de `.aquas-governance/config/contracts/`.

**Reglas que se ven en las instrucciones**
- Cada respuesta del human gate empieza con una línea de clasificación, por ejemplo «1 comentario · 1 necesidad → refinando». La orden «reclasificar» la corrige.
- Un mensaje que responde a un turno abierto no abre otro: se agrega a ese `raw.json`.
- Solo `aquas turn` escribe `raw.json` y `turn.json`; el human gate no los escribe ni los valida a mano.

</details>

**Siguiente:** [Refinar necesidad](refinement.md). Recibe la parte `need` y pregunta lo que falta.
