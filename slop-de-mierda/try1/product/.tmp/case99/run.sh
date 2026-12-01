#!/bin/bash
# Caso conductor sobre una raíz temporal. Salida: out.txt
BIN="$(pwd)/aquas.exe"
REPO="D:/Sillicon Saint/AQUAS/Projects/aquas-harness"
rm -rf root out.txt; mkdir root; cd root
mkdir -p .aquas-governance/config product/work/needs product/work/initiatives/users/features
cp -r "$REPO/.aquas-governance/config/contracts" .aquas-governance/config/contracts
FD=product/work/initiatives/users/features
feat() { # nombre depends cert-final
  mkdir -p $FD/$1
  cat > $FD/$1/feature.json <<J
{"goal":"g","design":"d","depends_on":[$2],"integration_tests":["t"],"slices":[
{"id":"S1","turn_path":"product/work/turns/20261129-000000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},
{"id":"S2","turn_path":"product/work/turns/20261129-000000/turn.json","goal":"Certificar la feature $1","scope_in":["$FD/$1/feature.json"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"t"}],"tests":["t"],"certification":true}]}
J
}
feat users-read ""
feat users-write '"users-read"'
mkdir -p $FD/users-broken
echo '{"goal":"g","design":"d","depends_on":[],"slices":[]}' > $FD/users-broken/feature.json
seal() { # id
  D=product/work/turns/20261129-000000/need$1
  mkdir -p $D
  echo '{"turn_path":"product/work/turns/20261129-000000/turn.json"}' > product/work/needs/$1.json
  echo "{\"task_id\":\"T$1\"}" > $D/result.json
  echo "{\"result_sha256\":\"$(sha256sum $D/result.json | cut -d' ' -f1)\"}" > $D/closing-check.json
}
q() { # comando visible
  echo "> aquas $*" >> ../out.txt
  "$BIN" "$@" >> ../out.txt 2>&1; c=$?
  echo "código de salida: $c" >> ../out.txt; echo >> ../out.txt
}
echo "=== TANDA 1" >> ../out.txt
q backlog add -type slice -initiative users -feature users-write -slice S1
q backlog add -type slice -initiative users -feature users-write -slice S2
q backlog add -type slice -initiative users -feature users-read -slice S1
q backlog add -type slice -initiative users -feature users-read -slice S2
q backlog add -type slice -initiative users -feature users-broken -slice S1
q backlog add -type certification -initiative users -feature users-read
q backlog add -type inbox
q backlog add -type bug -initiative users -feature users-read -slice S1
q backlog next
q backlog start 1
q backlog start 3
q backlog start 1
q backlog pause 3
q backlog next
q backlog start 3
seal 3
q backlog done 3
q backlog next
echo "> cat product/work/backlog.json" >> ../out.txt; cat product/work/backlog.json >> ../out.txt; echo >> ../out.txt
echo "> cat product/work/backlog-archive.json" >> ../out.txt; cat product/work/backlog-archive.json >> ../out.txt; echo >> ../out.txt
echo "=== TANDA 2" >> ../out.txt
q backlog start 4
seal 4
q backlog done 4
q backlog next
q backlog start 1
seal 1
q backlog done 1
q backlog next
q backlog start 2
seal 2
q backlog done 2
q backlog add -type bug -initiative users -feature users-read -slice S1 -turn 20261129-100100
q backlog next
q backlog start 5
q backlog pause 5
# el human-gate agrega un slice nuevo de certificación a users-read y su fila detrás del bug
python - <<'P'
import json
p="product/work/initiatives/users/features/users-read/feature.json"
f=json.load(open(p))
s=dict(f["slices"][1]); s["id"]="S3"
f["slices"].append(s); json.dump(f,open(p,"w"))
P
q backlog add -type slice -initiative users -feature users-read -slice S3
seal 5
q backlog done 5
q backlog add -type bug -initiative users -feature users-read -slice S1 -turn 20261129-100200
q backlog cancel 7
q backlog next
echo "> cat product/work/backlog.json" >> ../out.txt; cat product/work/backlog.json >> ../out.txt; echo >> ../out.txt
echo "> cat product/work/backlog-archive.json" >> ../out.txt; cat product/work/backlog-archive.json >> ../out.txt; echo >> ../out.txt
