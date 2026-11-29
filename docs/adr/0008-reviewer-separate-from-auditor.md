# Revisión de estándares y auditoría van en tareas separadas

El rol `reviewer` revisa si el código cumple los estándares del arnés (`go-engineering`, olores de código, SOLID); el `auditor` revisa si cada criterio del `need` tiene evidencia y si el código hace lo pedido y nada más. El orquestador los despacha en dos tareas, cada una con su propio contexto, para que ninguno mezcle ni reordene los hallazgos del otro.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en los commits `e1e2713` y `b299e62`)

## Consequences

- Un hallazgo `hard` de cualquiera de los dos devuelve la tarea al implementador; un `result` con `status: done` no admite hallazgos `hard`.
