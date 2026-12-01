#!/bin/sh
# QA T9: D6 en PreToolUse con aquas hook, raíz temporal bajo product/.tmp/
cd "D:/Sillicon Saint/AQUAS/Projects/aquas-harness" || exit 1
T=product/.tmp/qa-t9
R=$T/root
rm -rf $R
mkdir -p $R/.aquas-governance $R/product/work/needs $R/product/work/initiatives/u/features/f $R/product/work/turns/20261129-000000 $T/session/subagents
cp -r .aquas-governance/config $R/.aquas-governance/config
cp -r tools/internal/closing/testdata/turn $R/product/work/turns/20261129-000000/need1
cat > $R/product/work/initiatives/u/features/f/feature.json <<'E'
{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261129-000000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]},{"id":"S2","certification":true,"turn_path":"product/work/turns/20261128-153000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}
E
echo '{"turn_path":"product/work/turns/20261129-000000/turn.json"}' > $R/product/work/needs/1.json
go run ./tools/cmd/aquas backlog add -root $R -type slice -initiative u -feature f -slice S1 || exit 1
go run ./tools/cmd/aquas backlog start -root $R 1 || exit 1
W="$(pwd -W)"
line() { echo '{"message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"'"$1"'"}}]}}'; }
run() {
  line "$1" > $T/session.jsonl
  line "$2" > $T/session/subagents/agent-a1.jsonl
  echo '{"hook_event_name":"PreToolUse","agent_type":"orchestrator","agent_id":"a1","transcript_path":"'"$W/$T/session.jsonl"'","tool_name":"SubagentHandback","tool_input":{"message":"result en product/work/turns/20261129-000000/need1/result.json"}}' \
    | go run ./tools/cmd/aquas hook -root $R -harness claude-code -role orchestrator closing-check
  echo "exit=$?"
}
echo "--- push solo en subagente (main=git status, sub=git push)"; run "git status" "git push"
echo "--- push solo en sesion principal (main=git push, sub=git status)"; run "git push" "git status"
echo "--- sello:"; ls $R/product/work/turns/20261129-000000/need1 | grep closing-check || echo "sin sello"
