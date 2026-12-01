# Eficiencia por medición y retrospectiva; el chequeo de cierre se parte en dos features

El consumo de tokens se controla midiendo, no bloqueando. Cada contrato `task` y `result` nombra su turno con `turn_path`, y `aquas telemetry collect` arma un `telemetry.json` por turno leyendo los archivos del arnés: un nodo por agente, con su padre, rol, modelo, llamadas, herramientas y tokens por tipo. La telemetría nunca bloquea. Se evalúa en una retrospectiva al certificar cada feature. Para que un trabajador no arrastre el contexto de lo anterior, cada uno arranca con herramientas mínimas por rol y el orquestador parte el trabajo del implementer por paquete.

La feature de eficiencia depende del chequeo de cierre, porque el chequeo de evidencia y el `self_check` son parte de lo que la retrospectiva mide. Para no esperar los chequeos por rol, `closing-check` queda solo con el mecanismo y el chequeo del orchestrator, y los chequeos del implementer, del qa y del human-gate pasan a la feature `closing-check-roles`. Para que `closing-check` pueda certificarse sin terminar sus filas viejas, `aquas backlog cancel` crea la certificación cuando cancela el último slice abierto de una feature que ya tiene uno terminado (feature `cancel-certification`).

## Status

accepted (2026-11-29, turno `20261129-171630`; sin implementar)

## Considered Options

- Topes o presupuestos que bloqueen por gasto: descartado por directiva del humano; obligan a votar excepciones y bajan la calidad.
- Adivinar el turno por la carpeta más reciente: descartado, porque falla cuando hay un inbox abierto mientras otro turno trabaja.
- Quitar la dependencia de eficiencia sobre el chequeo de cierre: descartado, porque la dependencia es real; se partió la feature en vez de quitarla.
- Hooks de telemetría por subagente con archivo de bloqueo: descartado; un solo `collect` al terminar cada respuesta de la sesión principal escribe con archivo temporal y renombre.

## Consequences

- Hay cuatro certificaciones en la tanda: `cancel-certification`, `closing-check`, `efficiency` y `closing-check-roles`. Su costo se revisa en la primera retrospectiva.
- La captura de payloads queda fuera; es otra solicitud.
