# La certificación corre la regresión de las features dependientes, y un bug obliga a recertificar

Certificar la feature A corre sus pruebas integrales y también las de cada feature certificada que depende de A, directa o indirectamente. Corregir un bug en una feature ya certificada vuelve a crear su fila `certification`. Se decidió así porque un cambio que no revisa sus dependencias rompe lo que se apoya en él sin que nadie lo vea.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar)

## Consequences

- Las dependencias se leen de `depends_on` en cada `feature.json`; el recorrido transitivo lo hace el código, no el modelo.
- Una certificación puede fallar por una feature distinta de la que se está cerrando; ese fallo entra como `bug` del slice dueño del criterio roto.
