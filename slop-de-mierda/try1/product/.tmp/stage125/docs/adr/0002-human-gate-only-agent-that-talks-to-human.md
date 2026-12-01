# El human gate es el único agente que habla con el humano

Decidimos separar la conversación de la ejecución: el rol `human-gate` es el agente por defecto, clasifica y refina cada mensaje del humano y no ejecuta el pedido; ningún otro rol se dirige al humano. Se diseñó así para que el humano tenga un solo interlocutor y para bajar el gasto de tokens, porque los trabajadores no cargan la conversación.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `27a6037`)

## Consequences

- Cuando el orquestador necesita una decisión, no pregunta: devuelve `status: blocked` y el human gate le plantea la pregunta al humano y responde con un contrato `answer`.
- `.claude/settings.json` declara `human-gate` como agente por defecto; lo escribe la compilación a partir de `default_agent` en `agents/atlas.json`.
