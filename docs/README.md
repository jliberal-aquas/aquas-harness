# Documentación del gobierno AQUAS

Aquí se explica, de lo abstracto a lo detallado, cada [capacidad](../GLOSSARY.md) del gobierno: para qué sirve, cómo funciona y cómo se construyó. Los términos del proyecto se definen una sola vez en el [glosario](../GLOSSARY.md); las decisiones difíciles de revertir están en [`adr/`](adr/).

## Capacidades

| Capacidad | Qué hace |
|---|---|
| [Ciclo del pedido](request-cycle/README.md) | Recibe tu mensaje en el [human gate](../GLOSSARY.md), lo refina hasta un [contrato](../GLOSSARY.md) `need` y lo pasa al [orquestador](../GLOSSARY.md), que lo reparte en [tareas](../GLOSSARY.md) a los [trabajadores](../GLOSSARY.md) y exige evidencia de cada criterio. |
| [Compilación del canon](canon-compilation/README.md) | Une las reglas, la configuración, las skills y los agentes de cada [capa](../GLOSSARY.md) y las escribe donde las lee cada [arnés](../GLOSSARY.md). |
| [Validación de contratos](contract-validation/README.md) | Revisa con código que cada JSON que un agente le entrega a otro cumpla su schema. |
| [Revisión de la documentación](docs-review/README.md) | Revisa con código los enlaces, diagramas, términos y [vigencia](../GLOSSARY.md) de `docs/`, y que todo el código tenga página. |
| [Backlog de AQUAS Driven Development](aquas-driven-development/README.md) | Guarda en dos archivos JSON las filas de trabajo y decide con código cuál se ejecuta: una sola a la vez, en orden fijo y sin adelantarse a las [features](../GLOSSARY.md) de las que depende. |
| [Eficiencia del arranque](efficiency/README.md) | Mide el contexto de arranque de cada [rol](../GLOSSARY.md) y lo aligera con la lista `tools` mínima que `aquas compile` escribe en cada agente. |
| [Compuerta determinista del turno](deterministic-gate/README.md) | Registra cada mensaje del [human gate](../GLOSSARY.md) con `aquas turn`: guarda `raw.json` y `turn.json`, crea el [inbox](../GLOSSARY.md) y devuelve el backlog y el ítem a atacar. |

## Cómo se mantiene
Estas páginas las escribe la skill `capability-docs` y las revisa `go run ./tools/cmd/aquas docs check` desde la raíz: enlaces, cajas de diagramas sin enlace, términos usados antes de explicarse, páginas desactualizadas respecto de su código y archivos de `tools/`, de `.aquas-governance/config/contracts/`, de `.aquas-governance/agents/` o el `SKILL.md` de una skill que ninguna página documenta.
