import json,glob,re
B=chr(92)
b=json.load(open('product/work/backlog.json',encoding='utf8'));a=json.load(open('product/work/backlog-archive.json',encoding='utf8'))
bl=b if isinstance(b,list) else b.get('rows',b)
al=a if isinstance(a,list) else a.get('rows',a)
print(type(b).__name__,len(bl),len(al))
print('priority seq',[r['priority'] for r in bl]==list(range(1,len(bl)+1)))
order={'bug':0,'inbox':1,'slice':2}
print('type order sorted',[order[r['type']] for r in bl]==sorted(order[r['type']] for r in bl))
print('archive priority',sum('priority' in r for r in al),'cert types',sum(r['type']=='certification' for r in bl+al))
iso=re.compile(r'^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$')
print('dates ok',all(iso.match(r['created_at']) and iso.match(r['updated_at']) for r in bl+al))
for f in glob.glob('product/work/initiatives/*/features/*/feature.json'):
  p=f.replace(B,'/')
  j=json.load(open(f,encoding='utf8'))
  cs=[s['id'] for s in j['slices'] if s.get('certification')]
  rows=[(i,r) for i,r in enumerate(bl) if r['type']=='slice' and r.get('path')==p]
  if rows:
    cr=[i for i,r in rows if r.get('slice')==cs[-1]]
    others=[i for i,r in rows if i not in cr]
    print(p.split('/')[-2],cs,'cert row idx',cr,'last other',max(others) if others else None,'ok',bool(cr) and (not others or cr[0]==max(others)+1))
  else: print(p.split('/')[-2],cs,'sin filas abiertas')
print([(r['id'],r['type'],r.get('slice'),r['status']) for r in al if r['id'] in (15,16,50,51)])
