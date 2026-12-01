#!/bin/bash
# uso: runfile.sh archivo-de-casos  (role|tool|json por linea)
cd "D:/Sillicon Saint/AQUAS/Projects/aquas-harness"
while IFS='|' read -r role tool input; do
  [ -z "$role" ] && continue
  printf '{"hook_event_name":"PreToolUse","agent_type":"%s","tool_name":"%s","tool_input":%s}' "$role" "$tool" "$input" | product/.tmp/qa137/aquas.exe hook -root . -harness claude-code guard | grep -q deny && r=DENY || r=ALLOW
  echo "$r  $role $tool $input"
done < "$1"
