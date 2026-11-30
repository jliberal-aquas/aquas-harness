---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/backlog/turn.go
  - tools/internal/backlog/io.go
  - tools/internal/backlog/backlog.go
  - .aquas-governance/config/contracts/raw.schema.json
  - .aquas-governance/config/contracts/turn.schema.json
  - .aquas-governance/agents/human-gate.md
  - .aquas-governance/skills/human-gate/SKILL.md
verified: d2d1948
---

# Compuerta determinista del turno

> **En una frase.** El comando `aquas turn` recibe por stdin cada mensaje del humano junto con el `turn.json` del [turno](../../GLOSSARY.md), los guarda en `raw.json` y `turn.json`, crea la fila [inbox](../../GLOSSARY.md) cuando hace falta y devuelve el [backlog](../../GLOSSARY.md) abierto y el ítem a atacar, todo en una llamada.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md). Hoy tiene una sola caja, `aquas turn`, que usa el [human gate](../../GLOSSARY.md) en cada mensaje:

```mermaid
flowchart LR
  A[Registrar turno]
```

- [Registrar turno](driving-case.md): el [caso conductor](../../GLOSSARY.md) recorre cada regla de `aquas turn` con su salida real.

## Lo que ya sabes

Si el human-gate escribe `raw.json` y `turn.json` a mano y lee `backlog.json` para decidir si un mensaje va al inbox, cada sesión repite esa decisión y puede equivocarse: guardar un [refinamiento](../../GLOSSARY.md) mientras otro ítem sigue en curso, o agregar dos filas inbox para el mismo turno, o perder un error del [slice](../../GLOSSARY.md) o [bug](../../GLOSSARY.md) en curso. `aquas turn` mueve esa decisión al código, igual que [`aquas backlog`](../aquas-driven-development/README.md) mueve el orden de las filas.

## Entrada

Lo que recibe `aquas turn` en el caso conductor: el sobre por stdin y un backlog con una fila en curso.

```mermaid
flowchart LR
  subgraph E["Sobre por stdin"]
    direction TB
    e1[/"message: texto exacto del humano"/] ~~~ e2[/"turn: turn.json completo"/]
  end
  subgraph B["backlog.json"]
    direction TB
    b1[/"fila 1: slice S1, in_progress"/]
  end
  E ~~~ B
```

## Resultado

Un bloque por regla, con el mismo backlog de partida:

```mermaid
flowchart TD
  subgraph K1["Necesidad nueva con otra fila en curso"]
    direction LR
    a1[/"aquas turn"/] == gana ==> b1[/"una fila inbox, raw.json y turn.json"/]
  end
  subgraph K2["Refinement con otra fila en curso"]
    direction LR
    a2[/"aquas turn con refinement"/] -. pierde .-> b2[/"rechazado, código 1, nada escrito"/]
  end
  subgraph K3["Error del slice en curso"]
    direction LR
    a3[/"aquas turn -to-current"/] == gana ==> b3[/"sin fila inbox"/]
  end
  K1 ~~~ K2 ~~~ K3
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

Con la fila 1 en curso, la necesidad se guarda y entra al inbox; el refinement se rechaza hasta que el inbox de ese turno esté en curso; un error de la fila en curso se lleva a su [orquestador](../../GLOSSARY.md) sin crear inbox. Las salidas reales están en el [caso conductor](driving-case.md).

## La compuerta del turno

Recién aquí el nombre: la **compuerta determinista del turno** es `aquas turn`, el único que escribe `raw.json` y `turn.json` y el que decide cuándo entra una fila inbox. Se diseñó así para que el human-gate no lea `backlog.json` ni escriba esos archivos, y para que un turno con un `refinement` fuera de lugar no deje rastro.

```mermaid
flowchart TD
  Q{¿El sobre cumple los schemas raw y turn?} -->|no| X([Código 1, nada escrito])
  Q -->|sí| T{¿Es -to-current?}
  T -->|sí| C{¿En curso hay slice o bug?}
  C -->|no| X
  C -->|sí| G
  T -->|no| I[Agregar inbox y arrancar el propio]
  I --> G{¿Cambió el refinement?}
  G -->|sí y la fila en curso no es el inbox del turno| X
  G -->|no, o sí con su inbox en curso| W([Escribe raw.json, turn.json y backlog])
```

- [Agregar inbox y arrancar el propio](driving-case.md): agrega la fila `inbox` la primera vez que el turno trae una necesidad o un error y ninguna fila abierta o archivada lleva ese turno; la arranca si es la siguiente y no hay nada en curso.

## Cuándo se detiene

`aquas turn` sale con 1 y no escribe nada si el sobre incumple los schemas, si el `refinement` cambia con otra fila en curso o si `-to-current` no encuentra un slice o un [bug](../../GLOSSARY.md) en curso. La salida igual trae el backlog abierto y la línea `siguiente:`. Los casos reales están en el [caso conductor](driving-case.md).

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué hace aquas turn con el mensaje?} -->|lo guarda siempre que el sobre sea válido| R([raw.json y turn.json al día])
  Q -->|necesidad o error nuevo| N([Fila inbox, una sola])
  Q -->|refinement fuera de turno| X([Rechazado con código 1])
```

El human-gate pasa cada mensaje por `aquas turn` y lee la línea `siguiente:`; nunca abre `backlog.json`. Una consecuencia directa: llamar dos veces con el mismo turno nunca duplica la fila inbox.

## Cómo se construyó

- **Una llamada por mensaje:** el diseño de la [feature](../../GLOSSARY.md) `turn-gate` junta registro, validación, inbox y lectura del backlog en un solo comando, para que el human-gate no tenga pasos intermedios que olvidar.
- **Lógica en el paquete `backlog`:** `Turn` reutiliza `add`, `start`, `next` y `save`; no duplica las reglas del backlog.
- **Implementación:** turno `20261129-213532` (slice S3 de turn-gate), sin commit al escribir esta página.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Comando**

```text
aquas turn [-root carpeta] [-to-current]
  stdin: {"message": "<texto exacto, opcional>", "turn": {turn.json completo}}
  stdout: una fila abierta por línea (JSON) y «siguiente: <fila en curso o la de next>» o «siguiente: ninguno»
  salida: 0 bien, 1 rechazado, 2 no se pudo ejecutar
```

**Código**
- `tools/cmd/aquas/main.go`: `turnCmd` lee stdin, llama a `backlog.Turn` e imprime el resumen.
- `tools/internal/backlog/turn.go`: lógica pura. `parseTurn` valida el sobre con el schema `turn`; `applyTurn` aplica las reglas con datos en memoria, valida `raw` y devuelve qué escribir.
- `tools/internal/backlog/io.go`: `Turn` y `writeTurn` leen `raw.json` y `turn.json`, llaman a `applyTurn` y escriben con `writeFileAtomic`: primero el backlog si cambió, luego `raw.json` y `turn.json`.

**Reglas**
- La fila inbox se agrega con `add` la primera vez que el turno trae `need` o `error` y ninguna fila abierta o archivada lleva ese turno.
- Sin ítem en curso, si el siguiente es el inbox del turno, se pone en curso en la misma llamada.
- Un cambio en `refinement` respecto del `turn.json` guardado solo se acepta si la fila en curso es el inbox de este turno.
- Con `-to-current` no se crea inbox y se rechaza si lo en curso no es un slice ni un bug.

**Reorder**

```text
aquas backlog reorder [-root carpeta] -before <id2> <id>
  salida: 0 bien, 1 rechazado (no escribe), 2 no se pudo ejecutar
```

- `backlog.reorder(id, before)` (lógica pura) mueve la línea `id` justo antes de `before`; `Reorder` en `io.go` la guarda con `save`, que renumera `priority`.
- Solo se acepta entre dos filas abiertas, distintas, de la misma [initiative](../../GLOSSARY.md) y del mismo tipo, y ninguna inbox. Solo la fila movida cambia su `updated_at`.
- No reordena entre initiatives ni entre tipos, y no cambia el orden por tipo de `next`.

</details>

**Siguiente:** [Caso conductor](driving-case.md). Las reglas de arriba, ejecutadas.
