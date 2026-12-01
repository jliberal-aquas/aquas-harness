---
sources:
  - tools/internal/canon/compile.go
verified: 7be4346
---

# Compilar archivos

> **En una frase.** `aquas compile` toma cada grupo de [aportes](../../GLOSSARY.md) que trajeron las [capas](../../GLOSSARY.md) y produce el contenido final que recibirá cada [arnés](../../GLOSSARY.md): lo une como texto, lo fusiona como JSON o lo copia intacto, según su [sección](../../GLOSSARY.md) y su extensión.

## Estás aquí

```mermaid
flowchart LR
  A[Recolectar capas] --> B[Compilar archivos] --> C[Elegir arneses] --> R[Armar agentes] --> D[Sincronizar arnés]
  B -.-> T[Unir texto]
  B -.-> J[Fusionar JSON]
  B -.-> K[Copiar intacto]
  style B fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recolectar capas](collect-layers.md): de ahí salen los grupos.
- [Compilar archivos](compile-files.md): esta página.
- [Unir texto](join-text.md): una de las tres salidas de esta caja.
- [Fusionar JSON](merge-json.md): otra de las tres salidas.
- [Copiar intacto](#copiar-intacto): la tercera, explicada aquí mismo.
- [Elegir arneses](choose-harnesses.md): usa la configuración ya compilada.
- [Armar agentes](build-agents.md): arma los agentes y `.claude/settings.json` desde el [atlas](../../GLOSSARY.md).
- [Sincronizar arnés](sync-harness.md): escribe el resultado.

## Lo que ya sabes

[Recolectar capas](collect-layers.md) dejó tres grupos en orden de capa: las reglas del [canon](../../GLOSSARY.md), la configuración y una skill. No se pueden tratar igual: pegar un JSON debajo de otro da un JSON roto, y una skill necesita una sola cabecera aunque sus instrucciones vengan de dos capas.

## Entrada

Los tres grupos del [caso conductor](driving-case.md):

```mermaid
flowchart TD
  subgraph K1["Sección canon"]
    r[/"rules/communication/rules.md<br/>gobierno + producto"/]
  end
  subgraph K2["Sección config"]
    s[/"config/settings.json<br/>gobierno + producto"/]
  end
  subgraph K3["Sección skills"]
    k[/"skills/greeting/SKILL.md<br/>solo gobierno"/]
  end
  K1 ~~~ K2 ~~~ K3
```

## Resultado

Cada grupo sale por un camino distinto:

```mermaid
flowchart TD
  subgraph R1[".md en canon · se une como texto"]
    direction LR
    a1[/"rules.md<br/>2 aportes"/] --> c1[/"un rules.md<br/>con las dos reglas"/]
  end
  subgraph R2[".json en config · se fusiona"]
    direction LR
    a2[/"settings.json<br/>2 aportes"/] --> c2[/"un settings.json<br/>claves combinadas"/]
  end
  subgraph R3["skills · se une y recibe cabecera"]
    direction LR
    a3[/"SKILL.md<br/>1 aporte"/] --> c3[/"SKILL.md con cabecera<br/>del atlas"/]
  end
  R1 ~~~ R2 ~~~ R3
  style c1 fill:#ffd54f,color:#000
  style c2 fill:#ffd54f,color:#000
  style c3 fill:#ffd54f,color:#000
```

Todo ocurre en memoria: esta caja todavía no escribe en disco. El paso 1 del caso conductor muestra los tres archivos ya escritos.

## Elegir cómo combinar

`aquas compile` decide primero por la sección y después por la extensión:

```mermaid
flowchart TD
  I([Un grupo]) --> M{¿Su sección se fusiona?}
  M -->|no: archivos de skills salvo SKILL.md| U{¿Una sola capa?}
  U -->|sí| C[Copiar intacto]
  U -->|no| E([Error])
  M -->|sí: canon, config, SKILL.md y atlas de skills| X{¿Extensión?}
  X -->|.md .txt| T[Unir texto]
  X -->|.json| J[Fusionar JSON]
  X -->|otra| O{¿Una sola capa?}
  O -->|sí| C
  O -->|no| E
```

- [Copiar intacto](#copiar-intacto): el archivo pasa sin cambios.
- [Unir texto](join-text.md): los aportes se pegan en orden.
- [Fusionar JSON](merge-json.md): los objetos se combinan clave por clave.

Se diseñó así porque la sección dice qué se puede combinar y la extensión dice cómo.

### Copiar intacto

Se copian intactos los archivos de una skill que no son `SKILL.md` (por ejemplo `references/`) y cualquier archivo de `canon` o `config` cuya extensión no sea `.md`, `.txt` ni `.json`. Se exige que una sola capa traiga el archivo, porque no hay forma segura de combinarlo. Es una **[hoja](../../GLOSSARY.md)**: una sola regla, sin más pasos.

`SKILL.md` no se copia: cada capa aporta solo las instrucciones, se unen como texto (gobierno primero) y `aquas compile` les antepone la cabecera (`name`, `description`, `when_to_use`) que guarda `skills/atlas.json`, igual que el atlas de agentes. Una skill sin cabecera en el atlas, o una cabecera sin skill, es error. El atlas no se escribe en el arnés.

## Cuándo se detiene

Si un grupo no se puede compilar, `aquas compile` sigue con los demás y al final muestra **todos** los errores juntos, con código 2. Paso 5 del caso conductor:

```text
> aquas compile -root canon-compilation
error: .product-governance/config/settings.json: JSON inválido: jsontext: duplicate object member name "central_repo"
código de salida: 2
```

Queríamos que quien corrige lo haga en una sola ronda; si `aquas compile` parara en el primer error, el segundo solo aparecería después de arreglar el primero.

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué es el grupo?} -->|.md o .txt de canon o config| T([Se une como texto])
  Q -->|.json de canon o config| J([Se fusiona como JSON])
  Q -->|SKILL.md de skills| S([Se une como texto y recibe la cabecera del atlas])
  Q -->|otra extensión o archivo de skill, una capa| C([Se copia intacto])
  Q -->|otra extensión o archivo de skill, dos capas| E([Error, junto con los demás])
```

La sección decide si se combina y la extensión decide cómo. Una consecuencia directa: el producto puede extender las instrucciones de una skill, pero su cabecera vive solo en el atlas de skills.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Funciones:** `buildAll` y `build` en `tools/internal/canon/compile.go`.

- `buildAll` recorre los grupos en orden alfabético de clave y acumula los errores con `errors.Join`.
- `build` mira `merge` (de la tabla `sections`): `false` solo en `skills`, salvo `SKILL.md` y `atlas.json` (`joinsLayers` en `skills.go`); `addSkillHeaders` antepone la cabecera del atlas.
- El mensaje de «viene de varias capas» nombra las capas en orden con `layerNames`.
- Para una extensión desconocida en dos capas, el mensaje es «no sé combinar archivos ".x" de varias capas».

</details>

**Siguiente:** [Unir texto](join-text.md). Lo que le pasa al grupo de reglas.
