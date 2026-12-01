import json,subprocess
def run(c):
    r=subprocess.run(['bash','-c',c],capture_output=True,text=True,encoding="utf-8",cwd="D:/Sillicon Saint/AQUAS/Projects/aquas-harness")
    return (r.stdout+r.stderr).strip()
red=open("product/.tmp/red.txt",encoding="utf-8").read().strip()
g1=run("cd tools && go test ./internal/contract -run RequiresTurnPath -v 2>&1")
vet=run("go vet ./tools/... && echo vet-ok")
t=run("cd tools && go test ./... 2>&1")
cc=run("go run ./tools/cmd/aquas compile -check 2>&1 | grep -vc 'sin cambios'; true")
grep=run("grep -c turn_path .claude/agents/implementer.md .claude/agents/qa.md .claude/aquas/contracts/task.schema.json")
req=run("grep -h '\"required\": [\"turn_path\"' .claude/aquas/contracts/task.schema.json .claude/aquas/contracts/result.schema.json")
dc=run("go run ./tools/cmd/aquas docs check 2>&1 | tail -3")
ev=[
{"criterion_id":"AC1","command":"cd tools && go test ./internal/contract -run RequiresTurnPath (antes del cambio en los schemas)","output":red},
{"criterion_id":"AC1","command":"cd tools && go test ./internal/contract -run RequiresTurnPath -v","output":g1},
{"criterion_id":"AC2","command":"go vet ./tools/... && cd tools && go test ./...","output":vet+"\n"+t},
{"criterion_id":"AC2","command":"aquas compile -check | grep -vc 'sin cambios'; grep required .claude/aquas/contracts/{task,result}.schema.json","output":"lineas distintas de 'sin cambios': "+cc+"\n"+req+"\n"+grep},
{"criterion_id":"AC2","command":"go run ./tools/cmd/aquas docs check | tail -3","output":dc+"\n(solo hallazgos de vigencia por fuentes sin commit; se resuelven con el commit de docs. docs/contract-validation/README.md no nombra turn_path ni los campos, sin cambio de contenido)"}]
r={"turn_path":"product/work/turns/20261129-171630/turn.json","role":"implementer","status":"done","task_id":"T1","evidence":ev,"artifacts":[".aquas-governance/config/contracts/task.schema.json",".aquas-governance/config/contracts/result.schema.json","tools/internal/contract/validate_test.go","tools/cmd/aquas/main_test.go","tools/internal/closing/closing_test.go","tools/internal/closing/testdata/turn/","(generados por aquas compile) .claude/agents/*.md, .claude/aquas/contracts/task.schema.json, result.schema.json"]}
json.dump(r,open("product/work/turns/20261129-171630/need7/result-T1.json","w",encoding="utf-8"),ensure_ascii=False,indent=2)
