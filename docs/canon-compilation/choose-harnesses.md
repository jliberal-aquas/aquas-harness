---
sources:
  - tools/internal/canon/compile.go
  - tools/internal/canon/io.go
verified: 33aea54
---

# Elegir arneses

> **En una frase.** `aquas compile` lee la lista `harness` del `settings.json` ya fusionado y comprueba que conoce las carpetas de cada [arnés](../../GLOSSARY.md), sin importar qué [capa](../../GLOSSARY.md) lo declaró; si un nombre no existe, se detiene en vez de saltarlo.

## Estás aquí

```mermaid
flowchart LR
  A[Recolectar capas] --> B[Compilar archivos] --> C[Elegir arneses] --> R[Armar agentes] --> D[Sincronizar arnés]
  B -.-> T[Unir texto]
  B -.-> J[Fusionar JSON]
  B -.-> K[Copiar intacto]
  style C fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recolectar capas](collect-layers.md): arma los grupos.
- [Compilar archivos](compile-files.md): produce el contenido de cada archivo.
- [Unir texto](join-text.md): reglas en Markdown.
- [Fusionar JSON](merge-json.md): produce el JSON que se lee aquí.
- [Copiar intacto](compile-files.md#copiar-intacto): deja pasar sin tocar los archivos que no se pueden combinar; las skills unen sus instrucciones y reciben la cabecera del [atlas](../../GLOSSARY.md) de skills.
- [Elegir arneses](choose-harnesses.md): esta página.
- [Armar agentes](build-agents.md): arma los agentes y `.claude/settings.json` desde el [atlas](../../GLOSSARY.md).
- [Sincronizar arnés](sync-harness.md): usa las carpetas que salen de aquí.

## Lo que ya sabes

[Fusionar JSON](merge-json.md) dejó en memoria un solo `settings.json`, con [aportes](../../GLOSSARY.md) de las dos capas. Todavía no se sabe a qué carpetas escribir: eso depende de qué programa va a leer las reglas.

## Entrada

Del JSON fusionado del [caso conductor](driving-case.md) solo importa una clave:

```mermaid
flowchart LR
  subgraph S["settings.json fusionado"]
    h[/"harness: [claude-code]"/]
    o[/"central_repo, paths, shell, tags · se ignoran aquí"/]
  end
```

## Resultado

Cada nombre de la lista se busca en la tabla `harnesses`. Para `claude-code`, cada [sección](../../GLOSSARY.md) tiene su carpeta; las reglas del [canon](../../GLOSSARY.md) van a `.claude/rules`:

```mermaid
flowchart TD
  subgraph R1["Reglas · sección canon"]
    direction LR
    a1[/"rules/..."/] --> c1[/".claude/rules/..."/]
  end
  subgraph R2["Configuración · sección config"]
    direction LR
    a2[/"config/..."/] --> c2[/".claude/aquas/..."/]
  end
  subgraph R3["Skills · sección skills"]
    direction LR
    a3[/"skills/..."/] --> c3[/".claude/skills/..."/]
  end
  R1 ~~~ R2 ~~~ R3
  style c1 fill:#ffd54f,color:#000
  style c2 fill:#ffd54f,color:#000
  style c3 fill:#ffd54f,color:#000
```

La configuración va a `.claude/aquas/` y no a `.claude/settings.json`: ese archivo lo arma [Armar agentes](build-agents.md) desde el atlas, solo con lo que Claude Code necesita para abrir la sesión: su agente por defecto, si existe la skill `human-communication`, su estilo de salida (`outputStyle`), y los hooks `hooks.PreToolUse` del guardián.

## Tabla de arneses

Cada arnés soportado es una fila de la tabla **`harnesses`** en `compile.go`. Hoy tiene una sola fila, `claude-code`, que además de las carpetas del diagrama dice dónde van los agentes (`.claude/agents`), dónde van los estilos de salida (`outputStyles`, `.claude/output-styles`) y cuál es su archivo de configuración propio (`.claude/settings.json`), cómo traduce los eventos neutrales (`finish` a `Stop` y `prompt` a `UserPromptSubmit`) y la plantilla del comando de hook (`events` y `hookCommand`). Antes de aceptar la lista, `aquas compile` hace tres comprobaciones en fila:

```mermaid
flowchart TD
  I([settings.json fusionado]) --> X{¿Existe?}
  X -->|no| E([Error])
  X -->|sí| V{¿La lista harness está vacía?}
  V -->|sí| E
  V -->|no| S{¿Todos los nombres están en la tabla?}
  S -->|no| E
  S -->|sí| F([Nombres válidos])
```

Se diseñó así para que soportar otro arnés sea agregar una fila a la tabla, sin cambiar la lógica.

## Cuándo se detiene

Un nombre desconocido es error, no se salta. Si se saltara, ese arnés se quedaría sin reglas y nadie lo notaría. Paso 7 del caso conductor, con un guion bajo en vez de guion:

```text
> aquas compile -root canon-compilation
error: config/settings.json: el arnés "claude_code" no está soportado (soportados: claude-code)
código de salida: 2
```

El producto declaró `"harness": ["claude_code"]` y su lista reemplazó entera la del gobierno, como explica [Fusionar JSON](merge-json.md). El mensaje nombra los arneses que sí existen.

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué declara harness?} -->|nombres de la tabla| OK([Se sigue con sus carpetas])
  Q -->|nada o no hay settings.json| E1([Error, no se escribe nada])
  Q -->|un nombre desconocido| E2([Error que lista los soportados])
```

La lista `harness` dice a quién escribir y la tabla `harnesses` dice dónde. Una consecuencia directa: un tipeo en `harness` detiene la compilación entera, en lugar de dejar reglas viejas en silencio.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones:** `harnessNames` en `tools/internal/canon/compile.go` y `decodeHarness` en `tools/internal/canon/io.go`.

- La clave que se busca es `config/settings.json` (`settingsKey`), ya compilada.
- `decodeHarness` lee solo `harness` como lista de textos e ignora el resto de claves.
- Los tres mensajes de error: «falta config/settings.json en las capas», «no declara ningún arnés en «harness»» y «el arnés "x" no está soportado (soportados: …)».
- `Run` arma con `targets` los archivos de cada nombre de la lista, en el orden declarado; si ninguno falla, llama a `sync` una vez por arnés.

</details>

**Siguiente:** [Sincronizar arnés](sync-harness.md). Escribe en estas carpetas solo lo que cambió.
