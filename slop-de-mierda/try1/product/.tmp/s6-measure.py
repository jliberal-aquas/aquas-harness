import json,sys
p=sys.argv[1]
for l in open(p,encoding="utf8"):
    d=json.loads(l)
    if d["type"]=="api-request-shape":
        s=d["shape"]
        print("shape keys",list(s.keys()) if isinstance(s,dict) else type(s))
        t=s.get("tools") if isinstance(s,dict) else None
        if t is not None:
            print("n tools",len(t))
            tot=0
            for x in t:
                b=len(json.dumps(x,ensure_ascii=False,separators=(",",":")).encode("utf8"))
                tot+=b
                print(" ",(x.get("name") if isinstance(x,dict) else str(x)[:60]),b)
            print("tools bytes",tot)
    if d["type"]=="assistant":
        u=d["message"]["usage"]
        print("usage",u["input_tokens"],u["cache_creation_input_tokens"],u["cache_read_input_tokens"], "sum",u["input_tokens"]+u["cache_creation_input_tokens"]+u["cache_read_input_tokens"], d["message"]["id"])
