import json,glob,os,re
atlas={}
for f in sorted(glob.glob('.aquas-governance/skills/*/SKILL.md')):
    raw=open(f,'rb').read().decode('utf-8')
    t=raw.replace('\r\n','\n')
    m=re.match(r'---\n(.*?)\n---\n',t,re.S)
    h={}
    for line in m.group(1).split('\n'):
        k,v=line.split(': ',1)
        v=v.strip()
        if v.startswith('"'): v=json.loads(v)
        h[k]=v
    name=os.path.basename(os.path.dirname(f))
    assert h['name']==name,(name,h['name'])
    e={'description':h['description']}
    if 'when_to_use' in h: e['when_to_use']=h['when_to_use']
    assert set(h)<= {'name','description','when_to_use'}
    atlas[name]=e
    body=t[m.end():].lstrip('\n')
    open(f,'wb').write(body.encode('utf-8'))
json.dump({'skills':atlas},open('.aquas-governance/skills/atlas.json','w',encoding='utf-8',newline='\n'),ensure_ascii=False,indent=2)
open('.aquas-governance/skills/atlas.json','a').write('\n')
