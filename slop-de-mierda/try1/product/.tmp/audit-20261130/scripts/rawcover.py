"""Match each human prompt (history-raw.jsonl) to a raw.json message with same text prefix and timestamp within 15 min."""
import glob, json, os, re, sys
from datetime import datetime
base = sys.argv[1]
def norm(s): return re.sub(r"\s+", " ", re.sub(r"</?pasted_content[^>]*>", "", s)).strip()
def ts(s): return datetime.fromisoformat(s.replace("Z", "+00:00"))
raw = []
for f in glob.glob("product/work/turns/*/raw.json"):
    d = json.load(open(f, encoding="utf-8"))
    for m in d.get("messages", []):
        raw.append((norm(m.get("text", "")), m.get("at"), os.path.basename(os.path.dirname(f))))
print("raw messages:", len(raw))
out = {}
for l in open(os.path.join(base, "history-raw.jsonl"), encoding="utf-8"):
    r = json.loads(l)
    p = norm(r["prompt"])
    hit = None
    for k, at, t in raw:
        if not at: continue
        close = abs((ts(at) - ts(r["ts"])).total_seconds()) < 900
        same = k[:50] == p[:50] or (len(p) > 30 and p[:40] in k)
        if close and same:
            hit = t; break
    out[r["n"]] = hit
json.dump(out, open(os.path.join(base, "raw-coverage.json"), "w"), indent=0)
c = [n for n, v in out.items() if v]
print("covered:", len(c), "of", len(out))
print(c)
