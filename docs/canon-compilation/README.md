---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/canon/compile.go
  - tools/internal/canon/agents.go
  - tools/internal/canon/skills.go
  - tools/internal/canon/io.go
verified: f3ef25f
---

# Compilación del canon

> **En una frase.** El comando `aquas compile` toma las reglas (el [canon](../../GLOSSARY.md)), la configuración, las skills y los agentes que escribimos a mano en cada [capa](../../GLOSSARY.md) y los deja unidos en la carpeta que lee cada [arnés](../../GLOSSARY.md): para Claude Code, `.claude/`.

## Estás aquí

Esta es la vista completa. Cada página de esta [capacidad](../../GLOSSARY.md) abre con este mismo mapa y resalta la caja que explica:

```mermaid
flowchart LR
  A[Recolectar capas] --> B[Compilar archivos] --> C[Elegir arneses] --> R[Armar agentes] --> D[Sincronizar arnés]
  B -.-> T[Unir texto]
  B -.-> J[Fusionar JSON]
  B -.-> K[Copiar intacto]
```

- [Recolectar capas](collect-layers.md): lee cada capa y agrupa lo que va al mismo archivo.
- [Compilar archivos](compile-files.md): decide, archivo por archivo, cómo se combina.
- [Unir texto](join-text.md): pega las reglas en Markdown en orden de capa.
- [Fusionar JSON](merge-json.md): combina la configuración clave por clave.
- [Copiar intacto](compile-files.md#copiar-intacto): deja pasar sin tocar los archivos que no se pueden combinar; las skills unen sus instrucciones y reciben la cabecera del [atlas](../../GLOSSARY.md) de skills.
- [Elegir arneses](choose-harnesses.md): lee a qué arneses hay que escribir.
- [Armar agentes](build-agents.md): arma los agentes y `.claude/settings.json` desde el [atlas](../../GLOSSARY.md).
- [Sincronizar arnés](sync-harness.md): escribe en `.claude/` solo lo que cambió.

## Lo que ya sabes

El gobierno escribe reglas comunes en `.aquas-governance/` y cada producto agrega las suyas en `.product-governance/`. Claude Code no lee ninguna de las dos: solo lee `.claude/`. Sin `aquas compile`, alguien tendría que copiar y pegar ambas fuentes a mano cada vez, y la copia quedaría vieja sin que nadie lo note.

## Entrada

Los archivos que escribimos a mano en el [caso conductor](driving-case.md), por capa:

```mermaid
flowchart LR
  subgraph G["Capa de gobierno · .aquas-governance"]
    direction TB
    g1[/"canon/communication/rules.md"/] ~~~ g2[/"config/settings.json"/] ~~~ g3[/"skills/greeting/SKILL.md"/]
  end
  subgraph P["Capa de producto · .product-governance"]
    direction TB
    p1[/"canon/communication/rules.md"/] ~~~ p2[/"config/settings.json"/]
  end
  G ~~~ P
```

## Resultado

Cada tipo de archivo llega a `.claude/` de una forma distinta. Un bloque por tipo:

```mermaid
flowchart TD
  subgraph K1["Reglas en Markdown · se unen en orden"]
    direction LR
    a1[/"Gobierno<br/>Responde primero con el resultado."/] --> c1[/".claude/rules/.../rules.md<br/>las dos reglas, gobierno primero"/]
    b1[/"Producto<br/>Cita el número de ticket."/] --> c1
  end
  subgraph K2["Configuración JSON · se fusiona, gana el producto"]
    direction LR
    a2[/"Gobierno<br/>central_repo: true"/] -. pierde .-> c2[/".claude/aquas/settings.json<br/>central_repo: false"/]
    b2[/"Producto<br/>central_repo: false"/] == gana ==> c2
  end
  subgraph K3["Skill · se unen las instrucciones y se antepone la cabecera del atlas"]
    direction LR
    a3[/"Gobierno<br/>greeting/SKILL.md"/] --> c3[/".claude/skills/greeting/SKILL.md<br/>cabecera + instrucciones"/]
  end
  K1 ~~~ K2 ~~~ K3
  style c1 fill:#ffd54f,color:#000
  style c2 fill:#ffd54f,color:#000
  style c3 fill:#ffd54f,color:#000
```

El producto escribe después que el gobierno; por eso, donde chocan, tiene la palabra final. Ejecución real del 2026-11-29, con el código del commit `2c9c751`:

```text
> aquas compile -root canon-compilation
escrito         .claude/aquas/settings.json  (governance + product)
escrito         .claude/rules/communication/rules.md  (governance + product)
escrito         .claude/skills/greeting/SKILL.md  (governance)
código de salida: 0
```

## Primero en memoria, después en disco

`aquas compile` trabaja en dos tiempos. Recolecta, compila y elige arneses sin tocar el disco; solo si todo eso sale bien, sincroniza `.claude/`:

```mermaid
flowchart TD
  I([aquas compile]) --> E{¿Algo falló al recolectar, compilar o elegir arneses?}
  E -->|sí| X([Sale con 2, sin escribir nada])
  E -->|no| D[Sincronizar arnés]
  D --> F([Sale con 0, o con 1 si -check encontró diferencias])
```

- [Sincronizar arnés](sync-harness.md): compara y escribe solo lo que cambió.

Se diseñó así para que un error de tipeo en un JSON nunca deje a Claude Code con la mitad de las reglas nuevas y la mitad viejas.

## Cuándo se detiene

`aquas compile` responde con un número que otro programa puede leer:

```mermaid
flowchart TD
  subgraph C0["0 · todo bien"]
    s0[/"escrito o sin cambios"/]
  end
  subgraph C1["1 · solo con -check"]
    s1[/"algún archivo de .claude/ quedó atrás"/]
  end
  subgraph C2["2 · se detiene"]
    s2[/"algo no se pudo leer, compilar o escribir"/]
  end
  C0 ~~~ C1 ~~~ C2
```

Ejecución real del paso 5 del caso conductor: una clave repetida en un JSON. `aquas compile` muestra el error y no escribe nada:

```text
> aquas compile -root canon-compilation
error: .product-governance/config/settings.json: JSON inválido: jsontext: duplicate object member name "central_repo"
código de salida: 2
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué trae la capa?} -->|regla en Markdown o texto| T([Se une con las demás, gobierno primero])
  Q -->|configuración JSON| J([Se fusiona; la última capa gana])
  Q -->|SKILL.md de una skill| K([Se une como texto y recibe su cabecera del atlas de skills])
  Q -->|otro archivo| S([Se copia intacto; solo una capa puede traerlo])
```

Cada capa aporta su parte, `aquas compile` la combina según su tipo y escribe el resultado en `.claude/` solo si todo compiló. Una consecuencia directa: nunca se edita `.claude/` a mano, porque la próxima compilación lo reescribe.

## Cómo se construyó

- **Dos capas en un orden fijo** (`ef40ebe`, 2026-11-25): el gobierno escribe primero y el producto después, para que el producto pueda agregar sin borrar lo común.
- **Primer compilador** (`b61fb86`, 2026-11-26): escribía en una carpeta `dist/` que el `CLAUDE.md` importaba.
- **Un destino por arnés** (`2eed916`, 2026-11-26): se eliminó `dist/` y ahora cada arnés tiene su tabla de carpetas (`harnesses` en `compile.go`). Claude Code lee `.claude/rules` por sí solo. Las skills pasaron a copiarse intactas y a ser únicas entre capas; después (`23bc4e3`, 2026-11-29) sus instrucciones se unen entre capas y la cabecera sale de `skills/atlas.json`.
- **Nombres en inglés y comentarios en cada función** (`74eb64a`, 2026-11-26): lo exige la skill `go-engineering`. Las 15 pruebas de `compile_test.go` se renombraron.
- **Roster de agentes** (`27a6037`, 2026-11-28): el compilador arma `.claude/agents/` y `.claude/settings.json` desde el atlas, que es la única fuente de modelo y esfuerzo. Se exige el ID exacto del modelo para que ningún agente lo adivine.
- **Un solo binario `aquas`** (`e898626`, 2026-11-28): `canonc` pasó a ser `aquas compile`, junto con `aquas docs check` y `aquas validate`, para no repetir nombres de herramientas.
- **Nombres técnicos en inglés** (regla 12, `6a9ea10`, 2026-11-28): esta carpeta y sus páginas se renombraron, por ejemplo `compilacion-del-canon` pasó a `canon-compilation`.

No hay ADR propio de esta capacidad todavía.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** `tools/cmd/aquas/main.go` lee las opciones y traduce el resultado a código de salida; `tools/internal/canon/compile.go` decide; `tools/internal/canon/io.go` toca el disco.

**Opciones:** `aquas compile [-root carpeta] [-check]`. `-root` es la carpeta que contiene las capas (por defecto, la actual). `-check` compara sin escribir.

**Decisiones que se ven en el código**
- Todo acceso a disco pasa por `os.Root`, así ninguna ruta ni enlace simbólico puede salir de la raíz.
- La escritura es atómica: un temporal y luego un renombre, para que Claude Code nunca lea un archivo a medias.
- Los [huérfanos](../../GLOSSARY.md) se avisan y no se borran: borrar algo que nadie declaró sería irreversible.
- Un arnés desconocido es error, no se salta: saltarlo dejaría a ese arnés sin reglas sin que nadie lo note.
- Límite conocido: un error de escritura a mitad de la sincronización sí puede dejar algunos archivos nuevos y otros viejos. La garantía de «no escribe nada» cubre lo que ocurre en memoria.

**Recorrido completo de `Run`**

```mermaid
flowchart TD
  R([Run]) --> O{¿Se abre la raíz?}
  O -->|no| E([Error, código 2])
  O -->|sí| C[Recolectar capas]
  C --> V{¿Hay archivos?}
  V -->|no| E
  V -->|sí| B[Compilar archivos]
  B --> H[Elegir arneses]
  H --> A[Armar agentes]
  A --> S[Sincronizar arnés]
  S --> F([Estado y errores de escritura])
```

- [Recolectar capas](collect-layers.md): `collect`.
- [Compilar archivos](compile-files.md): `buildAll`.
- [Elegir arneses](choose-harnesses.md): `harnessNames`.
- [Armar agentes](build-agents.md): `agentTargets`, dentro de `targets`, una vez por arnés.
- [Sincronizar arnés](sync-harness.md): `sync`, una vez por arnés.

</details>

**Siguiente:** [Caso conductor](driving-case.md). Todos los pasos ejecutados, con su salida real.
