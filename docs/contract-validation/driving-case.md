---
sources:
  - tools/cmd/aquas/main.go
  - tools/internal/contract/validate.go
  - .aquas-governance/config/contracts/raw.schema.json
  - .aquas-governance/config/contracts/turn.schema.json
verified: d9690f4
---

# Caso conductor: el registro de un turno pasa por el validador

> **En una frase.** Tres archivos `raw.json` de prueba, validados cinco veces con `aquas validate`, muestran cada respuesta real del validador: válido, campo con formato incorrecto, lista vacía, tipo desconocido y archivo validado contra el tipo equivocado.

## Estás aquí

Este es el [caso conductor](../../GLOSSARY.md) de la [Validación de contratos](README.md). Recorre todo el mapa:

```mermaid
flowchart LR
  A[Unir schemas] --> B[Elegir schema] --> C[Compilar schemas] --> D[Validar documento]
```

- [Unir schemas](README.md#unir-schemas): todos los pasos.
- [Elegir schema](README.md#elegir-schema): pasos 1 y 4.
- [Compilar schemas](README.md#compilar-schemas): paso 2.
- [Validar documento](README.md#validar-documento): pasos 1, 2, 3 y 5.

## Lo que ya sabes

La [página principal](README.md) explica que `aquas validate` compara un [contrato](../../GLOSSARY.md) con su JSON Schema. Aquí se ve con el archivo `raw.json` que el [human gate](../../GLOSSARY.md) guarda al abrir un [turno](../../GLOSSARY.md): las palabras exactas del humano.

Ejecución real: 2026-11-29, en `product/.tmp/contract-validation/`, desde la raíz del repositorio y con el binario compilado del commit `f92dda8`. Se usa el binario y no `go run` porque `go run` cambia el código de salida 2 por 1.

## Entrada

Tres archivos escritos a mano. Solo cambia un campo entre ellos:

```text
raw.json
  { "turn_id": "20261128-153000",
    "messages": [ { "at": "2026-11-28T15:30:00Z", "text": "Creo que la documentación está un poco desactualizada." } ] }

raw-bad-id.json   igual, pero "turn_id": "2026-11-28"
raw-empty.json    igual, pero "messages": []
```

## Resultado

Salida real, sin editar.

**Paso 1 · el archivo cumple.**

```text
> aquas validate raw product/.tmp/contract-validation/raw.json
válido product/.tmp/contract-validation/raw.json (raw)
código de salida: 0
```

**Paso 2 · `turn_id` sin el formato `AAAAMMDD-HHMMSS`.** La regla vive en `turn.schema.json` y `raw.schema.json` la cita:

```text
> aquas validate raw product/.tmp/contract-validation/raw-bad-id.json
inválido product/.tmp/contract-validation/raw-bad-id.json: no cumple raw.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/raw.schema.json#'
- at '/turn_id': '2026-11-28' does not match pattern '^\\d{8}-\\d{6}$'
código de salida: 1
```

**Paso 3 · un turno sin mensajes.** `raw.schema.json` exige al menos uno:

```text
> aquas validate raw product/.tmp/contract-validation/raw-empty.json
inválido product/.tmp/contract-validation/raw-empty.json: no cumple raw.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/raw.schema.json#'
- at '/messages': minItems: got 0, want 1
código de salida: 1
```

**Paso 4 · un tipo que no existe.** No hay schema `order`; la respuesta lista los diez tipos conocidos:

```text
> aquas validate order product/.tmp/contract-validation/raw.json
inválido product/.tmp/contract-validation/raw.json: tipo de contrato desconocido "order" (conocidos: answer, backlog, feature, initiative, need, plan, raw, result, task, turn)
código de salida: 2
```

**Paso 5 · el archivo correcto con el tipo equivocado.** El mismo `raw.json` del paso 1, validado como `turn`, reporta cada campo que falta y el que sobra:

```text
> aquas validate turn product/.tmp/contract-validation/raw.json
inválido product/.tmp/contract-validation/raw.json: no cumple turn.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/turn.schema.json#'
- at '': missing properties 'status', 'classification', 'refinement', 'response'
- at '': additional properties 'messages' not allowed
código de salida: 1
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Qué falló?} -->|nada| O([Paso 1: código 0])
  Q -->|un campo del archivo| F([Pasos 2, 3 y 5: código 1])
  Q -->|el tipo pedido| X([Paso 4: código 2])
```

El validador separa dos problemas distintos: un archivo que hay que corregir (código 1) y una pregunta mal hecha (código 2). Una consecuencia directa: un agente que recibe 1 corrige su JSON, y uno que recibe 2 revisa el comando.

**Siguiente:** [Validación de contratos](README.md). Vuelve a la vista completa.
