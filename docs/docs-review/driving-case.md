---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/docs/check.go
  - tools/internal/docs/io.go
verified: 094f150
---

# Caso conductor: una página con errores hasta quedar en verde

> **En una frase.** Un repositorio de prueba con una página llena de errores, revisado cuatro veces con `aquas docs check`, muestra cada respuesta real: seis hallazgos, cero hallazgos, una página que pierde su [vigencia](../../GLOSSARY.md) y una revisión que no puede empezar.

## Estás aquí

Este es el [caso conductor](../../GLOSSARY.md) de la [Revisión de la documentación](README.md). Recorre todo el mapa:

```mermaid
flowchart LR
  L[Leer docs] --> A[Revisar enlaces] --> B[Revisar diagramas] --> C[Revisar términos] --> D[Revisar vigencia] --> E[Revisar cobertura]
```

- [Leer docs](README.md#leer-docs): pasos 1 y 4.
- [Revisar enlaces](README.md#revisar-enlaces): pasos 1 y 2.
- [Revisar diagramas](README.md#revisar-diagramas): pasos 1 y 2.
- [Revisar términos](README.md#revisar-términos): pasos 1 y 2.
- [Revisar vigencia](README.md#revisar-vigencia): pasos 1, 2 y 3.
- [Revisar cobertura](README.md#revisar-cobertura): pasos 1 y 2.

## Lo que ya sabes

La [página principal](README.md) explica que `aquas docs check` aplica seis revisiones con código. Aquí se ven sobre una página de prueba, en el orden en que alguien la escribiría, la corregiría y luego cambiaría su código.

Ejecución real: 2026-11-28, en `product/.tmp/docs-review/repo/`, un repositorio git propio. El binario se compiló del commit `422171f` más el control de cobertura de esta sesión, todavía sin commit. Se usa el binario y no `go run` porque `go run` cambia el código de salida 2 por 1.

## Entrada

Cuatro archivos escritos a mano y guardados en el commit `2772a49` del repositorio de prueba:

```text
GLOSSARY.md
  # G
  **Capa**:
  Una fuente de reglas.

tools/internal/greet/greet.go    package greet
tools/internal/greet/hello.go    package greet

docs/greeting/README.md
  # Saludo
  Cada capa trae su saludo. Ver [ejemplo](example.md).
  (diagrama)  A[Leer saludo] --> B[Escribir saludo]
  - [Leer saludo](#saludo): lee.
```

## Resultado

Salida real, sin editar.

**Paso 1 · la página tal como se escribió.** Cada revisión encuentra su error:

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

**Paso 2 · la página corregida.** Se agregó la cabecera con los dos archivos y `verified: 2772a49`, se enlazó `capa` al glosario, se quitó el enlace a `example.md` y se agregó `- [Escribir saludo](#saludo)` a la lista:

```text
> aquas docs check
1 páginas revisadas, 0 hallazgos
código de salida: 0
```

**Paso 3 · el código cambia y la página no.** Se editó `hello.go` sin tocar la página:

```text
> aquas docs check
docs/greeting/README.md:1: desactualizada: las fuentes cambiaron después de 2772a49 (sin commit: M tools/internal/greet/hello.go)
1 páginas revisadas, 1 hallazgos
código de salida: 1
```

**Paso 4 · falta el glosario.** Con `GLOSSARY.md` renombrado, la revisión no puede empezar:

```text
> aquas docs check
error: falta GLOSSARY.md en la raíz: ahí se definen los términos
código de salida: 2
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué encontró?} -->|nada| O([Paso 2: código 0])
  Q -->|errores en páginas o código sin página| F([Pasos 1 y 3: código 1])
  Q -->|no pudo leer| X([Paso 4: código 2])
```

Corregir una página consiste en recorrer sus hallazgos uno por uno hasta llegar a cero. Una consecuencia directa: el paso 3 vuelve a romper una página correcta sin tocarla, porque la vigencia depende del código y no del texto.

**Siguiente:** [Revisión de la documentación](README.md). Vuelve a la vista completa.
