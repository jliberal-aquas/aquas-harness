import sys
def edit(path, pairs):
    s=open(path,encoding='utf-8',newline='').read()
    crlf='\r\n' in s
    s=s.replace('\r\n','\n')
    for old,new in pairs:
        assert s.count(old)==1,(path,old[:50],s.count(old))
        s=s.replace(old,new)
    open(path,'w',encoding='utf-8',newline='').write(s.replace('\n','\r\n') if crlf else s)
