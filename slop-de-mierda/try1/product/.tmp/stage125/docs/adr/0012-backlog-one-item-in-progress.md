# El backlog tiene un solo ítem en curso, y el inbox reemplaza a on_hold

El trabajo se ejecuta desde un backlog cuyas filas son de tipo `bug`, `inbox`, `slice` o `certification`, y solo una fila puede estar en curso. Una necesidad que llega mientras hay un ítem en curso entra como fila `inbox` que apunta a su carpeta de turno; se refina cuando ese ítem termina, y entonces se reemplaza por sus slices. El orden pone primero los bugs, después el inbox y después el resto. Se decidió así para que nada se ejecute a medias y para que ninguna necesidad guardada quede sin refinar mientras el trabajo avanza sobre algo que ya pudo caducar.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar)

## Considered Options

- Mantener `status: on_hold` en el turno además del inbox: descartado, porque con dos mecanismos una necesidad puede quedar olvidada en uno de ellos.
- Certificar la feature sin fila propia: descartado, porque la certificación también ocupa el único lugar en curso y, sin fila, podría saltarse.

## Consequences

- La fila `certification` la crea el código cuando termina el último slice de una feature; nadie la escribe a mano.
- Pausar exige un motivo y libera el lugar en curso. Esperar una respuesta del humano no es pausar: el ítem sigue en curso.
- Cancelar cierra un ítem que resultó innecesario.
- Las filas guardan las rutas de sus documentos (turno, definición, pruebas), nunca el contenido, porque el backlog se carga en contexto.
