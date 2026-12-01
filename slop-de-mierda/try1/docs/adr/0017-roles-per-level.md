# Cada nivel tiene sus roles: el architect trabaja en las dos esquinas

El slice se valida con `implementer` (prueba en rojo comprobada y luego en verde), `qa` (reejecuta las pruebas y confirma que el rojo fue real), `reviewer` (estándares del código) y `auditor` (evidencia por criterio y nada fuera de alcance). La feature tiene al `architect` en las dos esquinas: al definirla propone el diseño y la partición en slices, que el humano aprueba; al certificarla revisa la feature completa contra ese diseño. En la certificación, `qa` corre en modo adversarial las pruebas integrales y la regresión de las features dependientes, y el `auditor` cierra. Se decidió así para separar juzgar el diseño de probar que funciona, y para que el slice no tenga que decidir cómo construir.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar)

## Considered Options

- Que el architect hiciera el code review y las pruebas integrales al certificar: descartado, porque repetía la revisión de estándares que el reviewer ya hace en cada slice ([ADR 0008](0008-reviewer-separate-from-auditor.md)), y porque quien juzga el diseño no debe ser quien prueba que funciona.

## Consequences

- El architect no entra en los slices; su diseño queda escrito en `feature.json` antes del primer slice.
- El human gate consulta al architect durante el refinamiento, pero el architect sigue sin hablar con el humano ([ADR 0002](0002-human-gate-only-agent-that-talks-to-human.md)).
- La descripción del rol architect en el atlas cambia: hoy dice que diseña tareas que le manda el orquestador.
