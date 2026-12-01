p='docs/deterministic-gate/driving-case.md'
s=open(p,encoding='utf8').read()
o=open('product/.tmp/driving.txt',encoding='utf8').read().strip()
open(p,'w',encoding='utf8',newline='\n').write(s.replace('@@OUT@@',o))
p='docs/README.md'
s=open(p,encoding='utf8',newline='').read()
nl='\r\n' if '\r\n' in s else '\n'
new="| [Compuerta determinista del turno](deterministic-gate/README.md) | Registra cada mensaje del [human gate](../GLOSSARY.md) con `aquas turn`: guarda `raw.json` y `turn.json`, crea el [inbox](../GLOSSARY.md) y devuelve el backlog y el ítem a atacar. |"
l=[x for x in s.split(nl) if x.startswith('| [Eficiencia del arranque]')][0]
open(p,'w',encoding='utf8',newline='').write(s.replace(l,l+nl+new))
