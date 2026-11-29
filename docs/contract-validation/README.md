---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/contract/validate.go
  - .aquas-governance/config/contracts/answer.schema.json
  - .aquas-governance/config/contracts/backlog.schema.json
  - .aquas-governance/config/contracts/feature.schema.json
  - .aquas-governance/config/contracts/initiative.schema.json
  - .aquas-governance/config/contracts/need.schema.json
  - .aquas-governance/config/contracts/plan.schema.json
  - .aquas-governance/config/contracts/raw.schema.json
  - .aquas-governance/config/contracts/result.schema.json
  - .aquas-governance/config/contracts/task.schema.json
  - .aquas-governance/config/contracts/turn.schema.json
verified: 7fd0ef4
---

# Validación de contratos

> **En una frase.** El comando `aquas validate <tipo> <archivo>` revisa con código que un JSON que un agente le entrega a otro (un [contrato](../../GLOSSARY.md)) cumpla su JSON Schema, y responde «válido» con código 0 o el campo exacto que falla con código 1.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md). Cada caja es una sola función sin bifurcaciones propias, así que se explica en un apartado de esta misma página:

```mermaid
flowchart LR
  A[Unir schemas] --> B[Elegir schema] --> C[Compilar schemas] --> D[Validar documento]
```

- [Unir schemas](#unir-schemas): reúne los schemas de todas las [capas](../../GLOSSARY.md).
- [Elegir schema](#elegir-schema): busca el schema del tipo pedido.
- [Compilar schemas](#compilar-schemas): prepara los schemas para que se citen entre sí.
- [Validar documento](#validar-documento): compara el archivo con su schema.

## Lo que ya sabes

Los agentes del gobierno se pasan el trabajo en archivos JSON: el [human gate](../../GLOSSARY.md) guarda las palabras exactas de un [turno](../../GLOSSARY.md) en `raw.json` y su registro en `turn.json`. Si un modelo decidiera por sí solo que esos archivos están bien, un campo mal escrito pasaría sin que nadie lo note. `aquas validate` saca esa decisión del modelo y la deja en código.

## Entrada

Lo que recibe en el [caso conductor](driving-case.md): un tipo, un archivo y los diez schemas de la [capa](../../GLOSSARY.md) de gobierno. Tres de ellos describen el trabajo planificado: [initiative](../../GLOSSARY.md), [feature](../../GLOSSARY.md) y [backlog](../../GLOSSARY.md).

```mermaid
flowchart LR
  subgraph T["Lo que se pide"]
    direction TB
    t1[/"tipo: raw"/] ~~~ t2[/"product/.tmp/contract-validation/raw.json"/]
  end
  subgraph S["Schemas · .aquas-governance/config/contracts"]
    direction TB
    s1[/"raw.schema.json"/] ~~~ s2[/"turn.schema.json"/] ~~~ s3[/"need, plan, task, result, answer,<br/>initiative, feature, backlog"/]
  end
  T ~~~ S
```

## Resultado

Un bloque por caso. El primero pasa; los otros dos se detienen en un campo concreto:

```mermaid
flowchart TD
  subgraph K1["Cumple el schema · código 0"]
    direction LR
    a1[/"turn_id: 20261128-153000<br/>1 mensaje"/] --> c1[/"válido (raw)"/]
  end
  subgraph K2["Un campo no cumple · código 1"]
    direction LR
    a2[/"turn_id: 2026-11-28"/] --> c2[/"/turn_id does not match pattern"/]
  end
  subgraph K3["El tipo no existe · código 2"]
    direction LR
    a3[/"tipo: order"/] --> c3[/"tipo de contrato desconocido"/]
  end
  K1 ~~~ K2 ~~~ K3
  style c1 fill:#ffd54f,color:#000
  style c2 fill:#ffd54f,color:#000
  style c3 fill:#ffd54f,color:#000
```

El formato de `turn_id` no está en `raw.schema.json`: ese schema lo cita desde `turn.schema.json`. Por eso el segundo caso falla aunque el archivo sea de tipo `raw`. Ejecución real del 2026-11-29, con el código del commit `f92dda8`:

```text
> aquas validate raw product/.tmp/contract-validation/raw.json
válido product/.tmp/contract-validation/raw.json (raw)
código de salida: 0

> aquas validate raw product/.tmp/contract-validation/raw-bad-id.json
inválido product/.tmp/contract-validation/raw-bad-id.json: no cumple raw.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/raw.schema.json#'
- at '/turn_id': '2026-11-28' does not match pattern '^\\d{8}-\\d{6}$'
código de salida: 1
```

## La validación la decide el código

Recién aquí el nombre: **validación de contratos** es comparar un JSON con el JSON Schema de su tipo usando una librería, no el juicio del modelo. Se diseñó así para que un agente no pueda dar por bueno un contrato incompleto: si el archivo no cumple, el agente recibe el campo y la regla que fallan y debe corregirlo antes de seguir.

### Unir schemas

`aquas validate` no lee los schemas de una carpeta fija. Pide a la [Compilación del canon](../canon-compilation/README.md) (`canon.Merged`) el resultado de unir todas las capas y se queda con lo que está bajo `config/contracts/`. Así un producto puede cambiar un schema en su propia capa y la validación usa esa versión, igual que la que llega a `.claude/aquas/contracts/`.

### Elegir schema

El tipo pedido se convierte en el nombre `<tipo>.schema.json`. Si no existe, la respuesta lista los tipos conocidos y sale con 2, porque no es un contrato inválido: es una pregunta mal hecha.

### Compilar schemas

Todos los schemas se cargan juntos bajo una misma dirección base (`https://schemas.aquas.local/contracts/`). Esa dirección no se consulta en la red: solo sirve para que un schema cite a otro, como `raw` cita el `turn_id` de `turn`.

### Validar documento

El archivo se lee, se le quita la marca BOM que agregan algunos editores de Windows y se compara con el schema. Cada falla se reporta con su ruta dentro del JSON (`/turn_id`, `/messages`).

## Cuándo se detiene

`aquas validate` responde con un número que otro programa puede leer:

```mermaid
flowchart TD
  subgraph C0["0 · válido"]
    s0[/"el archivo cumple su schema"/]
  end
  subgraph C1["1 · inválido"]
    s1[/"un campo falta, sobra o no cumple"/]
  end
  subgraph C2["2 · no se pudo validar"]
    s2[/"tipo desconocido, archivo ilegible o schema roto"/]
  end
  C0 ~~~ C1 ~~~ C2
```

Ejecución real del caso conductor con un tipo que no existe:

```text
> aquas validate order product/.tmp/contract-validation/raw.json
inválido product/.tmp/contract-validation/raw.json: tipo de contrato desconocido "order" (conocidos: answer, backlog, feature, initiative, need, plan, raw, result, task, turn)
código de salida: 2
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Existe el schema del tipo?} -->|no| X([Sale con 2 y lista los tipos])
  Q -->|sí| V{¿El archivo cumple?}
  V -->|sí| O([Sale con 0: válido])
  V -->|no| F([Sale con 1 y nombra cada campo que falla])
```

Un contrato es válido solo si su schema lo dice, y el schema es el que resulta de unir las capas. Una consecuencia directa: para cambiar qué acepta un contrato se edita su schema en la capa, nunca la instrucción del agente.

## Cómo se construyó

- **Schemas de contrato y validador** (`917cee3`, 2026-11-28): los siete schemas y el paquete `contract`, con la librería `github.com/santhosh-tekuri/jsonschema/v6`.
- **Un solo binario `aquas`** (`e898626`, 2026-11-28): el validador pasó a ser el subcomando `aquas validate` y empezó a leer los schemas ya unidos de las capas.

- **Contratos de AQUAS Driven Development** (`f92dda8`, 2026-11-29): tres schemas más, `initiative`, `feature` y `backlog`, para las definiciones y el backlog. Decisión: [ADR 0014](../adr/0014-definitions-and-backlog-in-validated-json.md).

No hay ADR propio de esta capacidad todavía.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** `tools/cmd/aquas/main.go` (función `validate`) lee las opciones, une las capas y traduce el resultado a código de salida; `tools/internal/contract/validate.go` decide.

**Opciones:** `aquas validate [-root carpeta] <tipo> <archivo>`. `-root` es la carpeta que contiene las capas (por defecto, la actual).

**Decisiones que se ven en el código**
- El tipo desconocido es un error centinela (`contract.ErrUnknownType`); `main` lo distingue con `errors.Is` para salir con 2 y no con 1.
- Los schemas se agregan en orden alfabético para que el resultado no dependa del orden de un mapa.
- Límite conocido: `go run` cambia el código de salida 2 por 1. El caso conductor usa el binario compilado.

**Recorrido completo**

```mermaid
flowchart TD
  R([aquas validate]) --> M[Unir schemas]
  M --> T[Elegir schema]
  T --> C[Compilar schemas]
  C --> V[Validar documento]
  V --> F([Código 0, 1 o 2])
```

- [Unir schemas](#unir-schemas): `canon.Merged` y el filtro por `contract.Dir`.
- [Elegir schema](#elegir-schema): inicio de `contract.Validate`.
- [Compilar schemas](#compilar-schemas): `AddResource` y `Compile`.
- [Validar documento](#validar-documento): `sch.Validate`.

</details>

**Siguiente:** [Caso conductor](driving-case.md). Los cinco casos ejecutados, con su salida real.
