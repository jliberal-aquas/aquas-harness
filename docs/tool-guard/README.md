---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/guard/guard.go
  - tools/internal/adapter/adapter.go
  - tools/internal/adapter/claudecode.go
  - tools/internal/canon/agents.go
  - .aquas-governance/agents/atlas.json
verified: 4cfba6d
---

# Guardián de herramientas

> **En una frase.** `aquas hook -harness claude-code guard` lee cada llamada a una herramienta antes de que actúe y la niega si no está en la lista cerrada del [rol](../../GLOSSARY.md) que la hace; si no puede decidir, sale con 1 y no escribe ninguna decisión.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md), para un [arnés](../../GLOSSARY.md) como Claude Code y un [atlas](../../GLOSSARY.md) que declara los [roles](../../GLOSSARY.md). Está construida pero todavía no activada: ningún hook la llama. Cada caja se explica en un apartado de esta página:

```mermaid
flowchart LR
  A[Declarar listas] --> B[Adaptar arnés] --> C[Decidir]
```

- [Declarar listas](#declarar-listas): el atlas dice qué herramientas y qué subagentes puede usar cada rol.
- [Adaptar arnés](#adaptar-arnés): el [adaptador](../../GLOSSARY.md) traduce la llamada de Claude Code y escribe la negación.
- [Decidir](#decidir): `guard.Check` aplica las reglas en un orden fijo.

## Lo que ya sabes

Un agente puede llamar a cualquier herramienta que el arnés le ofrezca, aunque su rol no la necesite. El guardián mueve esa decisión al código: cada rol tiene una lista cerrada y todo lo que no está en ella se niega, con un motivo que nombra lo que el rol sí puede usar.

## Entrada

Lo que llega en el caso de ejemplo: un `PreToolUse` donde el agente `human-gate` intenta leer un archivo con `Read`.

```mermaid
flowchart LR
  subgraph S["Entrada del hook"]
    direction TB
    s1[/"agent_type: human-gate"/] ~~~ s2[/"tool_name: Read"/]
  end
```

## Resultado

Con el mismo comando, la herramienta fuera de la lista se niega y la que está en ella pasa sin escribir nada:

```mermaid
flowchart TD
  subgraph K1["human-gate y Read"]
    direction LR
    a1[/"fuera de su lista"/] --> c1[/"permissionDecision deny<br/>salida 0"/]
  end
  subgraph K2["orchestrator y Read"]
    direction LR
    a2[/"en su lista"/] --> c2[/"sin salida<br/>salida 0"/]
  end
  K1 ~~~ K2
```

## Las tres piezas

### Declarar listas

En el atlas, cada rol declara `tools` y, si puede lanzar subagentes, `agents`: los tipos permitidos. `default_agent` es el rol de la sesión principal, que Claude Code reporta con `agent_type` vacío. El atlas también acepta `bash`, `write` y `aquas_only` para las reglas de comandos y rutas, que todavía no se aplican.

### Adaptar arnés

El adaptador de `claude-code` lee `agent_type`, `tool_name` y de `tool_input` los campos `command`, `file_path` y `subagent_type`. Marca como herramienta de flujo `SubagentHandback` y `ToolSearch`, que Claude Code da a todo agente. Escribe `{hookSpecificOutput: {permissionDecision: deny, permissionDecisionReason}}` para negar y nada para permitir.

### Decidir

`guard.Check` aplica este orden y se detiene en la primera negación:

1. El rol es `agent_type`, o `default_agent` si viene vacío.
2. Un rol fuera del atlas se niega en toda herramienta.
3. Una herramienta de flujo pasa.
4. Una herramienta fuera de `tools` del rol se niega.
5. `Agent` solo pasa con un `subagent_type` de `agents` del rol.

## Cuándo se detiene

El hook sale con 1 y no escribe decisión si la entrada no es JSON legible o si el atlas no se puede leer. Con el hook compilado con `onFailure` en `block`, esa salida bloquea la llamada: el guardián falla cerrado.

## Síntesis

```mermaid
flowchart TD
  I{¿Está en la lista del rol?} -->|no| D([permissionDecision deny])
  I -->|sí| P([sin salida, la llamada sigue])
```

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

- `tools/internal/guard/guard.go`: `NewPolicy` lee el atlas del [canon](../../GLOSSARY.md) unido y `Check` decide con datos en memoria.
- `tools/internal/adapter/`: `ReadTool` y `WriteTool`; las herramientas de flujo viven en la fila `claude-code`.
- `tools/cmd/aquas/main.go`: el chequeo `guard` de `aquas hook`; no admite `-role`.
- `tools/internal/canon/agents.go`: el atlas acepta `agents`, `bash`, `write` y `aquas_only`.
- Para soportar otro arnés: una fila en la tabla de arneses y un adaptador de formato.

</details>
