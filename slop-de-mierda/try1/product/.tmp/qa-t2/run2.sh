#!/bin/bash
S="D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/qa t2 sp"
Q="D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/qa-t2"
cd "$S" || exit 9
CMD=$(node -e 'const s=JSON.parse(require("fs").readFileSync(".claude/settings.json","utf8"));process.stdout.write(s.hooks.PreToolUse[0].hooks[0].command)')
echo "CMD=$CMD"
echo "--- cat backlog (human-gate)"
bash -c "$CMD" < "$Q/in1.json"; echo "exit=$?"
echo "--- backlog next (human-gate)"
bash -c "$CMD" < "$Q/in2.json" | wc -c; echo "exit=${PIPESTATUS[0]}"
echo "--- stdin basura"
echo "no json" | bash -c "$CMD"; echo "exit=$?"
echo "--- AC2: rompo main.go y compilo"
md5sum tools/bin/aquas.exe
cp tools/cmd/aquas/main.go "$Q/main.go.bak"
printf '\nfunc broken( {\n' >> tools/cmd/aquas/main.go
"$Q/aq.exe" compile -root "$S" >/dev/null 2>"$Q/err2.txt"; echo "compile_exit=$?"
tail -3 "$Q/err2.txt"
md5sum tools/bin/aquas.exe
ls tools/bin
echo "--- tras fallo, binario viejo sigue negando"
bash -c "$CMD" < "$Q/in1.json" | head -c 200; echo
cp "$Q/main.go.bak" tools/cmd/aquas/main.go
