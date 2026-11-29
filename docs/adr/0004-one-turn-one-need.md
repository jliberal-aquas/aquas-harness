# Un turno es una necesidad

Un turno abarca una sola necesidad del humano, desde el mensaje que la trae hasta que su contrato `need` queda completo, aunque el refinamiento tome varios mensajes. Cada turno deja su registro en `product/work/turns/<turn-id>/` (`raw.json` y `turn.json`), con un ID tomado de la hora UTC en formato `AAAAMMDD-HHMMSS`.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `27a6037`)

## Consequences

- Solo hay un pedido en ejecución a la vez. Una necesidad nueva que llega mientras otra corre queda con `status: on_hold`.
- El registro del turno vive en la carpeta del producto, así que también existe en las instancias.
