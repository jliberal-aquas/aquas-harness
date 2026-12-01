# Historial prompt a prompt del repositorio aquas-harness

Auditoría del 30-nov-2026. Compara, para cada mensaje del humano: qué pidió, qué hizo el agente, qué respondió y qué está hecho hoy en el repositorio.

## Resultado en una frase

La mayor parte de lo que se pidió como código existe y está commiteado (VERIFICADO con `git log`, `go test ./tools/...` en verde y `aquas compile -check` sin cambios). Lo que se pidió como **comportamiento del agente** (no leer ni escribir por su cuenta, no usar Python, hablar con contexto, registrar cada mensaje, no mezclar turnos) sigue sin un control que lo obligue, y se incumplió de forma repetida hasta el último día.

## Conteos (VERIFICADO con `scripts/extract.py`)

- Transcripts leídos: {n_files} archivos `.jsonl` en las dos carpetas `D--Sillicon-Saint-AQUAS-Projects-aquas-harness*`. {n_sessions} sesiones tienen al menos un mensaje; el resto no tiene mensajes humanos.
- Entradas extraídas: {n_rows}.
  - Mensajes reales del humano: **{n_human}**.
  - Sesiones automáticas de prueba (`claude -p`, una pregunta cada una): {n_probes} entradas en {n_probe_sessions} sesiones. No son mensajes del humano; se listan para no ocultar nada.
  - Comandos `/clear` y `/compact`: {n_slash}.
- Rango: {first} → {last} (UTC).
- Commits en `main`: 86, desde `e326bd3` (25-nov, anterior al primer transcript) hasta `624a712`.

## Cómo se hizo

1. `scripts/extract.py` (Python con `-I`) recorre los `.jsonl`, descarta subagentes (`isSidechain`), resultados de herramientas, recordatorios del sistema y envoltorios de comandos, y guarda en `history-raw.jsonl` cada mensaje con sus llamadas a herramientas y el último texto del agente antes del siguiente mensaje.
2. `scripts/rawcover.py` cruza cada mensaje con `product/work/turns/*/raw.json` (mismo inicio de texto y menos de 15 minutos de diferencia) → `raw-coverage.json`. Es aproximado: PROBABLE.
3. `scripts/toolstats.py` cuenta por mensaje las llamadas Bash con `python`, accesos directos a `backlog.json`, Read/Edit/Write, commits y push → `toolstats.json`.
4. «Qué está hecho hoy» se comprobó contra `gitlog.txt`, `product/work/backlog.json`, `product/work/backlog-archive.json`, los `feature.json`, `.claude/` y la salida de `go test ./tools/...`, `aquas compile -check` y `aquas docs check`.
5. Las columnas «qué pidió», «qué está hecho hoy» y «desviación» son anotación manual (`scripts/annotations.py`); la tabla la arma `scripts/render.py`.

Etiquetas: VERIFICADO = evidencia directa citada · PROBABLE = indicios · NO CONFIRMADO = sin prueba · NO HECHO = comprobado que no existe.

## Estado del repositorio al momento de la auditoría (VERIFICADO)

- `go test ./tools/...`: ok en los 8 paquetes.
- `aquas compile -check`: «sin cambios» en todos los archivos.
- `aquas docs check`: «50 páginas revisadas, 16 hallazgos», salida 1. Todos los hallazgos son «desactualizada… (sin commit: M …)», causados por el trabajo de la fila 105 que quedó sin commit.
- `aquas backlog next` devuelve la fila 130 (inbox, prioridad 1, `path` a `product/work/turns/20261129-213532/raw.json`).
- No existe un subcomando de solo lectura para listar el backlog (`aquas backlog list` responde «acción de backlog desconocida»); por eso el backlog se leyó del archivo, sin modificarlo.
- Hallazgo clave: las sesiones de los mensajes #1 a #91 (26 al 29-nov) arrancaron con `cwd` = `.aquas-governance`, no en la raíz (campo `cwd` de `history-raw.jsonl`). En esas sesiones el agente por defecto `human-gate` y las reglas compiladas en `.claude/` de la raíz no estaban activas. El humano afirmó no haber cambiado la carpeta (#86, #89); la carpeta ya era esa desde el primer mensaje del 26-nov, así que no la cambió un agente a mitad de sesión (VERIFICADO); quién la eligió al abrir la sesión: NO CONFIRMADO.
