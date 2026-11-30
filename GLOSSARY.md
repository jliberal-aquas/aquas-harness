# Gobierno AQUAS

Arnés de gobernanza de Silicon Saint: reglas, configuración y skills que dirigen a los agentes, y la documentación que explica lo que el gobierno sabe hacer.

## Estructura del gobierno

**Repositorio central**:
El repositorio del que nace el arnés y donde se escribe su gobierno; se declara con `central_repo: true` en la configuración. Los demás repositorios son instancias.
_Avoid_: root repo, repo raíz, repo principal

**Instancia**:
Un repositorio que recibe el arnés instalado desde el repositorio central y solo escribe en su carpeta de producto.
_Avoid_: copia, satélite

**Capa**:
Una fuente de reglas, configuración y skills: primero gobierno, después producto; la última tiene la palabra final.
_Avoid_: nivel, fuente

**Canon**:
Las reglas escritas a mano en las capas; es lo único que se edita, nunca su versión compilada.
_Avoid_: reglas fuente, master

**Arnés**:
El programa que ejecuta al agente (por ejemplo Claude Code) y lee el canon ya compilado en su propia carpeta.
_Avoid_: harness, runtime

**Sección**:
Una subcarpeta de una capa con un tipo de contenido: `canon` (reglas), `config` (configuración) o `skills`.
_Avoid_: tipo, categoría

**Aporte**:
Lo que una capa trae para un mismo archivo de salida; un archivo compilado reúne los aportes de todas las capas en orden.
_Avoid_: parte, fragmento

**Huérfano**:
Un archivo dentro de las carpetas del arnés que ninguna capa produce; se avisa, nunca se borra solo.
_Avoid_: sobrante, basura

## Roster de agentes

**Roster**:
El conjunto de roles de agente que el gobierno define y compila en cada arnés.
_Avoid_: equipo, plantilla de agentes

**Atlas**:
La configuración del roster: por cada rol, su modelo exacto, esfuerzo, descripción, arneses, skills y contratos, más el agente por defecto. Es la única fuente de esos datos.
_Avoid_: registro de agentes, config de agentes

**Rol**:
Un agente del roster con una función fija; su nombre técnico va en inglés (p. ej. `human-gate`, `orchestrator`).
_Avoid_: perfil, persona

**Human gate**:
El rol que conversa con el humano; es el agente por defecto y el único que se dirige a él.
_Avoid_: asistente, interfaz

**Turno**:
Una necesidad del humano, desde el mensaje que la trae hasta que su refinamiento la convierte en ítems del backlog, aunque tome varios mensajes.
_Avoid_: pedido, mensaje, sesión

**Refinamiento**:
Las preguntas con que el human gate afina la necesidad de un turno, cada una con su porqué, su recomendación y la respuesta del humano, hasta que no queda ninguna abierta.
_Avoid_: refinación, aclaración

**Contrato**:
Un JSON tipado que un agente entrega a otro y que se valida con código contra su schema: `raw`, `turn`, `need`, `plan`, `task`, `result` o `answer`.
_Avoid_: mensaje, payload

**Orquestador**:
El rol que recibe solo el contrato `need`, lo convierte en un plan de tareas, despacha cada tarea a un trabajador y devuelve un `result`.
_Avoid_: coordinador, manager

**Trabajador**:
Un rol que recibe una tarea del orquestador y devuelve un `result`: `architect`, `implementer`, `qa`, `reviewer`, `auditor` o `reader`.
_Avoid_: worker, subagente

**Tarea**:
La unidad de trabajo que el orquestador entrega a un trabajador como contrato `task`; el orquestador parte cada slice en tareas.
_Avoid_: slice (es la unidad de la metodología, no la del orquestador), tramo, paso

## AQUAS Driven Development

La metodología con que se planifica y se certifica el trabajo: toda necesidad se parte en Initiative, Feature y Slice, y se ejecuta desde un backlog con un solo ítem en curso.

**Initiative**:
Un objetivo de producto planificado que agrupa features y tiene exactamente una capacidad: su página en la documentación.
_Avoid_: iniciativa, épica, proyecto

**Feature**:
Un conjunto de slices de una initiative que se certifica junto, con sus pruebas integrales definidas desde el inicio. Ejemplo: CRUD del maestro de usuarios.
_Avoid_: funcionalidad, característica

**Slice**:
La unidad de trabajo de una feature que se construye, se prueba y se revisa sola, y termina con un resultado válido. Ejemplo: el POST del maestro de usuarios.
_Avoid_: tramo, tarea, historia

**Bug**:
Un ítem del backlog que corrige un criterio incumplido de un slice y apunta a ese slice. Nace de un error que reporta el humano o de una prueba del agente.
_Avoid_: defecto, incidencia; «error» es lo que reporta el humano en un turno

**Cambio de alcance**:
Un comportamiento que ningún slice prometía; vuelve a su feature, que actualiza su definición y sus pruebas y recibe un slice nuevo.
_Avoid_: bug (un bug solo existe si falla un criterio ya escrito)

**Backlog**:
La lista de ítems por hacer, una fila por línea: el orden de las líneas es la prioridad y `next` impone el tipo (bug, inbox, slice). Cada fila guarda ids, el turn_id, sus fechas `created_at` y `updated_at`, su `priority` y el `path` del archivo que lee quien la ejecuta, nunca contenido; solo `aquas backlog` escribe esos campos.
_Avoid_: cola, tablero, lista de pendientes

**Inbox**:
Una fila del backlog con una necesidad que llegó mientras otro ítem estaba en curso y que aún no se refina; guarda su turn y no se pausa.
_Avoid_: on hold, pendiente, bandeja

**Certification**:
El último slice de cada feature, marcado con `certification: true` en su `feature.json`; no es un tipo de fila. Corre las pruebas integrales, la QA adversarial y la revisión del arquitecto, y su fila espera mientras otra fila de su feature siga abierta. Ante un fallo se agrega el bug del slice dueño y se pausa su fila.
_Avoid_: cierre, aprobación, QA final

## Chequeo de cierre

**Chequeo de cierre**:
Lo que corre cuando un agente intenta terminar. Primero van los chequeos por código, que bloquean con el error exacto, y después el checklist de cierre.
_Avoid_: hook, stop hook, recordatorio

**Checklist de cierre**:
Las preguntas sobre lo que el código no puede juzgar. El agente las responde en `self_check` antes de terminar.
_Avoid_: autoevaluación, recordatorio, lista de verificación

**Adaptador**:
La pieza del binario `aquas` que traduce entre un arnés y la lógica central: lee lo que el arnés manda y responde en su formato.
_Avoid_: wrapper, walker, shim

## Documentación de capacidades

**Capacidad**:
Algo que el gobierno sabe hacer hoy, documentado en tres partes: para qué sirve, cómo funciona y cómo se construyó. Ejemplo: la Compilación del canon. Es la página de una initiative.
_Avoid_: feature, initiative (esas palabras nombran trabajo planificado, no lo que se documenta)

**Proceso**:
Una caja del diagrama de flujo de una capacidad; tiene su propia página con un diagrama más detallado.
_Avoid_: paso, módulo, etapa

**Hoja**:
Un proceso que corresponde a una sola función sin bifurcaciones; ahí termina el descenso de páginas.
_Avoid_: nodo final, detalle

**Caso conductor**:
El único ejemplo de principio a fin de una capacidad, ejecutado de verdad, que reaparece en cada página a la profundidad que toca.
_Avoid_: ejemplo end-to-end, caso de uso, demo

**Unidad de explicación**:
El orden fijo de cada página de capacidad o proceso: lo que entra y lo que sale se muestran en diagramas antes de nombrar el mecanismo, y el detalle completo queda plegado al final.
_Avoid_: plantilla de sección

**Primera mención**:
La primera aparición de un término del glosario en una página; debe enlazar a su definición o explicarlo ahí mismo.
_Avoid_: primer uso

**Vigencia**:
La correspondencia entre una página y los archivos que documenta, en el commit en que se verificó; se pierde cuando esos archivos cambian después.
_Avoid_: actualización, frescura
