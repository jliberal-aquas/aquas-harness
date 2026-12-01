# Las palabras exactas del humano nunca llegan al orquestador

Las palabras del humano se guardan sin cambios solo en `product/work/turns/<turn-id>/raw.json`, que escribe únicamente el human gate. El orquestador recibe solo el contrato `need`, con la necesidad ya refinada, para que planifique sobre lo decidido y no sobre una frase ambigua.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `27a6037`)

## Consequences

- El orquestador tiene prohibido leer `raw.json`. Hoy la prohibición vive solo en su instrucción: no hay un gancho que la haga cumplir.
- Si el `need` queda incompleto, el orquestador no puede recuperar el dato del mensaje original: debe devolver `blocked`.
