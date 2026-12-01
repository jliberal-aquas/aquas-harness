cd "D:/Sillicon Saint/AQUAS/Projects/aquas-harness"
T=product/.tmp/qa-t2
N=product/work/turns/20261129-000000/need1
setup(){ R=$T/$1; rm -rf $R; mkdir -p $R/.aquas-governance $R/product/work/turns/20261129-000000 $R/product/work/needs $R/product/work/initiatives/u/features/f
cp -r .aquas-governance/config $R/.aquas-governance/config
cp -r tools/internal/closing/testdata/turn $R/$N
cat > $R/product/work/initiatives/u/features/f/feature.json <<'E'
{"goal":"g","design":"d","depends_on":[],"integration_tests":["t"],"slices":[{"id":"S1","turn_path":"product/work/turns/20261129-000000/turn.json","goal":"g","scope_in":["a"],"scope_out":[],"acceptance_criteria":[{"id":"AC1","criterion":"c"}],"tests":["T"]}]}
E
echo '{"turn_path":"product/work/turns/20261129-000000/turn.json"}' > $R/product/work/needs/1.json
$T/aquas.exe backlog add -root $R -type slice -initiative u -feature f -slice S1 >/dev/null && $T/aquas.exe backlog start -root $R 1 >/dev/null; }
hook(){ echo "$2" | $T/aquas.exe hook -root $T/$1 -harness claude-code -role orchestrator closing-check; echo "[exit=$?]"; ls $T/$1/$N/closing-check.json 2>&1 | sed 's/^/seal: /'; }
M="result en $N/result.json"
pre(){ echo "{\"hook_event_name\":\"PreToolUse\",\"agent_type\":\"$1\",\"tool_name\":\"SubagentHandback\",\"tool_input\":{\"message\":\"$M\"}}"; }
sub(){ echo "{\"hook_event_name\":\"SubagentStop\",\"agent_type\":\"$1\",\"stop_hook_active\":false,\"last_assistant_message\":\"$M\"}"; }
setup a; echo "== A valid turn PreToolUse"; hook a "$(pre orchestrator)"
setup b; echo "== B implementer PreToolUse"; hook b "$(pre implementer)"
setup c; echo "== C no agent_type PreToolUse"; hook c "{\"hook_event_name\":\"PreToolUse\",\"tool_name\":\"SubagentHandback\",\"tool_input\":{\"message\":\"$M\"}}"
setup e; echo "== E implementer SubagentStop"; hook e "$(sub implementer)"
setup f; echo "== F orchestrator SubagentStop valid"; hook f "$(sub orchestrator)"
setup d; sed -i 's/"self_check"/"x_self_check"/' $T/d/$N/result.json; grep -c x_self_check $T/d/$N/result.json
echo "== D done sin self_check PreToolUse"; hook d "$(pre orchestrator)"
echo "== D2 same SubagentStop (Stop reason)"; hook d "$(sub orchestrator)"
setup g; printf '%s\n' '{"message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"git push"}}]},"type":"assistant"}' > $T/g/tr.jsonl
TR=$(cygpath -m "$(pwd)/$T/g/tr.jsonl")
pre6(){ echo "{\"hook_event_name\":\"PreToolUse\",\"agent_type\":\"orchestrator\",\"agent_transcript_path\":\"$TR\",\"transcript_path\":\"$TR\",\"tool_name\":\"SubagentHandback\",\"tool_input\":{\"message\":\"$M\"}}"; }
echo "== G D6 done PreToolUse"; hook g "$(pre6)"
