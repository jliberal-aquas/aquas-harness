---
sources:
  - .aquas-governance/agents/atlas.json
  - .aquas-governance/skills/human-communication/SKILL.md
  - tools/internal/canon/compile.go
  - tools/internal/canon/skills.go
verified: 2c9c751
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
- `human-gate`: sin lista `tools`.

Además, `human-communication` pasó de regla de `.claude/rules/` a skill del `human-gate`: las reglas se cargan en todos los roles, una skill solo en quien la declara.

## Compilar

`aquas compile` escribe la lista en la línea `tools` de la cabecera de cada agente y genera `.claude/skills/human-communication/SKILL.md`. Con `aquas compile -check` se comprueba que lo escrito coincide con las fuentes.

Las reglas de comunicación vuelven a cargarse de forma determinista solo en la sesión principal: `aquas compile` también genera `.claude/output-styles/human-communication.md` desde esa skill y declara `outputStyle` en `.claude/settings.json`. Los trabajadores no lo reciben, porque la [documentación oficial](https://code.claude.com/docs/en/output-styles.md) dice que el estilo aplica a la conversación principal y que los demás subagentes usan su propio prompt.

## Medir después

El [orquestador](../../GLOSSARY.md) reinició la sesión para que el arnés tomara la lista compilada, y lanzó la misma tarea de sondeo a cada rol. En los siete sondeos el arnés entregó exactamente la lista `tools` compilada más `SubagentHandback`, y todos terminaron. El único error de herramienta de cada transcript fue «File does not exist» al buscar `README.md`, que no existe en la raíz.

Un primer sondeo, hecho antes de reiniciar la sesión, recibió la lista completa de herramientas. Se descartó y no figura en la tabla.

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

La decisión de medir en vez de fijar topes está en [ADR 0020](../adr/0020-efficiency-by-measurement-and-split-closing-check.md). Esta medición corresponde a la tajada S3 de la [feature](../../GLOSSARY.md) `efficiency`.
