R=product/.tmp/deterministic-gate-case
A="go run ./tools/cmd/aquas"
E1='{"message":"Quiero listar usuarios por rol","turn":{"turn_id":"20261130-100000","status":"refining","classification":[{"kind":"need","summary":"listar usuarios por rol"}],"refinement":[],"response":"Quedó en el inbox."}}'
E2='{"message":"El rol admin","turn":{"turn_id":"20261130-100000","status":"refining","classification":[{"kind":"need","summary":"listar usuarios por rol"}],"refinement":[{"id":"Q1","question":"¿Qué rol?","context":"c","why":"w","recommendation":"admin"}],"response":"Quedó en el inbox."}}'
E3='{"message":"Falló el slice","turn":{"turn_id":"20261130-110000","status":"refining","classification":[{"kind":"error","summary":"falla en S1"}],"refinement":[],"error_evidence":{"expected":"lista","observed":"vacío","reproduce":"go test"},"response":"Anotado."}}'
echo "> aquas backlog add -type slice ... y aquas backlog start 1"; $A backlog add -root $R -type slice -initiative users -feature users-read -slice S1; $A backlog start -root $R 1
echo; echo "> aquas turn (necesidad nueva con la fila 1 en curso)"; echo "$E1" | $A turn -root $R; echo "código de salida: $?"
echo; echo "> aquas turn (refinement mientras la fila 1 sigue en curso)"; echo "$E2" | $A turn -root $R; echo "código de salida: $?"
echo; echo "> aquas turn -to-current (error del slice en curso)"; echo "$E3" | $A turn -root $R -to-current; echo "código de salida: $?"
echo; echo "> aquas backlog pause 1, y aquas turn con el refinement"; $A backlog pause -root $R 1; echo "$E2" | $A turn -root $R; echo "código de salida: $?"
echo; echo "> aquas turn (sobre inválido)"; echo '{"message":"x","turn":{"turn_id":"mal"}}' | $A turn -root $R; echo "código de salida: $?"
echo; echo "> raw.json del turno 20261130-100000"; cat $R/product/work/turns/20261130-100000/raw.json
