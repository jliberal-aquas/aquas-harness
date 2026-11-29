# La compilación escribe directamente en la carpeta de cada arnés

La compilación lee la lista `harness` de `config/settings.json` y escribe en las carpetas que lee cada arnés (para Claude Code: `.claude/rules`, `.claude/skills`, `.claude/agents` y `.claude/aquas`), en lugar de un `dist/` intermedio citado desde `CLAUDE.md`. Se decidió porque Claude Code carga `.claude/rules` por sí solo.

## Status

accepted (registrado de forma retroactiva el 2026-11-28; implementado en el commit `2eed916`)

## Consequences

- Un arnés desconocido, una skill repetida en dos capas o una configuración sin `harness` detienen la compilación sin escribir nada.
- Un archivo en esas carpetas que ninguna capa produce se avisa como huérfano y nunca se borra solo.
