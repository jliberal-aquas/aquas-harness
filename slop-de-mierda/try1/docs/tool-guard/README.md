---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/guard/guard.go
  - tools/internal/guard/bash.go
  - tools/internal/guard/paths.go
  - tools/internal/guard/io.go
  - tools/internal/adapter/adapter.go
  - tools/internal/adapter/claudecode.go
  - tools/internal/canon/agents.go
  - tools/internal/canon/compile.go
  - tools/internal/canon/io.go
  - tools/internal/backlog/need.go
  - tools/internal/backlog/io.go
  - .aquas-governance/agents/atlas.json
verified: 33b83d2
---

# Guardián de herramientas

> **En una frase.** `aquas hook -harness claude-code guard` lee cada llamada a una herramienta antes de que actúe y la niega si no está en la lista cerrada del [rol](../../GLOSSARY.md) que la hace; si no puede decidir, sale con 1 y no escribe ninguna decisión.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md), para un [arnés](../../GLOSSARY.md) como Claude Code y un [atlas](../../GLOSSARY.md) que declara los [roles](../../GLOSSARY.md). `aquas compile` la activa: escribe el hook en `.claude/settings.json` y construye el binario que ese hook corre. Cada caja se explica en un apartado de esta página:

```mermaid
flowchart LR
  A[Declarar listas] --> B[Activar] --> C[Adaptar arnés] --> D[Decidir]
```

- [Declarar listas](#declarar-listas): el atlas dice qué herramientas y qué subagentes puede usar cada rol.
- [Activar](#activar-y-binario): `aquas compile` escribe el hook y construye `tools/bin/aquas.exe`.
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

## Las piezas

### Declarar listas

En el atlas, cada rol declara `tools` y, si puede lanzar subagentes, `agents`: los tipos permitidos. `default_agent` es el rol de la sesión principal, que Claude Code reporta con `agent_type` vacío. Cada rol con `Bash` declara `bash`: la lista de comandos que puede ejecutar. Cada rol con `Write` o `Edit` declara `write`: los globs de rutas que puede escribir. Arriba, `aquas_only` lista lo que ningún agente escribe y `secrets` lo que ningún agente lee. `aquas compile` rechaza una entrada `bash` que empiece con `python`, `python3`, `py` o `pythonw`.

### Activar y binario

El atlas declara `session_events: {"tool": "guard"}`. `aquas compile` traduce el evento neutral `tool` a `PreToolUse` con matcher `"*"` y `onFailure: "block"`, y lo escribe en el `.claude/settings.json` raíz, que cubre al hilo principal y a cada subagente. El comando corre `tools/bin/aquas.exe hook -root "<root>" -harness claude-code guard`, con el `root` de `config/settings.json` entre comillas. `aquas compile` rechaza un `session_events` con un chequeo distinto de `guard` o con un evento que el arnés no traduce, y el error nombra el campo.

`aquas compile` construye ese binario con `go build` en un archivo temporal y solo lo reemplaza si el build pasa. Con un árbol que no compila sale con error y el binario anterior queda intacto, así el hook sigue decidiendo mientras el agente arregla el código y no se paga `go run` en cada llamada. `aquas compile -check` no construye: solo compara los archivos, porque promete no escribir nada. `tools/bin/` no se versiona: lo construye cada máquina con `aquas compile`, y sin binario el hook bloquea toda llamada, así que en un clon nuevo hay que correr `aquas compile` fuera del arnés.

### Armar el need

Con el guardián activo, el `human-gate` solo puede correr comandos de su lista. `aquas need build <fila>` escribe `product/work/needs/<fila>.json` como copia del [slice](../../GLOSSARY.md) de la fila en curso, con `feature_path` y `slice_id` (sin `slice_id` para el slice de certificación), y lo valida contra el schema `need`. Con una fila que no está en curso sale con 1 y no escribe. `aquas turn` crea el `turn_id` con la hora UTC `AAAAMMDD-HHMMSS` cuando el sobre no lo trae, y lo imprime en la línea `turn_id:`.

### Adaptar arnés

El adaptador de `claude-code` lee `agent_type`, `tool_name` y de `tool_input` los campos `command`, `file_path` y `subagent_type`, y de `Grep` también `path` y `glob`; si `Grep` no trae `path`, usa el `cwd` de la entrada. Marca como herramienta de flujo `SubagentHandback` y `ToolSearch`, que Claude Code da a todo agente. Escribe `{hookSpecificOutput: {permissionDecision: deny, permissionDecisionReason}}` para negar y nada para permitir.

### Decidir

`guard.Check` aplica este orden y se detiene en la primera negación:

1. El rol es `agent_type`, o `default_agent` si viene vacío.
2. Un rol fuera del atlas se niega en toda herramienta.
3. Una herramienta de flujo pasa.
4. Una herramienta fuera de `tools` del rol se niega.
5. `Bash` solo pasa con la regla de Bash de abajo.
6. `Agent` solo pasa con un `subagent_type` de `agents` del rol.
7. `Write` y `Edit` siguen la regla de rutas de escritura y `Read` y `Grep` la regla de secretos, ambas de abajo.

### Regla de Bash

El comando se parte en palabras, con comillas simples (literales) y dobles. Fuera de comillas simples se niega cualquiera de estos caracteres y el salto de línea: `;` `&` `|` `<` `>` `(` `)` `{` `}` `$` `` ` `` `*` `?` `[` `]` `~` `#` `!` y la barra invertida. Dentro de comillas dobles se niegan `$`, `` ` `` y la barra invertida. Así quedan fuera `git push; …`, `git -C . push`, `bash -c`, `powershell -c`, `env`, `VAR=x` y todo redireccionamiento.

La única excepción es un heredoc final con delimitador entre comillas simples: `<<'TAG'`, cuerpo literal, última línea igual a `TAG` y nada después. Es como el `human-gate` pasa el sobre a `aquas turn`. Con `<<EOF` sin comillas, o con texto tras el cierre, se niega.

Luego las palabras tienen que empezar, palabra por palabra, con una entrada de `bash` del rol. Python no está en ninguna lista, así que queda negado para todos. El motivo de la negación lista los comandos permitidos del rol. Límite conocido: no revisa las opciones de un programa permitido (`git diff --output`, `go test -exec`).

### Regla de rutas de escritura

La ruta de `Write` y `Edit` se normaliza contra el `root` de `config/settings.json`: acepta `/` o `\`, absoluta o relativa, y en Windows no distingue mayúsculas. Una ruta fuera del `root` se niega para todos los roles. Luego, si coincide con `aquas_only`, se niega para todos los roles, incluido el `implementer` con `**`: solo la escribe `aquas` (`raw.json`, `turn.json`, `backlog.json`, `backlog-archive.json` y los `closing-check.json`). Por último debe coincidir con la lista `write` del rol. En los globs, `*` cubre un tramo de la ruta y `**` varios. El motivo nombra lo que el rol sí puede escribir.

### Regla de secretos

`secrets` es una lista de globs que acepta archivos y carpetas (`.env`, `**/secrets*`, `**/credentials*`, `**/*.pem`…). Vale igual dentro y fuera del `root`, así que atrapa también una ruta absoluta como `C:/Users/<u>/.aws/credentials`.

- `Read` se niega si `file_path` coincide con una entrada o está dentro de una carpeta que coincide.
- `Grep` se niega si `path` o `glob` coincide o está dentro de una entrada, o si `path` es una carpeta que contiene, a cualquier profundidad, un archivo o carpeta que coincide. Esa última comprobación es el único acceso a disco del guardián (`io.go`, con `filepath.WalkDir`); una carpeta que no existe pasa y un error de lectura niega.
- Un `Grep` sin `path` busca en el directorio de trabajo: el adaptador usa el `cwd` de la entrada y, si no viene, el `root`.

### Nombres ambiguos de Windows

Windows puede abrir con otro nombre el mismo archivo (`backlog.json ` con espacio final, `backlog.json.`, `backlog.json::$DATA`, `BACKLO~1.JSO`). En vez de normalizar esas variantes, `Write`, `Edit`, `Read` y `Grep` (`path` y `glob`) niegan toda ruta con un tramo que termine en espacio o punto (salvo `.` y `..`), con `:` fuera de la letra de unidad, o con `~` seguido de un dígito. El motivo lo dice. Fuente: https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file.

Por eso ningún archivo del repositorio puede llamarse como un secreto: haría que todo `Grep` sobre su carpeta se niegue. El motivo dice qué entrada coincidió y que el rol puede leer cualquier otro archivo.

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
- `tools/internal/guard/bash.go`: parte el comando en palabras y aplica la regla de Bash.
- `tools/internal/guard/paths.go`: normaliza rutas, compara globs con `*` y `**` y aplica las reglas de escritura y de secretos.
- `tools/internal/guard/io.go`: recorre una carpeta en disco para decidir un `Grep`; es lo único del guardián que toca disco.
- `tools/internal/adapter/`: `ReadTool` y `WriteTool`; las herramientas de flujo viven en la fila `claude-code`.
- `tools/cmd/aquas/main.go`: el chequeo `guard` de `aquas hook`; no admite `-role`.
- `tools/internal/canon/agents.go`: el atlas acepta `agents`, `bash`, `write`, `aquas_only`, `secrets` y `session_events`, rechaza Python en `bash` y escribe el hook en el settings raíz.
- `tools/internal/canon/compile.go` e `io.go`: la fila `claude-code` traduce `tool` a `PreToolUse`; `buildBinary` construye `tools/bin/aquas.exe` sin pisar el anterior si falla.
- `tools/internal/backlog/io.go`: `BuildNeed`, detrás de `aquas need build`; `need.go` arma el need del slice con `needFor`.
- Para soportar otro arnés: una fila en la tabla de arneses y un adaptador de formato.

</details>
