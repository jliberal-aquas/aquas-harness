def sub(p,pairs):
    s=open(p,encoding='utf-8',newline='').read()
    nl='\r\n' if '\r\n' in s else '\n'
    s=s.replace('\r\n','\n')
    for a,b in pairs:
        assert a in s,(p,a[:60])
        s=s.replace(a,b)
    open(p,'w',encoding='utf-8',newline='').write(s.replace('\n',nl))
sub('compile-files.md',[
("y partir una skill en dos rompe su cabecera.","y una skill necesita una sola cabecera aunque sus instrucciones vengan de dos capas."),
("  M -->|no: skills| U{¿Una sola capa?}","  M -->|no: archivos de skills salvo SKILL.md| U{¿Una sola capa?}"),
("  M -->|sí: canon, config| X{¿Extensión?}","  M -->|sí: canon, config, SKILL.md y atlas de skills| X{¿Extensión?}"),
("Las skills siempre se copian intactas, y también cualquier archivo de `canon` o `config` cuya extensión no sea `.md`, `.txt` ni `.json`. En los dos casos se exige que una sola capa traiga el archivo, porque no hay forma segura de combinarlo. Es una **[hoja](../../GLOSSARY.md)**: una sola regla, sin más pasos. En el caso conductor, `greeting/SKILL.md` llega a `.claude/skills/` byte por byte.",
 "Se copian intactos los archivos de una skill que no son `SKILL.md` (por ejemplo `references/`) y cualquier archivo de `canon` o `config` cuya extensión no sea `.md`, `.txt` ni `.json`. Se exige que una sola capa traiga el archivo, porque no hay forma segura de combinarlo. Es una **[hoja](../../GLOSSARY.md)**: una sola regla, sin más pasos.\n\n`SKILL.md` no se copia: cada capa aporta solo las instrucciones, se unen como texto (gobierno primero) y `aquas compile` les antepone la cabecera (`name`, `description`, `when_to_use`) que guarda `skills/atlas.json`, igual que el atlas de agentes. Una skill sin cabecera en el atlas, o una cabecera sin skill, es error. El atlas no se escribe en el arnés."),
("  Q -->|skill u otra extensión, una capa| C([Se copia intacto])\n  Q -->|skill u otra extensión, dos capas| E([Error, junto con los demás])",
 "  Q -->|SKILL.md de skills| S([Se une como texto y recibe la cabecera del atlas])\n  Q -->|otra extensión o archivo de skill, una capa| C([Se copia intacto])\n  Q -->|otra extensión o archivo de skill, dos capas| E([Error, junto con los demás])"),
("Una consecuencia directa: una skill no se puede extender desde el producto; para cambiarla hay que editarla en la capa donde vive.","Una consecuencia directa: el producto puede extender las instrucciones de una skill, pero su cabecera vive solo en el atlas de skills."),
("`false` solo en `skills`.","`false` solo en `skills`, salvo `SKILL.md` y `atlas.json` (`joinsLayers` en `skills.go`); `addSkillHeaders` antepone la cabecera del atlas."),
("skills/greeting/SKILL.md viene de varias capas (governance + product): debe existir en una sola\ncódigo de salida: 2\n```\n\nQueríamos","código de salida: 2\n```\n\nQueríamos") if False else ("",""),
])
