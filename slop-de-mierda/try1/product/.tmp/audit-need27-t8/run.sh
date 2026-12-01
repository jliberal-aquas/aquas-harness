#!/bin/sh
# Auditoría T8: ejercita el binario sobre una raíz desechable. No toca el backlog real.
R=product/.tmp/audit-need27-t8
cp -r .aquas-governance/config/contracts $R/root/.aquas-governance/config/
cp -r product/work/initiatives $R/root/product/work/
cat > $R/root/product/work/backlog.json <<'EOF'
[
  {"id":1,"type":"slice","initiative":"work-record","feature":"work-record","slice":"S1","turn":"","status":"pending"},
  {"id":2,"type":"slice","initiative":"efficiency","feature":"efficiency","slice":"S2","turn":"","status":"paused"},
  {"id":3,"type":"certification","initiative":"closing-check","feature":"closing-check","slice":"","turn":"","status":"paused"},
  {"id":4,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261129-203439","status":"pending"},
  {"id":5,"type":"bug","initiative":"efficiency","feature":"efficiency","slice":"S3","turn":"20261129-225903","status":"pending"}
]
EOF
echo '[]' > $R/root/product/work/backlog-archive.json
r="-root $R/root"
x() {
  echo "> backlog $*"
  $R/aquas.exe backlog "$@" > $R/out.txt 2>&1
  rc=$?
  tr -d '\r\n' < $R/out.txt | cut -c1-430
  echo " rc=$rc"
}
$R/aquas.exe validate backlog $R/root/product/work/backlog.json
x next $r; x start $r 4; x start $r 5; x pause $r 5; x cancel $r 5
x next $r; x start $r 4; x pause $r 4; x cancel $r 4
x next $r; x start $r 3; x pause $r 3; x next $r; x start $r 3; x cancel $r 3
x next $r; x start $r 1; x start $r 2; x pause $r 2; x pause $r -reason foo 2
x add $r -type inbox
x add $r -type inbox -turn 20261129-100300
x add $r -type certification -initiative efficiency -feature efficiency
x add $r -type bug -initiative efficiency -feature efficiency -slice S3
x add $r -type bug -initiative efficiency -feature efficiency -slice S3 -turn 20261129-225903
x add $r -type slice -initiative efficiency -feature efficiency -slice S4
x add $r -type slice -initiative efficiency -feature efficiency -slice S5 -priority 1
echo "--- backlog.json"; cat $R/root/product/work/backlog.json
echo "--- backlog-archive.json"; cat $R/root/product/work/backlog-archive.json
printf '[\n  {"id":1,"type":"inbox","initiative":"","feature":"","slice":"","turn":"20261129-203439","status":"paused"}\n]\n' > $R/bad-inbox.json
printf '[\n  {"id":1,"type":"bug","initiative":"efficiency","feature":"efficiency","slice":"S3","turn":"20261129-203439","status":"paused"}\n]\n' > $R/bad-bug.json
$R/aquas.exe validate backlog $R/bad-inbox.json > $R/out.txt 2>&1; echo "bad-inbox rc=$?"; tail -2 $R/out.txt
$R/aquas.exe validate backlog $R/bad-bug.json > $R/out.txt 2>&1; echo "bad-bug rc=$?"; tail -2 $R/out.txt
