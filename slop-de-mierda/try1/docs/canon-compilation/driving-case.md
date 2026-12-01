---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/canon/compile.go
  - tools/internal/canon/agents.go
  - tools/internal/canon/io.go
verified: 33b83d2
---

# Caso conductor: una regla de producto llega a Claude Code

> **En una frase.** Un repositorio de prueba con dos [capas](../../GLOSSARY.md), compilado once veces con `aquas compile` para mostrar cada resultado real que puede ver un [arnés](../../GLOSSARY.md): escribir, no cambiar nada, quedar atrás, avisar, detenerse y armar los agentes.

## Estás aquí

Este es el [caso conductor](../../GLOSSARY.md) de la [Compilación del canon](README.md). Recorre todo el mapa; cada página de [proceso](../../GLOSSARY.md) toma de aquí su entrada y su resultado. En el paso 4 aparece un [huérfano](../../GLOSSARY.md): un archivo de `.claude/` que ninguna capa produce.

```mermaid
flowchart LR
  A[Recolectar capas] --> B[Compilar archivos] --> C[Elegir arneses] --> R[Armar agentes] --> D[Sincronizar arnés]
  B -.-> T[Unir texto]
  B -.-> J[Fusionar JSON]
  B -.-> K[Copiar intacto]
```

- [Recolectar capas](collect-layers.md): pasos 1 y 8.
- [Compilar archivos](compile-files.md): pasos 1 y 5.
- [Unir texto](join-text.md): pasos 1 y 4, también las instrucciones de la skill.
- [Fusionar JSON](merge-json.md): pasos 1 y 6.
- [Copiar intacto](compile-files.md#copiar-intacto): ningún paso del caso; los archivos de una skill que no son `SKILL.md` pasan por aquí.
- [Elegir arneses](choose-harnesses.md): paso 7.
- [Armar agentes](build-agents.md): pasos 10 y 11.
- [Sincronizar arnés](sync-harness.md): pasos 2, 3 y 4.

## Lo que ya sabes

La [página principal](README.md) explica que `aquas compile` une lo que trae cada capa y lo deja en `.claude/`. Aquí se ve con archivos concretos, en el orden en que alguien los tocaría en un día normal de trabajo.

Ejecución real: 2026-11-29, en `product/.tmp/canon-compilation/`, con el binario compilado del commit `2c9c751`. Se usa el binario y no `go run` porque `go run` cambia el código de salida 2 por 1.

## Entrada

Siete archivos escritos a mano. El de producto trae a propósito la marca BOM y saltos de línea de Windows (`\r\n`), y hay un archivo oculto que debe ignorarse:

```text
.aquas-governance/canon/communication/rules.md
  # Comunicación
  - Responde primero con el resultado.

.aquas-governance/canon/.draft.md            (oculto: empieza con punto)
  nota del editor, no es una regla

.product-governance/canon/communication/rules.md   (con BOM y \r\n)
  # Comunicación del producto
  - Cita el número de ticket.

.aquas-governance/config/settings.json
  { "harness": ["claude-code"], "shell": "powershell", "central_repo": true,
    "paths": { "root": ".", "product": "product" }, "tags": ["gobierno"] }

.product-governance/config/settings.json
  { "central_repo": false, "paths": { "product": "app" }, "tags": ["producto"] }

.aquas-governance/skills/atlas.json
  { "skills": { "greeting": { "description": "Saluda." } } }

.aquas-governance/skills/greeting/SKILL.md   (solo instrucciones, sin cabecera)
  Di hola.
```

## Resultado

Los once pasos y el código con que terminó cada uno. Los pasos 10 y 11 agregan el [atlas](../../GLOSSARY.md), la configuración de los agentes, y cada [rol](../../GLOSSARY.md) con sus directrices:

```mermaid
flowchart TD
  subgraph OK["Código 0 · todo bien"]
    direction LR
    p1[/"1 · primera compilación: escribe 3"/]
    p2[/"2 · -check sin cambios"/]
    p4[/"4 · recompila y avisa un huérfano"/]
    p9[/"9 · -check tras restaurar"/]
    p10[/"10 · atlas: escribe 2 agentes y settings.json"/]
  end
  subgraph ST["Código 1 · quedó atrás"]
    direction LR
    p3[/"3 · el producto cambia, -check lo detecta"/]
  end
  subgraph ER["Código 2 · se detiene sin escribir"]
    direction LR
    p5[/"5 · clave repetida"/]
    p6[/"6 · clave repetida"/]
    p7[/"7 · arnés desconocido"/]
    p8[/"8 · raíz equivocada"/]
    p11[/"11 · alias de modelo + directriz sin rol"/]
  end
  OK ~~~ ST ~~~ ER
```

### Paso 1: primera compilación

```text
> aquas compile -root canon-compilation
escrito         .claude/aquas/settings.json  (governance + product)
escrito         .claude/rules/communication/rules.md  (governance + product)
escrito         .claude/skills/greeting/SKILL.md  (governance)
código de salida: 0
```

`.draft.md` no aparece: se ignoró. La skill quedó con la cabecera que sale de `skills/atlas.json` y las instrucciones de la capa:

```markdown
---
name: greeting
description: "Saluda."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/greeting/SKILL.md. No editar aquí: edita las fuentes. -->

Di hola.
```

Las reglas quedaron así, sin BOM y solo con `\n`; una línea en blanco separa cada [aporte](../../GLOSSARY.md):

```markdown
<!-- Generado por aquas compile desde .aquas-governance/canon/communication/rules.md + .product-governance/canon/communication/rules.md. No editar aquí: edita las fuentes. -->

# Comunicación
- Responde primero con el resultado.

# Comunicación del producto
- Cita el número de ticket.
```

La configuración quedó con las claves en orden alfabético:

```json
{
  "central_repo": false,
  "harness": [
    "claude-code"
  ],
  "paths": {
    "product": "app",
    "root": "."
  },
  "shell": "powershell",
  "tags": [
    "producto"
  ]
}
```

### Paso 2: comprobar sin cambios

```text
> aquas compile -root canon-compilation -check
sin cambios     .claude/aquas/settings.json
sin cambios     .claude/rules/communication/rules.md
sin cambios     .claude/skills/greeting/SKILL.md
código de salida: 0
```

### Paso 3: el producto agrega una regla

Se agrega `- Usa fechas ISO 8601.` a la regla del producto, sin recompilar:

```text
> aquas compile -root canon-compilation -check
sin cambios     .claude/aquas/settings.json
desactualizado  .claude/rules/communication/rules.md
sin cambios     .claude/skills/greeting/SKILL.md
el arnés está desactualizado: ejecuta aquas compile sin -check
código de salida: 1
```

### Paso 4: recompilar con un archivo que nadie declaró

Se deja a mano `.claude/rules/old.md` y se compila:

```text
> aquas compile -root canon-compilation
sin cambios     .claude/aquas/settings.json
escrito         .claude/rules/communication/rules.md  (governance + product)
sin cambios     .claude/skills/greeting/SKILL.md
aviso: .claude/rules/old.md no viene de ninguna capa; revísalo o bórralo
código de salida: 0
```

Solo se reescribió el archivo que cambió. `old.md` es el huérfano: se avisa y se deja donde está.

### Paso 5: una clave repetida

Se escribe `central_repo` dos veces en el JSON del producto:

```text
> aquas compile -root canon-compilation
error: .product-governance/config/settings.json: JSON inválido: jsontext: duplicate object member name "central_repo"
código de salida: 2
```

No se escribe ningún archivo, tampoco los que sí compilaban.

### Paso 6: solo la clave repetida

Se agrega además `.product-governance/skills/greeting/SKILL.md` con el mismo nombre que la skill del gobierno. Eso ya no es error: las instrucciones de las dos capas se unen. El error de la clave repetida sigue igual, y la skill del producto se quita antes del paso 7:

```text
> aquas compile -root canon-compilation
error: .product-governance/config/settings.json: JSON inválido: jsontext: duplicate object member name "central_repo"
código de salida: 2
```

### Paso 7: un arnés mal escrito

El JSON del producto declara `"harness": ["claude_code"]`, con guion bajo:

```text
> aquas compile -root canon-compilation
error: config/settings.json: el arnés "claude_code" no está soportado (soportados: claude-code)
código de salida: 2
```

### Paso 8: la raíz equivocada

```text
> aquas compile -root empty
error: no encontré archivos en "empty": revisa -root
código de salida: 2
```

### Paso 9: comprobar tras restaurar

Se restaura el JSON del producto:

```text
> aquas compile -root canon-compilation -check
sin cambios     .claude/aquas/settings.json
sin cambios     .claude/rules/communication/rules.md
sin cambios     .claude/skills/greeting/SKILL.md
aviso: .claude/rules/old.md no viene de ninguna capa; revísalo o bórralo
código de salida: 0
```

### Paso 10: el atlas arma los agentes

Se agregan cinco archivos. El atlas declara dos **roles** (agentes con una función fija): `human-gate`, que es el agente por defecto, y `reader`. Cada rol trae sus directrices en un `.md`. El producto solo sube el esfuerzo de `human-gate`:

```text
.aquas-governance/agents/atlas.json
  { "default_agent": "human-gate",
    "roles": {
      "human-gate": { "model": "claude-opus-5-5", "effort": "medium", "harness": ["claude-code"],
                      "skills": ["greeting"], "contracts": ["need"], "description": "..." },
      "reader":     { "model": "claude-haiku-5-5", "effort": "low", "harness": ["claude-code"],
                      "tools": ["Read", "Grep", "Glob"], "description": "..." } } }

.aquas-governance/agents/human-gate.md      # Human gate · Eres el único agente que habla con el humano.
.aquas-governance/agents/reader.md          # Reader · Solo lees.
.aquas-governance/config/contracts/need.schema.json
  { "title": "need", "type": "object", "required": ["goal"] }

.product-governance/agents/atlas.json
  { "roles": { "human-gate": { "effort": "high" } } }
```

```text
> aquas compile -root canon-compilation
escrito         .claude/agents/human-gate.md  (atlas: governance + product · directrices: governance)
escrito         .claude/agents/reader.md  (atlas: governance + product · directrices: governance)
escrito         .claude/aquas/contracts/need.schema.json  (governance)
sin cambios     .claude/aquas/settings.json
sin cambios     .claude/rules/communication/rules.md
escrito         .claude/settings.json  (atlas: governance + product)
sin cambios     .claude/skills/greeting/SKILL.md
aviso: .claude/rules/old.md no viene de ninguna capa; revísalo o bórralo
código de salida: 0
```

El agente quedó con la cabecera armada desde el atlas (ya con `effort: high`), sus directrices y el schema del [contrato](../../GLOSSARY.md) que produce:

````markdown
---
name: human-gate
description: "Habla con el humano y refina sus necesidades."
model: claude-opus-5-5
effort: high
skills:
  - greeting
---

<!-- Generado por aquas compile desde .aquas-governance/agents/human-gate.md. No editar aquí: edita las fuentes. -->

# Human gate
Eres el único agente que habla con el humano.

## Contratos que produces

Cada uno se valida con `go run ./tools/cmd/aquas validate <tipo> <archivo>` antes de entregarlo. Si falla, corrígelo con el error exacto.

### `need`

```json
{
  "required": [
    "goal"
  ],
  "title": "need",
  "type": "object"
}
```
````

Y `.claude/settings.json` hace que Claude Code abra cada sesión con ese agente:

```json
{
  "agent": "human-gate"
}
```

### Paso 11: un alias de modelo y una directriz sin rol

El atlas cambia `"claude-haiku-5-5"` por `"haiku"` y aparece `agents/qa.md`, que ningún rol declara:

```text
> aquas compile -root canon-compilation
error: agents/atlas.json: rol "reader": model "haiku" no es un ID exacto de modelo (ej.: claude-opus-5-5)
agents/qa.md no corresponde a ningún rol del atlas
código de salida: 2
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué pasó en las capas?} -->|nada nuevo| Z([0 · sin cambios])
  Q -->|algo cambió| C{¿Con -check?}
  C -->|sí| U([1 · desactualizado, no escribe])
  C -->|no| W([0 · escribe solo lo que cambió])
  Q -->|algo no compila| E([2 · todos los errores juntos, no escribe])
```

Los agentes siguen la misma regla que el resto: el paso 11 se detuvo con los dos errores juntos y sin escribir nada. Una consecuencia directa: `aquas compile -check` sirve como prueba automática antes de un commit, porque solo sale con 0 cuando `.claude/` está al día.

**Siguiente:** [Recolectar capas](collect-layers.md). La primera caja del mapa, con los archivos de este caso.
