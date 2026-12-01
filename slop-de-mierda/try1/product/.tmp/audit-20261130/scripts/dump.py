import json,sys,collections
a,b=int(sys.argv[1]),int(sys.argv[2])
for l in open(sys.argv[3],encoding='utf-8'):
    r=json.loads(l)
    if not a<=r['n']<=b: continue
    tc=collections.Counter(t.split(':')[0] for t in r['tools'])
    ag=[t for t in r['tools'] if t.startswith(('Agent','Skill','SendMessage'))]
    print(f"### #{r['n']} {r['ts'][:16]} s={r['session'][:8]} src={r['promptSource']}")
    print("PROMPT:",r['prompt'][:int(sys.argv[4])])
    print("TOOLS:",dict(tc))
    for x in ag[:8]: print("  ",x[:220])
    ft=r['final_text'].replace('\n',' ')
    print("FINAL:",ft[:int(sys.argv[5])])
    print()
