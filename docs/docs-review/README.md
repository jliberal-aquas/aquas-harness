---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/docs/check.go
  - tools/internal/docs/io.go
  - .aquas-governance/skills/capability-docs/SKILL.md
verified: 6a20987
---

# Revisión de la documentación

> **En una frase.** El comando `aquas docs check` lee `docs/` y el glosario, revisa con código los enlaces, los diagramas, los términos, la [vigencia](../../GLOSSARY.md) de cada página y que todo el código tenga página, y responde con un hallazgo por línea y código 0 si no encontró ninguno.

## Estás aquí

Esta es la vista completa de la [capacidad](../../GLOSSARY.md). Cada caja es una sola revisión sin pasos internos propios, así que se explica en un apartado de esta misma página:

```mermaid
flowchart LR
  L[Leer docs] --> A[Revisar enlaces] --> B[Revisar diagramas] --> C[Revisar términos] --> D[Revisar vigencia] --> E[Revisar cobertura]
```

- [Leer docs](#leer-docs): lee las páginas, el glosario y la lista de código.
- [Revisar enlaces](#revisar-enlaces): cada enlace relativo y su ancla existen.
- [Revisar diagramas](#revisar-diagramas): cada caja de un diagrama tiene su enlace.
- [Revisar términos](#revisar-términos): cada término del glosario se explica antes de usarse.
- [Revisar vigencia](#revisar-vigencia): el código que describe la página no cambió después.
- [Revisar cobertura](#revisar-cobertura): todo el código aparece en alguna página.

## Lo que ya sabes

Las páginas de `docs/` las escribe un agente con la skill `capability-docs`. Un agente puede dejar un enlace roto, usar un término sin explicarlo u olvidar una página cuando el código cambia, y leer cada página a mano para encontrarlo no escala. `aquas docs check` hace esa lectura con código, cada vez.

## Entrada

Lo que recibe en el [caso conductor](driving-case.md): un repositorio de prueba con un glosario que define un solo término, [capa](../../GLOSSARY.md), una página con cuatro errores y dos archivos de código.

```mermaid
flowchart LR
  subgraph G["Glosario"]
    direction TB
    g1[/"GLOSSARY.md<br/>un término: Capa"/]
  end
  subgraph P["docs/greeting/README.md"]
    direction TB
    p1[/"sin cabecera sources y verified"/] ~~~ p2[/"enlace a example.md, que no existe"/] ~~~ p3[/"«Cada capa» sin enlace"/] ~~~ p4[/"caja «Escribir saludo» sin enlace"/]
  end
  subgraph T["Código"]
    direction TB
    t1[/"tools/internal/greet/greet.go"/] ~~~ t2[/"tools/internal/greet/hello.go"/]
  end
  G ~~~ P ~~~ T
```

## Resultado

Cada error de la entrada produce un hallazgo con su archivo y su línea. Un bloque por revisión:

```mermaid
flowchart TD
  subgraph K1["Enlaces"]
    direction LR
    a1[/"example.md"/] --> c1[/"README.md, línea 3:<br/>enlace roto"/]
  end
  subgraph K2["Diagramas"]
    direction LR
    a2[/"caja «Escribir saludo»"/] --> c2[/"README.md, línea 7:<br/>caja sin enlace"/]
  end
  subgraph K3["Términos"]
    direction LR
    a3[/"«Cada capa»"/] --> c3[/"README.md, línea 3:<br/>término sin enlace"/]
  end
  subgraph K4["Vigencia"]
    direction LR
    a4[/"sin sources ni verified"/] --> c4[/"README.md, línea 1:<br/>falta la cabecera"/]
  end
  subgraph K5["Cobertura"]
    direction LR
    a5[/"greet.go<br/>hello.go"/] --> c5[/"greet.go y hello.go:<br/>ninguna página los declara"/]
  end
  K1 ~~~ K2 ~~~ K3 ~~~ K4 ~~~ K5
  style c1 fill:#ffd54f,color:#000
  style c2 fill:#ffd54f,color:#000
  style c3 fill:#ffd54f,color:#000
  style c4 fill:#ffd54f,color:#000
  style c5 fill:#ffd54f,color:#000
```

Las revisiones no se detienen en el primer error: todas corren sobre todas las páginas, para que un solo intento muestre todo lo que hay que corregir. Ejecución real del 2026-11-28, con el código del commit `422171f` más el control de cobertura de esta sesión, todavía sin commit:

```text
> aquas docs check
docs/greeting/README.md:1: falta la cabecera de vigencia con «sources» y «verified»
docs/greeting/README.md:3: enlace roto: "example.md" no existe
docs/greeting/README.md:3: primera mención de "Capa" sin enlace ni negrita
docs/greeting/README.md:7: la caja "Escribir saludo" no tiene enlace en la lista bajo el diagrama
tools/internal/greet/greet.go:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
tools/internal/greet/hello.go:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
1 páginas revisadas, 6 hallazgos
código de salida: 1
```

## Revisión determinista

Recién aquí el nombre: la **revisión determinista** de la documentación son las reglas de la skill `capability-docs` que se pueden comprobar con código, aplicadas siempre igual y sin el juicio de un modelo. Se diseñó así para que un agente no pueda declarar terminada una página que rompe una regla comprobable. Lo que el código no puede ver (si la frase se entiende, si el diagrama se lee) queda para la revisión humana de la skill.

Cada hallazgo usa el formato `ruta:línea: mensaje`: `README.md:3: enlace roto` significa «en `README.md`, línea 3, hay un enlace roto». Los editores convierten ese formato en un enlace al lugar exacto. La línea `0` significa «todo el archivo». Los diagramas de esta página lo escriben en palabras para que se lea mejor.

### Leer docs

Lee todas las páginas `.md` de `docs/`, el glosario `GLOSSARY.md` y la lista de archivos que deben tener página: los `.go` de `tools/` (sin contar los `_test.go`), los `.json` de `.aquas-governance/config/contracts/`, los `.md` y `.json` de `.aquas-governance/agents/` (cada [rol](../../GLOSSARY.md) y el [atlas](../../GLOSSARY.md)) y el `SKILL.md` de cada skill en `.aquas-governance/skills/`. Las referencias de una skill no cuentan aparte, porque son parte de ella. Una carpeta de código que no existe no es un error, porque ese repositorio no tiene ese código. Todo acceso pasa por `os.Root`, así que ninguna ruta puede salir de la raíz.

### Revisar enlaces

Cada enlace relativo debe apuntar a un archivo existente dentro del repositorio. Si trae ancla (`#titulo`), ese archivo debe tener un título con esa ancla, calculada como la calcula GitHub. Los enlaces con esquema (`https://`, `mailto:`) no se revisan.

### Revisar diagramas

Cada caja de [proceso](../../GLOSSARY.md) de un diagrama Mermaid (`[...]`, `(...)` o `[[...]]`) debe tener, en la lista que sigue al diagrama, un enlace con su misma etiqueta. Los datos `[/.../]`, las decisiones `{...}`, los inicios y finales `([...])` y los títulos de `subgraph` no lo necesitan.

### Revisar términos

La **[primera mención](../../GLOSSARY.md)** de cada término del glosario en una página debe ir enlazada o en negrita. Una etiqueta de diagrama cuenta como mención, así que el término debe explicarse en la prosa antes del diagrama. Los títulos y el código en línea no cuentan. Los ADR no pasan por esta revisión ni por la de diagramas.

### Revisar vigencia

Cada página de una capacidad (`docs/<capacidad>/...`) debe traer en su cabecera `sources`, con los archivos que documenta, y `verified`, con el commit en que se comparó con ellos. Con `git log` y `git status`, la revisión busca cambios en esos archivos posteriores a `verified`, con o sin commit. El índice `docs/README.md` y los ADR no llevan cabecera.

### Revisar cobertura

Cada archivo de la lista de código debe aparecer en `sources` de alguna página de capacidad. Si ninguna lo declara, falta documentar la capacidad a la que pertenece. Las fuentes de un ADR no cuentan. Esta revisión existe porque las otras solo miran páginas que ya existen: sin ella, una capacidad entera sin documentar pasaba en silencio.

Ejecución real del 2026-11-29 sobre este repositorio, recién ampliada la lista a agentes y skills y antes de documentarlos:

```text
.aquas-governance/agents/architect.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/agents/qa.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/agents/reader.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/skills/capability-docs/SKILL.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/skills/design/SKILL.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/skills/go-engineering/SKILL.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/skills/implement/SKILL.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
.aquas-governance/skills/verify/SKILL.md:0: ninguna página de docs/ lo declara en «sources»: falta documentar la capacidad a la que pertenece
```

## Cuándo se detiene

`aquas docs check` responde con un número que otro programa puede leer:

```mermaid
flowchart TD
  subgraph C0["0 · todo bien"]
    s0[/"0 hallazgos"/]
  end
  subgraph C1["1 · hay hallazgos"]
    s1[/"un hallazgo por línea"/]
  end
  subgraph C2["2 · no se pudo revisar"]
    s2[/"falta el glosario, o git no responde"/]
  end
  C0 ~~~ C1 ~~~ C2
```

Ejecución real del paso 4 del caso conductor, sin glosario:

```text
> aquas docs check
error: falta GLOSSARY.md en la raíz: ahí se definen los términos
código de salida: 2
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Se pudo leer docs, el glosario y git?} -->|no| X([Sale con 2])
  Q -->|sí| H{¿Alguna revisión encontró algo?}
  H -->|no| O([Sale con 0])
  H -->|sí| F([Sale con 1 y lista cada hallazgo])
```

Una página está bien solo si las seis revisiones no encuentran nada en ella, y el repositorio está bien solo si además todo su código tiene página. Una consecuencia directa: cambiar código obliga a revisar su página, porque la vigencia falla hasta que se actualiza `verified`.

## Cómo se construyó

- **Primera versión, `docscheck`** (`018d405`, 2026-11-26): nació junto con la skill `capability-docs` para revisar enlaces y términos de la documentación de la [Compilación del canon](../canon-compilation/README.md).
- **Diagramas y vigencia** (`852a1c0`, 2026-11-27): con la versión 0.2 de la skill se agregaron la revisión de cajas de diagramas y la cabecera `sources` y `verified`.
- **Un solo binario `aquas`** (`e898626`, 2026-11-28): `docscheck` pasó a ser el subcomando `aquas docs check`.
- **Cobertura** (`1c20b85`, 2026-11-28): la documentación no hablaba del [turno](../../GLOSSARY.md) ni de la validación de [contratos](../../GLOSSARY.md) y ninguna revisión lo detectó, porque todas miraban solo páginas existentes. Se agregó la revisión de cobertura.
- **Cobertura de agentes y skills** (2026-11-29): el [human gate](../../GLOSSARY.md) y la orquestación pasaron sin página porque la lista solo pedía código y schemas. Se agregaron los roles, el atlas y el `SKILL.md` de cada skill; ver [Ciclo del pedido](../request-cycle/README.md).

No hay ADR propio de esta capacidad todavía.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** `tools/cmd/aquas/main.go` (función `docsCheck`) lee las opciones y traduce el resultado a código de salida; `tools/internal/docs/check.go` decide con todo en memoria; `tools/internal/docs/io.go` lee el disco y consulta git.

**Opciones:** `aquas docs check [-root carpeta]`. `-root` es la raíz del repositorio (por defecto, la actual).

**Decisiones que se ven en el código**
- El núcleo (`Check`) recibe un `Site` ya leído, con `Exists` y `Stale` como funciones. Así se prueba sin disco ni git; una sola prueba usa un repositorio git real.
- Las páginas se leen sin la marca BOM y con saltos de línea de Windows convertidos, para que un editor de Windows no rompa la cabecera.
- La cabecera se lee con un subconjunto de YAML (`sources` y `verified`); cualquier otra clave se ignora.
- Los hallazgos se ordenan por archivo y línea para que la salida sea la misma en cada ejecución.

**Recorrido completo**

```mermaid
flowchart TD
  R([aquas docs check]) --> L[Leer docs]
  L --> P{¿Quedan páginas?}
  P -->|sí| A[Revisar enlaces]
  A --> B[Revisar diagramas]
  B --> C[Revisar términos]
  C --> D[Revisar vigencia]
  D --> P
  P -->|no| E[Revisar cobertura]
  E --> F([Hallazgos ordenados])
```

- [Leer docs](#leer-docs): `load` y `listCode`.
- [Revisar enlaces](#revisar-enlaces): `checkLinks` y `resolveLink`.
- [Revisar diagramas](#revisar-diagramas): `checkDiagrams`.
- [Revisar términos](#revisar-términos): `checkTerms`.
- [Revisar vigencia](#revisar-vigencia): `checkFreshness` y `gitChanges`.
- [Revisar cobertura](#revisar-cobertura): `checkCoverage`.

</details>

**Siguiente:** [Caso conductor](driving-case.md). Los cuatro pasos ejecutados, con su salida real.
