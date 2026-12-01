# Todo trabajo se parte en Initiative, Feature y Slice, y un bug apunta a su slice

AQUAS Driven Development parte cada necesidad en Initiative → Feature → Slice. Un slice se construye y se prueba solo; una feature se certifica cuando terminan todos sus slices. Un bug solo existe si falla un criterio ya escrito en un slice, y apunta a ese slice. Un comportamiento que ningún slice prometía es un cambio de alcance: vuelve a la feature, que actualiza su definición y sus pruebas y recibe un slice nuevo. Se decidió así para que una corrección no contamine el resto de la feature y para que cada prueba tenga un dueño.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar)

## Consequences

- Cada initiative tiene exactamente una capacidad, su página en `docs/`. La capacidad se actualiza cuando se certifica una feature de esa initiative.
- Los nombres técnicos son `initiative`, `feature`, `slice` y `bug`. «Error» queda como el tipo de parte de un mensaje (`kind: error` en el contrato `turn`); el bug es el ítem que nace de él.
- La metodología se prueba primero en el repositorio central, y AQUAS Driven Development es su primera initiative.
