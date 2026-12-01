# Necesidades del humano · aquas-harness

Inventario de todo lo que pediste, sacado de los registros de turno (`product/work/turns/*/turn.json`) y de las iniciativas (`product/work/initiatives/`). Son los resúmenes refinados, no tus palabras exactas. Fecha de corte: 2026-12-01.

## 1. Orden recomendado

Este orden pone primero lo que más repetiste: gastar menos y quitar piezas. Cada punto dice de qué turnos sale.

1. **Gastar menos tokens, medido con números.** Lo pediste cuatro veces (turnos 20261129-171630, 20261129-203439, 20261129-213532 y 20261201). Uno o dos turnos gastaban cerca del 1 % de la cuenta semanal.
   - **Dato medido:** un bug de 6 líneas costó 1.780.092 tokens de entrada y 101 llamadas a herramientas. Solo 2 de esas llamadas escribieron código.
   - **Recortes medidos, de mayor a menor ahorro:**
     1. Un solo agente por cambio, en vez de cinco: entre 58 % y 66 % menos.
     2. Validar el resultado antes de entregarlo: 14,5 % menos.
     3. Prohibir `cd … &&`, porque la carpeta de trabajo ya es la raíz: 6,3 % menos.
     4. Sacar el esquema de `result` incrustado en cada agente: 6,8 % menos.
2. **Menos agentes y menos pasos por fila.**
   - Un cambio chico no pasa por reviewer, QA y auditor aparte (fila 130).
   - Abrir y cerrar una fila con un solo comando (fila 131).
   - Reducir las iteraciones con buenas prácticas verificadas, sin topes.
3. **Bajar la carga fija de cada sesión y de cada agente.** Medido: entre 15.801 y 22.894 tokens por trabajador antes de leer el contrato, y 44.049 en la sesión principal.
4. **Sacar la documentación (`docs/`) del flujo.** La skill `capability-docs` queda para usarla a demanda (turno 20261201). Está a medias: los cambios están en el árbol de trabajo, sin commit (fila 158).
5. **Registro determinista.** Todo pedido queda en el backlog y no en la memoria del agente, y sobrevive a la compactación (turno 20261129-203439).
6. **Memoria caliente y archivo.** Un archivo de solo rutas que permita retomar tras una caída o un /clear. El material de cada ítem terminado se archiva fuera del contexto (turno 20261129-213532).
7. **Guardián de herramientas por rol.** Hoy está activo, pero sus listas se escribieron sin recorrer el trabajo real de cada rol. Por eso bloquea a los verificadores, al orquestador e incluso el registro de turnos (iniciativa tool-guard).
8. **Chequeo de cierre por agente.** Hay un checklist de lo que el código no puede juzgar antes de entregar (iniciativas closing-check y closing-check-roles).
9. **Sacar el registro de trabajo de `product/`.** Así `product/` queda solo para la aplicación de cada instancia (turno 20261129-231250).
10. **Auditoría del repositorio y prueba real.** Primero una auditoría con evidencia de lo que se cumple. Después una prueba con otra sesión que construya algo sencillo (una landing page) y mida si se cumplen las directivas (turno 20261129-201031).

## 2. Estado conocido

- **tool-guard / central-guard:**
  - Hechos y con commit: S1 (`30d1037`), S2 (`4d897ce`), S3 (`33b83d2`), S4 (`7a6e40a`) y el bug 157 (último commit).
  - La certificación S5 (fila 139) está en pausa.
- **Fila 158 (sacar la documentación del flujo):** cambios sin commit, bloqueada por el guardián.
- **Filas 142 a 156:** 15 slices pendientes de las otras iniciativas, en su orden original.
- **Las dos filas inbox del turno 20261129-213532** (filas 130 y 131, re-agregadas como 133 y 134, luego 140 y 141): canceladas para dar paso al guardián. Siguen sin hacer.
- **El resto:** su estado está en `product/work/backlog.json` y en `backlog-archive.json`. No lo verifiqué para este documento.

## 3. Necesidades por turno

- **20261129-015155:** agregar un comentario de documentación a una declaración de Go en `tools/`.
- **20261129-022738:** definir AQUAS Driven Development:
  - iniciativa, feature, slice y bug;
  - backlog con un solo ítem en curso, inbox y orden por prioridad;
  - certificación con pruebas integrales, QA adversarial y revisión del arquitecto.
- **20261129-151958:**
  - un hook al terminar el turno que obligue al orquestador a revisar un checklist antes de devolver su resultado;
  - el hook se declara en el canon y se compila por arnés, con la lógica central en `aquas`.
- **20261129-171630:**
  - controlar el consumo de tokens (unos 13 USD en una iteración);
  - medir, anotar y hacer retrospectivas, sin topes;
  - que cada trabajador no arrastre contexto ni repita trabajo;
  - un JSON de telemetría por turno, armado por un programa determinista.
- **20261129-201031:**
  - auditoría completa del repositorio de gobierno;
  - después, una prueba real con otra sesión que mida el cumplimiento de las directivas.
- **20261129-203439:**
  - prioridad absoluta a reducir tokens;
  - todo pedido se registra en el backlog;
  - `product/.tmp/` fuera de git;
  - nombrar el need por su fila.
- **20261129-204757:** impedir trabajar con una sesión abierta fuera de la raíz del repositorio.
- **20261129-213532:**
  - reducir iteraciones de todos los agentes;
  - auditar las conversaciones contra lo pedido;
  - memoria caliente;
  - archivar el material terminado;
  - bajar la carga fija (sistema 11,8K, herramientas MCP 13K, memoria 11K, skills 9K);
  - menos agentes por fila (fila 130);
  - abrir y cerrar una fila con un comando (fila 131).
- **20261129-222159:** controles deterministas que impidan refinar o mezclar pedidos nuevos en un ítem en curso.
- **20261129-224818:** que el chequeo de cierre exija la documentación al día. Lo revocaste el 20261201.
- **20261129-231250:** sacar el registro de trabajo de `product/`.
- **20261130-001405:** cargar las reglas de comunicación del human-gate de forma determinista.
- **20261130-115446:** cada fila del backlog lleva su fecha de modificación y la ruta a su necesidad.
- **20261130-230738:**
  - guardián central con lista cerrada por rol;
  - Python prohibido;
  - la clasificación va primero en las respuestas del human-gate.
- **20261201 (sin registrar, porque el guardián lo impidió):**
  - sacar la documentación del flujo;
  - medir el costo con números;
  - dejar solo al orquestador como agente de trabajo.

## 4. Errores que reportaste

- Códigos sin descripción en los mensajes (D1 a D6, P1 a P8).
- El resumen repetido en el cuerpo, el tablero y el recuadro de la app.
- Mensajes escritos sin cargar las reglas de comunicación.
- El pedido de priorizar tokens guardado en la memoria del agente en vez del backlog.
- El orquestador cerraba antes de que su trabajador terminara.
- El chequeo de cierre no sellaba en la app de escritorio, y su bloqueo llegaba después de la entrega.
- La regla D6 marcaba falsos positivos y luego dejó de detectar un `git push` entre comillas.
- Un análisis escrito en Python en un repositorio de herramientas en Go.
- La auditoría mezcló un proyecto ajeno.
- Se pidió reiniciar sin dejar memoria caliente ni commit.
- Filas sin fecha, y la certificación como fila aparte, contra lo que pediste.
- Una feature completa frenada por depender de otra sin efecto real.
- 2026-12-01: 1,78 millones de tokens para un bug de 6 líneas, y un guardián que bloquea el propio flujo.
