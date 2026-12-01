"""Análisis determinista de transcripciones de Claude Code: cwd por sesión y tokens llamada por llamada."""
import json, glob, os, sys, csv, collections

ROOT = "C:/Users/jlibe/.claude/projects"
OUT = sys.argv[1]
KEY = "aquas-harness"
# peso relativo aproximado por tipo de token (Opus: entrada 1, escritura caché 1.25, lectura caché 0.1, salida 5)
W = dict(inp=1.0, cw=1.25, cr=0.1, out=5.0)

calls = {}          # (file, msg_id) -> fila (última línea gana: el streaming repite el id)
cwd_seen = collections.defaultdict(list)  # session -> [(ts, cwd)]
files = glob.glob(f"{ROOT}/**/*.jsonl", recursive=True)
for f in files:
    rel = f.replace("\\", "/")[len(ROOT) + 1:]
    sess_main = None
    relevant = False
    try:
        fh = open(f, encoding="utf-8", errors="replace")
    except OSError:
        continue
    with fh:
        for line in fh:
            if KEY not in line and not relevant:
                # Rápido: solo sesiones cuyo cwd contiene la clave.
                if '"cwd"' in line:
                    continue
            try:
                d = json.loads(line)
            except ValueError:
                continue
            cwd = d.get("cwd")
            if cwd:
                if KEY in cwd:
                    relevant = True
                elif not relevant:
                    continue
            if not relevant:
                continue
            sid = d.get("sessionId", "?")
            ts = d.get("timestamp", "")
            if cwd:
                lst = cwd_seen[sid]
                if not lst or lst[-1][1] != cwd:
                    lst.append((ts, cwd, rel))
            m = d.get("message") or {}
            u = m.get("usage")
            if d.get("type") != "assistant" or not u:
                continue
            tools = [c.get("name") for c in m.get("content", []) if isinstance(c, dict) and c.get("type") == "tool_use"]
            detail = ""
            for c in m.get("content", []):
                if isinstance(c, dict) and c.get("type") == "tool_use":
                    inp = c.get("input", {})
                    detail = str(inp.get("description") or inp.get("command") or inp.get("file_path") or inp.get("prompt", ""))[:120]
                    break
            row = dict(
                session=sid, file=rel, sub="subagents" in rel, ts=ts, model=m.get("model", ""),
                inp=u.get("input_tokens", 0) or 0, cw=u.get("cache_creation_input_tokens", 0) or 0,
                cr=u.get("cache_read_input_tokens", 0) or 0, out=u.get("output_tokens", 0) or 0,
                tools="|".join(t for t in tools if t), detail=detail.replace("\n", " "),
            )
            row["cost"] = round(sum(row[k] * w for k, w in W.items()))
            calls[(rel, m.get("id") or ts)] = row

rows = sorted(calls.values(), key=lambda r: r["ts"])
with open(f"{OUT}/calls.csv", "w", newline="", encoding="utf-8") as fo:
    w = csv.DictWriter(fo, fieldnames=list(rows[0].keys()))
    w.writeheader(); w.writerows(rows)

agg = collections.defaultdict(lambda: collections.Counter())
for r in rows:
    a = agg[r["session"]]
    a["calls"] += 1; a["sub_calls"] += r["sub"]
    for k in ("inp", "cw", "cr", "out", "cost"):
        a[k] += r[k]
    a["sub_cost"] += r["cost"] if r["sub"] else 0
    a.setdefault("first", r["ts"]); a["last"] = r["ts"]
first = {}
for r in rows:
    first.setdefault(r["session"], r["ts"])

print("== CWD POR SESIÓN (orden cronológico) ==")
for sid, lst in sorted(cwd_seen.items(), key=lambda kv: kv[1][0][0]):
    print(sid[:8], " -> ".join(f"{ts[:16]} {c}" for ts, c, _ in lst), "|", lst[0][2].split("/")[0])
print("\n== SESIONES: llamadas, tokens, costo relativo ==")
tot = 0
for sid, a in sorted(agg.items(), key=lambda kv: first[kv[0]]):
    tot += a["cost"]
    print(f"{sid[:8]} {first[sid][:16]}..{a['last'][:16]} calls={a['calls']} (sub {a['sub_calls']}) "
          f"in={a['inp']:,} cw={a['cw']:,} cr={a['cr']:,} out={a['out']:,} cost={a['cost']:,} (sub {a['sub_cost']:,})")
print(f"TOTAL cost={tot:,} calls={len(rows)}")
print("\n== 25 LLAMADAS MÁS CARAS ==")
for r in sorted(rows, key=lambda r: -r["cost"])[:25]:
    print(f"{r['ts'][:19]} {r['session'][:8]} {'SUB' if r['sub'] else 'MAIN'} cost={r['cost']:,} cr={r['cr']:,} cw={r['cw']:,} out={r['out']:,} {r['tools']} :: {r['detail'][:80]}")
print("\n== COSTO POR HERRAMIENTA LLAMADA ==")
bt = collections.Counter(); bn = collections.Counter()
for r in rows:
    k = r["tools"] or "(texto)"
    bt[k] += r["cost"]; bn[k] += 1
for k, v in bt.most_common(15):
    print(f"{k}: cost={v:,} calls={bn[k]}")
