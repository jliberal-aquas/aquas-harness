p="tools/internal/canon/agents_test.go"
L=open(p,encoding="utf8",newline="").read().split("\n")
i=next(k for k,l in enumerate(L) if l.startswith("\theader, _, _ := strings.Cut(gate"))
j=next(k for k in range(i,len(L)) if L[k]=='"')
L[i:j+1]=['\theader, _, _ := strings.Cut(gate, "\n---\n\n")','\theader += "\n"']
open(p,"w",encoding="utf8",newline="").write("\n".join(L))
