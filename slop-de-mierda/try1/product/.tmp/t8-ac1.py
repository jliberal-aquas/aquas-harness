import json,re,sys
rank={'bug':0,'inbox':1,'certification':2,'slice':3}
old=json.load(open('product/.tmp/t8-old-backlog.json',encoding='utf-8'))
olda=json.load(open('product/.tmp/t8-old-archive.json',encoding='utf-8'))
def conv(r):
    t=''
    if r['type'] in('inbox','bug'):
        for p in r.get('paths',[]):
            m=re.match(r'product/work/turns/([^/]+)/turn.json',p)
            if m:t=m.group(1)
    st=r['status']
    if r['type'] in('inbox','bug') and st=='paused': st='pending'
    return {'id':r['id'],'type':r['type'],'initiative':r.get('initiative',''),'feature':r.get('feature',''),'slice':r.get('slice',''),'turn':t,'status':st}
exp=[conv(r) for r in sorted(old,key=lambda r:(rank[r['type']],r['priority'],r['created_at'],r['id']))]
expa=[conv(r) for r in olda]
for name,e in(('product/work/backlog.json',exp),('product/work/backlog-archive.json',expa)):
    raw=open(name,encoding='utf-8').read()
    new=json.loads(raw)
    lines=[l for l in raw.splitlines() if l.strip()]
    print(name,'rows',len(new),'lines',len(lines),'one-per-line',len(lines)==len(new)+2 and all(l.strip().startswith('{') for l in lines[1:-1]))
    print(' ids now     ',[r['id'] for r in new])
    print(' ids expected',[r['id'] for r in e])
    d=[(a['id'],k,b.get(k),a.get(k)) for a,b in zip(new,e) for k in set(a)|set(b) if a.get(k)!=b.get(k)]
    print(' diffs (id,campo,esperado,actual):',d,'len eq',len(new)==len(e))
    print(' keys',{tuple(r.keys()) for r in new})
    print(' inbox/bug paused:',[r['id'] for r in new if r['type'] in('inbox','bug') and r['status']=='paused'])
print('old open (id,type,priority,created_at,status):')
for r in sorted(old,key=lambda r:(rank[r['type']],r['priority'],r['created_at'],r['id'])): print(' ',r['id'],r['type'],r['priority'],r['created_at'],r['status'])
