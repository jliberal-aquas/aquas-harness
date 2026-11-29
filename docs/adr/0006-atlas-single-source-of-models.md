# El atlas es la única fuente del modelo y el esfuerzo de cada rol

`.aquas-governance/agents/atlas.json` fija, por cada rol, su modelo con ID exacto (nunca un alias como `opus`), su esfuerzo, sus arneses, skills y contratos; `<rol>.md` trae solo las directrices. La compilación une ambos en `.claude/agents/<rol>.md`, para que cambiar un modelo sea editar un solo dato.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `27a6037`)

## Consequences

- La compilación rechaza alias de modelo, esfuerzos inválidos y referencias a skills o contratos que no existen.
- Modelos al 2026-11-28: `human-gate`, `orchestrator`, `architect` y `reviewer` con `claude-opus-5-5`; `auditor` con `claude-fable-5-2`; `implementer` y `qa` con `claude-sonnet-5-5`; `reader` con `claude-haiku-5-5`.
