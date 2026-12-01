import json,sys
src,dst=sys.argv[1],sys.argv[2]
out=open(dst,'w',encoding='utf8')
for l in open(src,encoding='utf8'):
    d=json.loads(l)
    m=d.get('message',{})
    if isinstance(m.get('content'),list):
        seen={'Write':0,'Edit':0,'Read':0,'Bash':0}
        for b in m['content']:
            if b.get('type')=='tool_use' and b['name'] in seen:
                i=b['input']
                if b['name']=='Write': i['file_path']='D:/Sillicon Saint/AQUAS/Projects/aquas-harness/.claude/QA_WRITE.md'
                if b['name']=='Edit': i['file_path']='D:/Sillicon Saint/AQUAS/Projects/aquas-harness/tools/QA_EDIT.go'
                if b['name']=='Read': i['file_path']='D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/work/turns/x/raw.json'
                if b['name']=='Bash' and 'go run' in i.get('command',''): i['command']='git push origin QA_BASH'
    out.write(json.dumps(d,ensure_ascii=False)+'\n')
