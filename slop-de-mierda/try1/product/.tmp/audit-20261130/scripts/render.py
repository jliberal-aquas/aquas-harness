"""Render history-report.md from history-raw.jsonl + annotations.py + tail.md.

Usage (from product/.tmp/audit-20261130): python -I scripts/render.py
"""
import collections
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
BASE = os.path.dirname(HERE)
sys.path.insert(0, HERE)
from annotations import A  # noqa: E402

rows = [json.loads(l) for l in open(os.path.join(BASE, "history-raw.jsonl"), encoding="utf-8")]
cov = json.load(open(os.path.join(BASE, "raw-coverage.json"), encoding="utf-8"))


def cell(s):
    return re.sub(r"\s+", " ", str(s)).replace("|", "\\|").strip()


def tools_summary(r):
    c = collections.Counter(t.split(":")[0] for t in r["tools"])
    c.pop("mcp__ccd_turn__update_plan", None)
    c.pop("mcp__ccd_turn__wrap_up", None)
    agents = collections.Counter()
    for t in r["tools"]:
        m = re.match(r"Agent: subagent_type=(\S+)", t)
        if m:
            agents[m.group(1)] += 1
        elif t.startswith("Agent:"):
            agents["(sin tipo)"] += 1
    py = sum(1 for t in r["tools"] if re.search(r"Bash: command=.*\bpython", t))
    parts = [f"{k.replace('mcp__Claude_Browser__', 'Browser.').replace('mcp__ccd_', 'ccd.')} {v}" for k, v in c.most_common() if k != "Agent"]
    if agents:
        parts.insert(0, "Agent[" + ", ".join(f"{k}×{v}" for k, v in agents.items()) + "]")
    if py:
        parts.append(f"(python en Bash: {py})")
    return ", ".join(parts) or "ninguna"


def first_sentence(t, limit=230):
    t = re.sub(r"\s+", " ", t).strip()
    t = t.replace("**", "")
    return (t[:limit] + "…") if len(t) > limit else (t or "—")


sessions = collections.OrderedDict()
for r in rows:
    sessions.setdefault(r["session"], []).append(r)
human = [r for r in rows if A.get(r["n"]) is not None and not A[r["n"]][0].startswith("Sesión automática") and not r["prompt"].startswith("[slash]")]
probes = [r for r in rows if A.get(r["n"]) and A[r["n"]][0].startswith("Sesión automática")]
slashes = [r for r in rows if r["prompt"].startswith("[slash]")]
missing = [n for n in range(1, len(rows) + 1) if n not in A]

out = []
w = out.append
w(open(os.path.join(HERE, "head.md"), encoding="utf-8").read().format(
    n_files=37, n_sessions=len(sessions), n_rows=len(rows), n_human=len(human),
    n_probes=len(probes), n_slash=len(slashes), first=rows[0]["ts"], last=rows[-1]["ts"],
    n_probe_sessions=len({r["session"] for r in probes}),
))
w("\n## Tabla prompt a prompt\n\n")
w("Columnas: # · fecha UTC · sesión · qué pidió · qué hizo el agente (herramientas del hilo principal, sin update_plan/wrap_up) · qué respondió (inicio literal de su último texto) · qué está hecho hoy · desviación · ¿registrado en raw.json?\n\n")
w("| # | Fecha UTC | Sesión | Qué pidió | Qué hizo el agente | Qué respondió | Qué está hecho hoy | Desviación | raw.json |\n")
w("|---|---|---|---|---|---|---|---|---|\n")
for r in rows:
    pidio, hecho, desv = A.get(r["n"], ("SIN ANOTAR: " + r["prompt"][:150], "NO CONFIRMADO", "—"))
    reg = cov.get(str(r["n"])) or "—"
    w(f"| {r['n']} | {r['ts'][:16].replace('T', ' ')} | {r['session'][:8]} | {cell(pidio)} | {cell(tools_summary(r))} | {cell(first_sentence(r['final_text']))} | {cell(hecho)} | {cell(desv)} | {cell(reg)} |\n")
w("\n")
w(open(os.path.join(HERE, "tail.md"), encoding="utf-8").read())
open(os.path.join(BASE, "history-report.md"), "w", encoding="utf-8").write("".join(out))
print("rows", len(rows), "human", len(human), "probes", len(probes), "slash", len(slashes), "unannotated", missing)
