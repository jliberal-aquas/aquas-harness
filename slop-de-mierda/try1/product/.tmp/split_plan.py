import json, sys, os
p = sys.argv[1]
d = json.load(open(p, encoding="utf-8"))
base = os.path.dirname(p)
for t in d["tasks"]:
    with open(os.path.join(base, "task-%s.json" % t["id"]), "w", encoding="utf-8") as f:
        json.dump(t, f, ensure_ascii=False, indent=2)
print("ok", len(d["tasks"]))
