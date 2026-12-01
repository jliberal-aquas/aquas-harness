---
sources:
  - .aquas-governance/agents/human-gate.md
  - .aquas-governance/skills/human-gate/SKILL.md
  - .aquas-governance/skills/grill-with-docs/SKILL.md
  - .aquas-governance/config/contracts/turn.schema.json
  - .aquas-governance/config/contracts/need.schema.json
verified: 33aea54
---

# Refinar necesidad

> **En una frase.** El [human gate](../../GLOSSARY.md) te hace las preguntas que faltan, cada una con contexto, porqué y recomendación, guarda tus respuestas en `turn.json` mediante `aquas turn` y, cuando no queda ninguna abierta, escribe el [contrato](../../GLOSSARY.md) `need` con criterios de aceptación comprobables.

## Estás aquí

Segunda de cuatro etapas; las dos últimas reparten el trabajo en [tareas](../../GLOSSARY.md):

```mermaid
flowchart LR
  A[Recibir mensaje] --> B[Refinar necesidad] --> C[Orquestar tareas] --> D[Revisar y auditar]
  style B fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recibir mensaje](receive-message.md): abre el [turno](../../GLOSSARY.md) y clasifica el mensaje.
- [Refinar necesidad](#refinar-necesidad): esta página.
- [Orquestar tareas](orchestration.md): convierte el `need` en un plan de tareas.
- [Revisar y auditar](review-and-audit.md): exige evidencia de cada criterio.

## Lo que ya sabes

En [Recibir mensaje](receive-message.md), el mensaje «Agrega un comentario a una función.» quedó clasificado como `need` y el [turno](../../GLOSSARY.md) quedó en `status: refining`. Esa frase no alcanza para trabajar: no dice qué función. Esta página muestra cómo se llega de ahí a un contrato que el [orquestador](../../GLOSSARY.md) puede cumplir sin adivinar.

## Entrada

Lo que el human gate tenía al empezar: la parte clasificada y lo que encontró en el código al contrastarla.

```mermaid
flowchart LR
  subgraph T["turn.json"]
    direction TB
    t1[/"kind: need"/] ~~~ t2[/"status: refining"/]
  end
  subgraph C["El código, en tools/"]
    direction TB
    c1[/"todas las funciones ya tienen comentario"/] ~~~ c2[/"sin comentario: type lineKind"/] ~~~ c3[/"sin comentario: var layers"/]
  end
  T ~~~ C
```

## Resultado

Un bloque por paso. Primero la pregunta, después lo que produce tu respuesta:

```mermaid
flowchart TD
  subgraph K1["Q1 · una pregunta con recomendación"]
    direction LR
    a1[/"¿Qué declaración se comenta?<br/>Recomiendo type lineKind"/] --> b1[/"answer: type lineKind"/]
  end
  subgraph K2["need · el contrato queda completo"]
    direction LR
    a2[/"goal: type lineKind tiene un comentario"/] --> b2[/"AC1 comentario empieza con lineKind<br/>AC2 go vet y go test con código 0<br/>AC3 solo cambia check.go en tools/"/]
  end
  subgraph K3["turn.json · listo"]
    direction LR
    a3[/"status: refining"/] --> b3[/"status: ready"/]
  end
  K1 ~~~ K2 ~~~ K3
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

La pregunta nació de contrastar el pedido con el código: «una función» no tenía destino porque todas ya tenían comentario. El `need` también declara lo que queda fuera (`scope_out`): comentar `var layers`, cambiar código ejecutable y cambiar `docs/`. Ejecución real del 2026-11-29:

```text
válido product/work/turns/20261129-015155/raw.json (raw)
código: 0
válido product/work/turns/20261129-015155/turn.json (turn)
código: 0
```

## El refinamiento cierra todas las preguntas antes de ejecutar

Recién aquí el nombre: el **[refinamiento](../../GLOSSARY.md)** son las preguntas con que el human gate afina la necesidad, siguiendo la skill `grill-with-docs`. Se diseñó así para que cada decisión tuya quede escrita junto a su porqué y para que el orquestador reciba criterios que se pueden comprobar con un comando.

Si hay un ítem en curso del [backlog](../../GLOSSARY.md), la necesidad espera como una fila de [inbox](../../GLOSSARY.md). Si no, el refinamiento termina con la definición de una [initiative](../../GLOSSARY.md) y de una [feature](../../GLOSSARY.md) y con sus filas en el backlog.

```mermaid
flowchart TD
  Q{¿Queda alguna pregunta abierta?} -->|sí| P([Se te pregunta en una ronda numerada])
  Q -->|no| E{¿Hay un ítem en curso?}
  E -->|sí| H([fila inbox en el backlog])
  E -->|no| N([initiative.json, feature.json y filas del backlog; status: ready])
```

Las reglas de cada ronda:
- Todas las preguntas que ya se pueden hacer van juntas, numeradas y con la respuesta recomendada.
- Un término nuevo se agrega al [glosario](../../GLOSSARY.md) en cuanto queda resuelto.
- Cada decisión difícil de revertir se escribe como ADR en `docs/adr/` en la misma sesión ([ADR 0004](../adr/0004-one-turn-one-need.md) es un ejemplo).
- Un «sí» tuyo decide el alcance, pero no cuenta como evidencia de que algo se cumplió.

## Cuándo se detiene

`turn.json` no puede quedar en `status: ready` sin su contrato `need`. Ejecución real con un archivo de prueba que lo intenta:

```text
> aquas validate turn product/.tmp/request-cycle/turn-ready-without-need.json
inválido product/.tmp/request-cycle/turn-ready-without-need.json: no cumple turn.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/turn.schema.json#'
- at '': 'allOf' failed
  - at '': missing property 'need'
código de salida: 1
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Cada criterio se puede comprobar con un comando?} -->|no| P([Otra pregunta de refinamiento])
  Q -->|sí| N([need listo para el orquestador])
```

El refinamiento termina cuando el `need` dice qué hacer, qué no hacer y cómo comprobarlo. Una consecuencia directa: el orquestador nunca necesita volver a leer tu mensaje.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** pasos 4 a 7 y 10 a 11 en `.aquas-governance/skills/human-gate/SKILL.md`; método de preguntas, glosario y ADR en `.aquas-governance/skills/grill-with-docs/SKILL.md`; formatos en `turn.schema.json` y `need.schema.json`.

**Campos del `need`:** `turn_path` (ruta de `turn.json`, con el patrón `product/work/turns/<turn-id>/turn.json`), `goal`, `scope_in` (al menos uno), `scope_out`, `constraints` y `acceptance_criteria` (al menos uno, con ID `AC<n>`).

**Campos de cada pregunta en `refinement`:** `id` (`Q<n>`), `question`, `context`, `why`, `recommendation` y, cuando respondes, `answer`.

**Antes de responderte**, `aquas turn` ya validó los dos archivos al guardarlos (el human gate no los valida a mano). El comando equivale a:

```text
go run ./tools/cmd/aquas validate raw product/work/turns/<turn-id>/raw.json
go run ./tools/cmd/aquas validate turn product/work/turns/<turn-id>/turn.json
```

</details>

**Siguiente:** [Orquestar tareas](orchestration.md). Recibe el `need` y nada más.
