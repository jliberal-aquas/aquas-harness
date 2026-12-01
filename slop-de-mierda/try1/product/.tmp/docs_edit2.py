def sub(p,pairs):
    s=open(p,encoding='utf-8',newline='').read()
    nl='\r\n' if '\r\n' in s else '\n'
    s=s.replace('\r\n','\n')
    for a,b in pairs:
        assert a in s,(p,a[:60])
        s=s.replace(a,b)
    open(p,'w',encoding='utf-8',newline='').write(s.replace('\n',nl))
L="skills/greeting/SKILL.md viene de varias capas (governance + product): debe existir en una sola\n"
sub('README.md',[
("Ejecución real del paso 5 del caso conductor: la misma skill en dos capas y una clave repetida en un JSON. `aquas compile` muestra los dos errores juntos y no escribe nada:","Ejecución real del paso 5 del caso conductor: una clave repetida en un JSON. `aquas compile` muestra el error y no escribe nada:"),
(L,""),
("  Q -->|skill u otro archivo| S([Se copia intacta; solo una capa puede traerla])","  Q -->|SKILL.md de una skill| K([Se une como texto y recibe su cabecera del atlas de skills])\n  Q -->|otro archivo| S([Se copia intacto; solo una capa puede traerlo])"),
("  - tools/internal/canon/agents.go\n","  - tools/internal/canon/agents.go\n  - tools/internal/canon/skills.go\n"),
("- [Copiar intacto](compile-files.md#copiar-intacto): deja pasar las skills sin tocarlas.","- [Copiar intacto](compile-files.md#copiar-intacto): deja pasar sin tocar los archivos que no se pueden combinar; las skills unen sus instrucciones y reciben la cabecera del atlas de skills."),
])
sub('compile-files.md',[
(L,""),
("Paso 5 del caso conductor, con dos errores a la vez:","Paso 5 del caso conductor:"),
])
sub('driving-case.md',[
("### Paso 5: la misma skill en dos capas y una clave repetida\n\nSe copia `greeting/SKILL.md` también a la capa de producto y se escribe `central_repo` dos veces en el JSON del producto:","### Paso 5: una clave repetida\n\nSe escribe `central_repo` dos veces en el JSON del producto:"),
(L,""),
("Los dos errores salen juntos y no se escribe ningún archivo, tampoco los que sí compilaban.","No se escribe ningún archivo, tampoco los que sí compilaban."),
("Se quita la skill duplicada:","Una skill de producto con el mismo nombre ya no es error: sus instrucciones se unen a las del gobierno. El error de la clave repetida sigue igual:"),
("Seis archivos escritos a mano.","Siete archivos escritos a mano."),
(".aquas-governance/skills/greeting/SKILL.md\n  ---\n  name: greeting\n  description: Saluda.\n  ---\n  Di hola.",".aquas-governance/skills/atlas.json\n  { \"skills\": { \"greeting\": { \"description\": \"Saluda.\" } } }\n\n.aquas-governance/skills/greeting/SKILL.md   (solo instrucciones, sin cabecera)\n  Di hola."),
])
