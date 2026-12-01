import json
red=open('product/.tmp/t1-red.txt',encoding='utf-8',errors='replace').read()[:1500]
ev=lambda c,cmd,out:{"criterion_id":c,"command":cmd,"output":out}
r={"turn_path":"product/work/turns/20261129-171630/turn.json","role":"implementer","status":"done","task_id":"T1",
"artifacts":["tools/internal/canon/skills.go","tools/internal/canon/skills_test.go","tools/internal/canon/compile.go","tools/internal/canon/compile_test.go","tools/internal/canon/agents_test.go",".aquas-governance/skills/atlas.json",".aquas-governance/skills/human-communication/SKILL.md",".product-governance/skills/human-communication/SKILL.md",".aquas-governance/agents/atlas.json",".aquas-governance/skills/*/SKILL.md (cabecera migrada al atlas)","docs/canon-compilation/README.md","docs/canon-compilation/compile-files.md","docs/canon-compilation/driving-case.md","docs/request-cycle/README.md"],
"evidence":[
ev("AC1","go test ./tools/internal/canon (ROJO, antes del código)",red),
ev("AC1","go test ./tools/internal/canon (VERDE, tras skills.go)","ok  \taquas-tools/tools/internal/canon\t1.061s"),
ev("AC1","sed de cabecera de .claude/agents/<rol>.md tras aquas compile","orchestrator tools: Agent, Bash, Read, Write, Edit, Glob, Grep | architect: Bash, Read, Write, Glob, Grep, WebFetch | implementer: Bash, Read, Write, Edit, Glob, Grep, WebFetch | qa, reviewer, auditor: Bash, Read, Write, Glob, Grep | reader: Read, Grep, Glob | human-gate: sin línea tools"),
ev("AC2","ls .claude/rules .claude/skills/human-communication; head de human-gate.md; diff contra git show HEAD:.claude/rules/human-communication/rules.md","rules: architecture-directives config-directives governance-directives insights (sin human-communication); skills/human-communication: SKILL.md; human-gate.md skills: grill-with-docs, human-gate, human-communication. diff (sin CR): único cambio = cabecera YAML name/description + comentario Generado con rutas nuevas; el cuerpo es idéntico."),
ev("AC3","WebFetch https://code.claude.com/docs/en/sub-agents (primeros 100000 de 114205 caracteres)","tools: «Inherits every tool available to subagents if omitted»; nombres de ejemplo Read, Grep, Glob, Bash, Edit, Write, Agent. skills: «Use the skills field to inject skill content into a subagent's context at startup» y «The full skill content is injected». La página NO dice si skills se carga cuando el agente corre como sesión principal (--agent o campo agent de settings.json); sí lo dice de mcpServers y hooks. No se afirma ni se inventa arreglo. Sondeo por rol y AC4: fuera de T1."),
ev("AC5","go vet ./tools/...","sin salida"),
ev("AC5","go test ./tools/...","ok en cmd/aquas, adapter, backlog, canon, closing, contract, docs"),
ev("AC5","go run ./tools/cmd/aquas compile -check","sin archivos desactualizados; exit 0"),
ev("AC5","go run ./tools/cmd/aquas docs check","47 páginas, 36 hallazgos, todos «desactualizada: las fuentes cambiaron después de <hash> (sin commit: ...)»; el resto (skills.go sin página, mención Atlas, human-communication sin sources) se corrigió. Se resuelven solo al commitear y re-sellar verified; exit 1 hasta entonces."),
],
"findings":[]}
json.dump(r,open('product/work/turns/20261129-171630/need9/result-T1.json','w',encoding='utf-8',newline='\n'),ensure_ascii=False,indent=2)
