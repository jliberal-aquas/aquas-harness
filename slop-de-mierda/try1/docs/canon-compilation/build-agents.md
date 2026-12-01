---
sources:
  - tools/internal/canon/agents.go
  - tools/internal/canon/compile.go
verified: 33b83d2
---

# Armar agentes

> **En una frase.** Con el [atlas](../../GLOSSARY.md) ya fusionado, las directrices de cada [rol](../../GLOSSARY.md) y los schemas de [contrato](../../GLOSSARY.md), `aquas compile` escribe un agente por rol en `.claude/agents/` del [arnés](../../GLOSSARY.md) y deja en `.claude/settings.json` el agente con que abre cada sesión.

## Estás aquí

Esta caja trabaja con lo que cada [capa](../../GLOSSARY.md) trajo en su carpeta `agents/`.

```mermaid
flowchart LR
  A[Recolectar capas] --> B[Compilar archivos] --> C[Elegir arneses] --> R[Armar agentes] --> D[Sincronizar arnés]
  B -.-> T[Unir texto]
  B -.-> J[Fusionar JSON]
  B -.-> K[Copiar intacto]
  style R fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recolectar capas](collect-layers.md): junta también la [sección](../../GLOSSARY.md) `agents` de cada capa.
- [Compilar archivos](compile-files.md): deja el atlas fusionado y las directrices unidas.
- [Unir texto](join-text.md): une las directrices de un rol si varias capas las traen.
- [Fusionar JSON](merge-json.md): fusiona el atlas; el producto puede cambiar un solo campo.
- [Copiar intacto](compile-files.md#copiar-intacto): deja pasar sin tocar los archivos que no se pueden combinar; las skills unen sus instrucciones y reciben la cabecera del [atlas](../../GLOSSARY.md) de skills.
- [Elegir arneses](choose-harnesses.md): dice para qué arnés se arma.
- [Armar agentes](build-agents.md): esta página.
- [Sincronizar arnés](sync-harness.md): escribe lo que sale de aquí.

## Lo que ya sabes

[Elegir arneses](choose-harnesses.md) dejó la lista de [arneses](../../GLOSSARY.md) y su fila de la tabla, que también dice dónde van los agentes y cuál es el archivo de configuración propio del arnés. En el paso 10 del [caso conductor](driving-case.md) aparecen dos **roles**: agentes con una función fija, declarados en el atlas y con sus directrices en un `.md` aparte.

## Entrada

Lo que llega del paso 10, ya compilado en memoria:

```mermaid
flowchart LR
  subgraph AT["agents/atlas.json fusionado"]
    direction TB
    a1[/"default_agent: human-gate"/] ~~~ a2[/"human-gate · claude-opus-5-5 · effort: high"/] ~~~ a3[/"reader · claude-haiku-5-5 · effort: low"/]
  end
  subgraph MD["Directrices"]
    direction TB
    m1[/"agents/human-gate.md"/] ~~~ m2[/"agents/reader.md"/]
  end
  subgraph SC["Schemas"]
    direction TB
    s1[/"config/contracts/need.schema.json"/]
  end
  AT ~~~ MD ~~~ SC
```

## Resultado

Un bloque por archivo que se arma:

```mermaid
flowchart TD
  subgraph R1["Un agente por rol del arnés"]
    direction LR
    i1[/"atlas: human-gate"/] --> o1[/".claude/agents/human-gate.md<br/>cabecera + directrices + schema need"/]
    i2[/"agents/human-gate.md"/] --> o1
  end
  subgraph R2["El agente por defecto"]
    direction LR
    i3[/"default_agent: human-gate"/] --> o2[/".claude/settings.json<br/>agent: human-gate"/]
  end
  R1 ~~~ R2
  style o1 fill:#ffd54f,color:#000
  style o2 fill:#ffd54f,color:#000
```

La cabecera sale del atlas y el cuerpo, de las directrices; por eso el producto cambió el esfuerzo sin tocar el `.md`. Salida real del paso 10 (2026-11-29, commit `2c9c751`):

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

## Estilo de salida de la sesión principal

Si existe la skill `human-communication`, `aquas compile` genera además `.claude/output-styles/human-communication.md` y escribe `outputStyle: human-communication` en `.claude/settings.json`. El estilo trae la cabecera `name`, `description` (del atlas de skills) y `keep-coding-instructions: true`, y el mismo cuerpo que la skill. Se diseñó así para que las reglas de comunicación lleguen siempre a la sesión del `human-gate` sin que nadie invoque la skill. Con carpeta de estilos, `aquas compile` no emite además `.claude/skills/human-communication/`; un arnés sin carpeta de estilos recibe la skill en su carpeta de skills. Medición del 2026-11-30 (`claude -p` desde la raíz, mismo sondeo, con cambios sin commit): el `human-gate` pasó de 16 a 7 definiciones de herramientas (73 818 a 18 333 bytes) y su primera respuesta de 56 903 a 37 305 tokens de contexto; detalle en [Eficiencia del arranque](../efficiency/README.md#sesión-principal). Según la [documentación oficial](https://code.claude.com/docs/en/output-styles.md), un estilo aplica a la conversación principal; los demás subagentes corren su propio prompt de sistema, así que los [trabajadores](../../GLOSSARY.md) no lo reciben. Prueba real (`claude -p` desde la raíz, sin invocar skills): con el estilo la sesión cita la línea «Brevedad significa elegir qué decir…»; con `--settings '{"outputStyle":"default"}'` responde que no la tiene.

## Una sola fuente por dato

El atlas es la **única fuente** del modelo, el esfuerzo, la descripción, los arneses, las skills y los contratos de cada rol; el `.md` solo trae las directrices. Se diseñó así para que el modelo de un rol no pueda decir una cosa en el atlas y otra en sus directrices. Antes de armar nada, `aquas compile` revisa el atlas completo:

```mermaid
flowchart TD
  I([Atlas fusionado]) --> V{¿Cada rol tiene ID exacto de modelo, esfuerzo válido, arnés soportado y su .md?}
  V -->|no| E([Error, no se escribe nada])
  V -->|sí| N{¿Cada skill y cada contrato que nombra existen?}
  N -->|no| E
  N -->|sí| D{¿Todo .md de agents/ tiene su rol?}
  D -->|no| E
  D -->|sí| W([Agentes y settings.json del arnés])
```

El modelo se exige como ID exacto (`claude-opus-5-5`) y nunca como alias (`opus`), para que quede fijo y ningún agente tenga que adivinarlo. Cada agente lleva copiado el schema de cada contrato que produce, para que siempre vea la forma exacta que debe entregar.

Si un rol declara `events` en el atlas (`finish` con el chequeo `closing-check`), el agente recibe además un hook en su cabecera que corre `aquas hook` al terminar, y el [checklist de cierre](../../GLOSSARY.md), una sección «Checklist de cierre» con las preguntas de ese rol. Esas preguntas salen de `config/closing-check.json`, ya fusionado. Se diseñó así para que el agente vea antes de cerrar lo mismo que el chequeo le va a exigir. Con eventos, el atlas se rechaza si el arnés no traduce el evento, si el chequeo no existe o si el rol no tiene checklist.

## Cuándo se detiene

Paso 11 del caso conductor: un alias de modelo y una directriz que ningún rol declara. Los dos errores salen juntos:

```text
> aquas compile -root canon-compilation
error: agents/atlas.json: rol "reader": model "haiku" no es un ID exacto de modelo (ej.: claude-opus-5-5)
agents/qa.md no corresponde a ningún rol del atlas
código de salida: 2
```

Sin atlas en ninguna capa no se arman agentes ni `.claude/settings.json`, como en los pasos 1 a 9. Si hay archivos en `agents/` pero falta el atlas, es error.

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué trae la sección agents?} -->|nada| N([Sin agentes ni settings.json])
  Q -->|atlas y directrices coherentes| A([Un agente por rol y el agente por defecto])
  Q -->|algo que no cuadra| E([Error que lista todos los problemas])
```

El atlas decide qué agentes existen y con qué modelo; las directrices, qué hace cada uno. Una consecuencia directa: cambiar el modelo de un rol es editar una línea del atlas y recompilar, nunca tocar `.claude/agents/`.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones:** `agentTargets`, `checkAtlas`, `renderAgent` y `yamlString` en `tools/internal/canon/agents.go`; `targets` en `tools/internal/canon/compile.go` las llama una vez por arnés.

- El atlas se lee con `json.RejectUnknownMembers(true)`: un campo mal escrito (`"modelo"`) es error.
- `modelID` exige `claude-<familia>-<versión>`; `roleID` exige inglés en minúsculas con guiones.
- Esfuerzos válidos: `low`, `medium`, `high`, `xhigh`, `max`.
- Un rol que no es el agente por defecto debe declarar `tools` y no puede traer `SendMessage` ni `Monitor`: reanudan o esperan en segundo plano y dejarían al [orquestador](../../GLOSSARY.md) esperando.
- Solo se arma un agente si su rol declara el arnés en `harness`; el agente por defecto debe declararlo también.
- `renderAgent` escribe `hooks:` en la cabecera, con el comando de la plantilla `hookCommand` de la fila del arnés (`{root}`, `{harness}` y `{args}` reemplazados; `{root}` sale del campo `root` de la configuración unida y su ausencia es un error si algún rol declara `events` o el atlas declara `outside_root_events`), y `renderChecklist` agrega «Checklist de cierre» al final de las directrices. Cada pregunta tiene `id` con forma `P<n>` y texto no vacío.
- `checkOutsideRoot` valida `outside_root_events` del atlas (evento que el arnés traduce y chequeo `session-root`), y `layerSettingsTargets` escribe un `settings.json` con el hook `UserPromptSubmit` en la carpeta `.claude/` de cada capa (por ejemplo `.aquas-governance/.claude/settings.json`). Detalle en [Eficiencia del arranque](../efficiency/README.md).
- La descripción va entre comillas dobles con escape de JSON, que YAML acepta, para que dos puntos o comillas no rompan la cabecera.
- Los schemas se leen de `config/contracts/<tipo>.schema.json`, ya fusionados; si el schema cita otro con `$ref`, el agente no ve el citado.
- `.claude/settings.json` se escribe completo: trae `agent` y, si el atlas declara `session_events`, el hook `PreToolUse` del guardián (y `aquas compile` construye `tools/bin/aquas.exe`; detalle en [Guardián de herramientas](../tool-guard/README.md)). Lo que cada persona quiera aparte va en `.claude/settings.local.json`, que el compilador no mira.

</details>

**Siguiente:** [Sincronizar arnés](sync-harness.md). Escribe estos archivos junto con los demás, solo si cambiaron.
