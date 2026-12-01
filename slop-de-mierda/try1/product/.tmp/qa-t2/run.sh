#!/bin/bash
# QA T2: compile en un root temporal con espacios y corre el comando compilado como bash.
set -u
S="D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/qa t2 sp"
cd "$S" || exit 9
sed -i "s#\"root\": \".*\"#\"root\": \"$S\"#; s#\"product\": \".*\"#\"product\": \"$S/product\"#" .aquas-governance/config/settings.json
AQ="D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/qa-t2/aq.exe"
"$AQ" compile -root "$S"; echo "compile_exit=$?"
"$AQ" compile -check -root "$S" >/dev/null; echo "check_exit=$?"
ls -la tools/bin
node -e 'const s=JSON.parse(require("fs").readFileSync(".claude/settings.json","utf8"));console.log(JSON.stringify(s.hooks.PreToolUse,null,1))'
