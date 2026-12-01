"""Per human prompt: count main-thread tool calls by category (python, backlog.json direct access, Read/Edit/Write, aquas, git commit/push)."""
import json, sys, re
rows = [json.loads(l) for l in open(sys.argv[1], encoding="utf-8")]
cats = {
    "python": re.compile(r"Bash: command=.*\bpython"),
    "backlog_json_direct": re.compile(r"Bash: command=.*backlog(-archive)?\.json"),
    "aquas": re.compile(r"Bash: command=.*(aquas(\.exe)? |cmd/aquas)"),
    "git_commit": re.compile(r"Bash: command=.*git commit"),
    "git_push": re.compile(r"Bash: command=.*git push"),
    "rm": re.compile(r"Bash: command=.*\brm |find .* -delete"),
}
out = []
for r in rows:
    c = {k: sum(1 for t in r["tools"] if p.search(t)) for k, p in cats.items()}
    c["Read"] = sum(1 for t in r["tools"] if t.startswith("Read:"))
    c["Edit/Write"] = sum(1 for t in r["tools"] if t.startswith(("Edit:", "Write:")))
    c["Bash"] = sum(1 for t in r["tools"] if t.startswith("Bash:"))
    c["Agent"] = sum(1 for t in r["tools"] if t.startswith("Agent:"))
    c["total"] = len(r["tools"])
    c["n"] = r["n"]; c["session"] = r["session"][:8]; c["ts"] = r["ts"]
    out.append(c)
json.dump(out, open(sys.argv[2], "w"), indent=0)
tot = {}
for c in out:
    for k, v in c.items():
        if isinstance(v, int) and k != "n": tot[k] = tot.get(k, 0) + v
print("totals", tot)
after = [c for c in out if c["ts"] >= "2026-11-29T22:45"]
ta = {}
for c in after:
    for k, v in c.items():
        if isinstance(v, int) and k != "n": ta[k] = ta.get(k, 0) + v
print("after human-gate tool restriction (>=2026-11-29T22:45Z)", ta)
print("python by prompt:", [(c["n"], c["python"]) for c in out if c["python"]])
print("backlog.json direct by prompt:", [(c["n"], c["backlog_json_direct"]) for c in out if c["backlog_json_direct"]])
print("Read/EditWrite after restriction:", [(c["n"], c["Read"], c["Edit/Write"]) for c in after if c["Read"] or c["Edit/Write"]])
print("git push:", [c["n"] for c in out if c["git_push"]])
