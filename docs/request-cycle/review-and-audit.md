---
sources:
  - .aquas-governance/agents/implementer.md
  - .aquas-governance/agents/reviewer.md
  - .aquas-governance/agents/auditor.md
  - .aquas-governance/skills/orchestrate/SKILL.md
  - .aquas-governance/skills/review/SKILL.md
  - .aquas-governance/skills/audit/SKILL.md
  - .aquas-governance/config/contracts/result.schema.json
verified: 7fd0ef4
---

# Revisar y auditar

> **En una frase.** Después del implementador, el revisor comprueba que el código cumpla los estándares del [arnés](../../GLOSSARY.md) y el auditor vuelve a ejecutar cada comprobación para confirmar que cada criterio del `need` tenga evidencia real; un hallazgo `hard` de cualquiera de los dos devuelve la [tarea](../../GLOSSARY.md) al implementador.

## Estás aquí

```mermaid
flowchart LR
  A[Recibir mensaje] --> B[Refinar necesidad] --> C[Orquestar tareas] --> D[Revisar y auditar]
  style D fill:#ffd54f,stroke:#333,stroke-width:3px,color:#000
```

- [Recibir mensaje](receive-message.md): abre el [turno](../../GLOSSARY.md) y clasifica el mensaje.
- [Refinar necesidad](refinement.md): pregunta lo que falta hasta cerrar el [contrato](../../GLOSSARY.md) `need`.
- [Orquestar tareas](orchestration.md): convierte el `need` en un plan de tareas.
- [Revisar y auditar](#revisar-y-auditar): esta página.

## Lo que ya sabes

En [Orquestar tareas](orchestration.md), el [orquestador](../../GLOSSARY.md) despachó T1 al implementador, que agregó una línea a `tools/internal/docs/check.go` y devolvió evidencia de AC1, AC2 y AC3. Un [trabajador](../../GLOSSARY.md) que se evalúa a sí mismo puede dar por cumplido lo que no cumplió; esta etapa pone a otros dos [roles](../../GLOSSARY.md) a comprobarlo.

## Entrada

Lo que el implementador entregó en `result-T1.json`:

```mermaid
flowchart TD
  e1[/"AC1: línea 92, // lineKind clasifica cada línea de la página"/] ~~~ e2[/"AC2: vet exit=0, test exit=0"/] ~~~ e3[/"AC3: en tools/ solo cambió check.go"/]
```

## Resultado

Un bloque por revisión. Cada una corrió en su propio agente, sin ver el contexto de la otra:

```mermaid
flowchart TD
  subgraph K1["T2 · revisor, eje de estándares"]
    direction LR
    a1[/"git diff, gofmt, go vet, go test"/] --> b1[/"findings: ninguno"/]
  end
  subgraph K2["T3 · auditor, eje del need"]
    direction LR
    a2[/"reejecuta las comprobaciones de AC1, AC2 y AC3"/] --> b2[/"findings: ninguno<br/>nada fuera de scope_in"/]
  end
  subgraph K3["result.json · cierre del orquestador"]
    direction LR
    a3[/"sin hallazgos hard"/] --> b3[/"status: done"/]
  end
  K1 ~~~ K2 ~~~ K3
  style b1 fill:#ffd54f,color:#000
  style b2 fill:#ffd54f,color:#000
  style b3 fill:#ffd54f,color:#000
```

El auditor no copió la evidencia del implementador: volvió a correr los comandos y anotó que coinciden. El revisor encontró que `gofmt -l` lista archivos que nadie tocó; la causa es que Git deja finales de línea CRLF en este equipo con Windows, y lo comprobó pasando una copia con finales LF. Evidencia real de T3, en `result-T3.json` del 2026-11-29:

```text
AC2 · go vet ./tools/... ; echo vet exit=$? ; go test ./tools/... ; echo test exit=$?
vet exit=0
ok  	aquas-tools/tools/cmd/aquas	0.309s
ok  	aquas-tools/tools/internal/canon	(cached)
ok  	aquas-tools/tools/internal/contract	(cached)
ok  	aquas-tools/tools/internal/docs	(cached)
test exit=0
(reejecutado por el auditor; coincide con la evidencia de T1)
```

## Revisión y auditoría son dos ejes separados

Recién aquí los nombres: la **revisión** mira si el código está bien escrito según `go-engineering`, los olores de código y SOLID; la **auditoría** mira si el código hace lo que pidió el `need`, nada más, y si cada criterio tiene evidencia. Se diseñaron como tareas separadas, cada una con su propio contexto, para que ninguno mezcle ni reordene los hallazgos del otro ([ADR 0008](../adr/0008-reviewer-separate-from-auditor.md)).

```mermaid
flowchart TD
  Q{¿El implementador cambió código Go?} -->|sí| R([Tarea al revisor y tarea al auditor])
  Q -->|no| A([Solo tarea al auditor])
```

Cada hallazgo es `hard` (rompe una regla escrita o un criterio) o `judgement` (un olor de código que no hace fallar la tarea).

## Cuándo se detiene

Un `result` con `status: done` no admite un hallazgo `hard`: el schema lo rechaza, así que nadie puede cerrar una tarea con un problema grave pendiente. Ejecución real con un archivo de prueba:

```text
> aquas validate result product/.tmp/request-cycle/result-done-with-hard-finding.json
inválido product/.tmp/request-cycle/result-done-with-hard-finding.json: no cumple result.schema.json: jsonschema validation failed with 'https://schemas.aquas.local/contracts/result.schema.json#'
- at '': 'allOf' failed
  - at '/findings/0/severity': value must be 'judgement'
código de salida: 1
```

## Síntesis

```mermaid
flowchart TD
  Q{¿Algún hallazgo hard?} -->|sí| B([La tarea vuelve al implementador])
  Q -->|no| D([El orquestador cierra con done])
```

Una tarea termina cuando dos roles distintos del que la hizo no encuentran nada grave. Una consecuencia directa: la evidencia que te llega en el `result` final fue reejecutada por el auditor, no solo declarada por el implementador.

<details>
<summary><strong>Detalle completo</strong> (para quien va a cambiar el código)</summary>

**Archivos:** el paso 5 de `.aquas-governance/skills/orchestrate/SKILL.md` despacha las dos tareas; `.aquas-governance/skills/review/SKILL.md` define el eje de estándares y `.aquas-governance/skills/audit/SKILL.md`, el eje del `need`; `result.schema.json` define `findings`.

**Campos de un hallazgo:** `id` (`F<n>`), `axis` (`standards` o `spec`), `severity` (`hard` o `judgement`), `file`, `line` (opcional), `rule`, `observed` y `fix`.

**El aviso de `gofmt` del caso conductor** no es un hallazgo: el revisor lo dejó como evidencia porque no se debe al cambio. Afecta a todo `gofmt -l` corrido sobre el árbol de trabajo de este equipo.

</details>

**Siguiente:** [Caso conductor](driving-case.md). El turno completo, paso a paso, con su salida real.
