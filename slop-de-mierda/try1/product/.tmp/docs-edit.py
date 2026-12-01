def sub(p,a,b):
    s=open(p,encoding="utf8",newline="").read()
    assert a in s,(p,a[:40])
    open(p,"w",encoding="utf8",newline="").write(s.replace(a,b,1))
p="docs/efficiency/README.md"
sub(p,"verified: 2959460","verified: 490e1dc")
sub(p,"  - tools/internal/canon/skills.go\n","  - tools/internal/canon/skills.go\n  - .aquas-governance/agents/human-gate.md\n  - .aquas-governance/skills/human-gate/SKILL.md\n")
sub(p,"- `human-gate`: sin lista `tools`.\n","- `human-gate`: Agent, Bash, Write, Skill, SendMessage (ver [Sesión principal](#sesión-principal)).\n")
sub(p,"Además, `human-communication` pasó de regla de `.claude/rules/` a skill del `human-gate`: las reglas se cargan en todos los roles, una skill solo en quien la declara.","Además, `human-communication` pasó de regla de `.claude/rules/` a skill; solo la sesión principal la recibe, como estilo de salida (ver [Compilar](#compilar)).")
sub(p,"y genera `.claude/skills/human-communication/SKILL.md`. Con","y no genera `.claude/skills/human-communication/`. Con")
sub(p,"Las reglas de comunicación vuelven a cargarse de forma determinista solo en la sesión principal: `aquas compile` también genera","Las reglas de comunicación se cargan de forma determinista solo en la sesión principal: `aquas compile` genera")
sub(p,"desde esa skill y declara `outputStyle` en `.claude/settings.json`.","desde la skill `human-communication` y declara `outputStyle` en `.claude/settings.json`. Solo emite la skill en `.claude/skills/` si el arnés no tiene carpeta de estilos de salida; con carpeta, llega una sola vez, como estilo, y el `human-gate` ya no la carga con `Skill` (8,7 KB repetidos en su historial).")
sub(p,"## Guarda de la carpeta de arranque\n","""## Sesión principal

El `human-gate` declara `tools: Agent, Bash, Write, Skill, SendMessage` y las skills `grill-with-docs` y `human-gate`. Sin Read, Edit, Grep ni Glob, lo que haya que leer del repositorio lo trae el `reader`, y el backlog se consulta con la salida de `aquas backlog`. Según la [documentación oficial](https://code.claude.com/docs/en/sub-agents), con `--agent` el hilo principal toma las restricciones de herramientas del subagente.

Medición del 2026-11-30 con `claude -p "Responde solo: ok" --output-format json`, desde la raíz (con cambios sin commit). El número y los bytes de las definiciones de herramientas salen del registro `api-request-shape` del transcript de la sesión (JSON compacto de cada definición), y el contexto es `input + cache_write + cache_read` del primer `usage`. No se fija ningún umbral.

| | Antes | Después |
|---|---|---|
| Definiciones de herramientas de la petición | 16 | 7 |
| Bytes de esas definiciones | 73 818 | 18 333 |
| Contexto de la primera respuesta (tokens) | 56 903 | 37 305 |

`SendMessage` queda usable: una sesión `claude -p` con el `human-gate` lanzó un `reader`, cargó la skill `human-gate` con `Skill` y envió un `SendMessage` al `reader` ya terminado, sin error de herramienta faltante.

## Guarda de la carpeta de arranque
""")
sub(p,"Esta medición corresponde a la tajada S3 de la [feature](../../GLOSSARY.md) `efficiency`.","Estas mediciones corresponden a las tajadas S3 y S6 de la [feature](../../GLOSSARY.md) `efficiency`.")
p="docs/canon-compilation/build-agents.md"
sub(p,"verified: 6a20987","verified: 490e1dc")
sub(p,"Se diseñó así para que las reglas de comunicación lleguen siempre a la sesión del `human-gate` sin que nadie invoque la skill.","Se diseñó así para que las reglas de comunicación lleguen siempre a la sesión del `human-gate` sin que nadie invoque la skill. Con carpeta de estilos, `aquas compile` no emite además `.claude/skills/human-communication/`; un arnés sin carpeta de estilos recibe la skill en su carpeta de skills. Medición del 2026-11-30 (`claude -p` desde la raíz, mismo sondeo, con cambios sin commit): el `human-gate` pasó de 16 a 7 definiciones de herramientas (73 818 a 18 333 bytes) y su primera respuesta de 56 903 a 37 305 tokens de contexto; detalle en [Eficiencia del arranque](../efficiency/README.md#sesión-principal).")
