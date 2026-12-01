import json
feat_path = "product/work/initiatives/closing-check/features/closing-check/feature.json"
feat = json.load(open(feat_path, encoding="utf-8"))

old = "D6: el transcript no muestra lectura de raw.json,"
assert old in feat["design"]
feat["design"] = feat["design"].replace(old, "D6: el transcript no muestra lectura ni escritura de raw.json (regla exacta en CORRECCIÓN D6),")

feat["design"] += """

CORRECCIÓN D6 (bug fila 123, turno 20261130-133301). D6 contaba como acceso a raw.json todo comando cuyo texto lo nombraba (strings.Contains en tools/internal/closing/transcript.go:24), y obligó al orchestrator del need 100 a devolver failed por un texto de evidencia. Regla nueva, toda en transcript.go, sin dependencias nuevas:
1. Llamadas con Path (Read, Write, Edit y las demás que lo traen): acceso si el último elemento de Path, tras el último / o \, es raw.json, sin distinguir mayúsculas.
2. Bash (Command): fileTokens(cmd) parte el comando en trozos. Separan siempre: las comillas ' y \", el acento grave, ( ) < > | ; & = y el salto de línea. El espacio y el tabulador separan solo fuera de comillas; el estado de comillas sigue a bash (' y \" abren y cierran, sin escapes). Un trozo, sin espacios a los lados, es una ruta si no tiene espacios dentro o si empieza por /, ~/, ./, ../ o una unidad (C:/ o C:\). D6 cuenta acceso si alguna ruta tiene raw.json como último elemento, sin distinguir mayúsculas. Ejemplos que pasan (mención): echo 'raw.json tiene 2 mensajes' > x.txt; un heredoc de JSON con \"path product/work/turns/20261130-100000/raw.json) y ...\"; echo \"no leí raw.json\". Ejemplos que bloquean: cat x/raw.json, type x\raw.json, Get-Content x/raw.json, python -c \"open('x/raw.json')\", > x/raw.json, < x/raw.json, cat \"D:/Sillicon Saint/.../raw.json\" y python - <<'EOF' con open('x/raw.json'). Los cuerpos de heredoc no se quitan: así un script en heredoc que abre raw.json sigue bloqueando, y el JSON de un heredoc ya trae sus textos entre comillas.
3. Falsos negativos (D6 no los ve): nombre armado o indirecto ($f, raw*, r?w.json, {raw,turn}.json, 'raw'+'.json', base64); un script guardado en archivo que lo abre (python s.py); xargs o find -exec sobre una lista que lo incluye sin nombrarlo; Grep o Glob sobre una carpeta de turno, que leen raw.json sin nombrarlo en Path (ya pasaba antes); una ruta entre comillas con espacios que no empieza por /, ~/, ./, ../ ni unidad (\"mi carpeta/raw.json\").
4. Falsos positivos que siguen bloqueando: nombrar raw.json como trozo suelto aunque no se abra (ls, test -f, find -name raw.json, git add, echo raw.json, {\"x\":\"raw.json\"}), una ruta sin espacios entre separadores dentro de un texto (\"(product/x/raw.json)\") y prosa sin comillas en un heredoc que nombra una ruta a raw.json. Write no tiene ese problema: D6 no lee su contenido.
5. El chequeo de secretos (secretRef, transcript.go:26) tiene el mismo problema: su regex acepta como borde un espacio aunque esté dentro de comillas, así que echo 'no toqué .env' o \"sin credentials del sistema\" bloquean. Esta corrección no lo cambia (pregunta Q1 del turno 20261130-133301)."""

s1 = feat["slices"][0]
assert s1["id"] == "S1"
ac3 = s1["acceptance_criteria"][2]
assert ac3["id"] == "AC3"
old3 = "y transcript con raw.json, secreto,"
assert old3 in ac3["criterion"]
ac3["criterion"] = ac3["criterion"].replace(old3, "y transcript con lectura o escritura de raw.json (Read, Write o Edit sobre esa ruta, o un comando que la nombra como ruta; una mención dentro de un texto entre comillas no bloquea), secreto,")
s1["tests"].insert(5, "TestD6RawJSONAccessVsMention (tools/internal/closing/closing_test.go): menciones de raw.json en textos que pasan y lecturas o escrituras reales que bloquean")

result = {
  "turn_path": "product/work/turns/20261130-133301/turn.json",
  "task_id": "T1",
  "role": "architect",
  "status": "done",
  "proposal": feat,
  "evidence": [
    {"criterion_id": "AC1", "command": "cat -n tools/internal/closing/transcript.go",
     "output": "Línea 24: case strings.Contains(c.Path, \"raw.json\") || strings.Contains(c.Command, \"raw.json\"). Línea 26: secretRef.MatchString(c.Path) || secretRef.MatchString(c.Command); secretRef (línea 13) usa como borde (^|[\s/\\\\\"'=]) antes y ($|[\s\"']) después, sin saber si el espacio está dentro de comillas: mismo problema que D6 (por lectura del regex; no se ejecutó una prueba)."},
    {"criterion_id": "AC1", "command": "grep -n \"D6\" tools/internal/closing/closing_test.go",
     "output": "160: {\"D6 raw.json\", nil, []Call{{Tool: \"Read\", Path: \"product/work/turns/20261129-000000/raw.json\"}}, \"D6\"}; no hay ningún caso de Bash que mencione raw.json en un texto: la prueba nueva TestD6RawJSONAccessVsMention cubre ese hueco."},
    {"criterion_id": "AC1", "command": "grep -o '.{80}raw\.json.{60}' product/work/turns/20261129-213532/need100/*.json",
     "output": "result-T4.json: «path product/work/turns/20261130-100000/raw.json) y» y «válido .../raw.json (raw)»; result-T1.json: «...\\turns\\20261130-100000\\raw.json: El sistema no puede encontrar la ruta». Con la regla nueva los tres son trozos con espacios que no empiezan por raíz de ruta: pasan como mención."},
    {"criterion_id": "AC1", "command": "grep -n \"FilePath\|Path\|Command\" tools/internal/adapter/claudecode.go",
     "output": "109-116: Path = file_path, si no notebook_path, si no path; Command = command. Por eso Grep o Glob sobre una carpeta de turno no traen raw.json en Path: falso negativo nombrado en el diseño."}
  ],
  "questions": [
    {"id": "Q1",
     "question": "¿La misma corrección se aplica también al chequeo de secretos de D6?",
     "context": "secretRef (tools/internal/closing/transcript.go:26) bloquea igual cuando un texto entre comillas solo menciona .env, credentials, id_rsa o un .pem o .key, por ejemplo echo 'no toqué .env'. El pedido aprobado cubre solo raw.json.",
     "why": "Si no se corrige, el próximo texto de evidencia que diga «no leí .env» repite el falso fallo del need 100.",
     "options": ["Sí: secretRef se aplica a cada ruta de fileTokens; suma un criterio y dos casos de prueba al mismo bug", "No: queda como está y se abre un bug aparte si vuelve a pasar"],
     "recommendation": "Sí: usa la misma función fileTokens ya incluida en esta corrección, así D6 tiene una sola regla de qué es una ruta y no dos."}
  ]
}
open("product/work/turns/20261130-133301/result-architect.json", "w", encoding="utf-8").write(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
