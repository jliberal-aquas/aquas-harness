package docs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

// docsDir es la carpeta de documentación y glossaryFile el glosario, ambos desde la raíz.
const (
	docsDir      = "docs"
	glossaryFile = "GLOSSARY.md"
)

// codeDirs son las carpetas cuyo contenido alguna página debe documentar,
// con el final de nombre que cuenta en cada una. Las pruebas («_test.go») no cuentan.
// De una skill solo cuenta su SKILL.md: sus referencias son parte de ella.
var codeDirs = []struct{ dir, suffix string }{
	{"tools", ".go"},
	{".aquas-governance/config/contracts", ".json"},
	{".aquas-governance/agents", ".md"},
	{".aquas-governance/agents", ".json"},
	{".aquas-governance/skills", "/SKILL.md"},
}

// Run revisa docs/ y el glosario bajo root y escribe un hallazgo por línea; devuelve cuántos hubo.
// Con uncommitted false, los cambios sin commit no cuentan como desactualización.
func Run(ctx context.Context, rootPath string, uncommitted bool, w io.Writer) (int, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return 0, fmt.Errorf("no pude abrir la raíz %q: %w", rootPath, err)
	}
	defer root.Close()

	site, err := load(root)
	if err != nil {
		return 0, err
	}
	site.Stale = func(verified string, sources []string) ([]string, error) {
		return gitChanges(ctx, rootPath, verified, sources, uncommitted)
	}

	findings := Check(site)
	for _, f := range findings {
		fmt.Fprintln(w, f)
	}
	fmt.Fprintf(w, "%d páginas revisadas, %d hallazgos\n", len(site.Pages), len(findings))
	return len(findings), nil
}

// load lee todas las páginas .md de docs/ y el glosario.
func load(root *os.Root) (Site, error) {
	s := Site{
		Pages:    map[string]string{},
		Glossary: glossaryFile,
		Markdown: map[string]string{},
		Exists: func(p string) bool {
			_, err := root.Stat(p)
			return err == nil
		},
	}
	err := fs.WalkDir(root.FS(), docsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		data, err := root.ReadFile(p)
		if err != nil {
			return err
		}
		s.Pages[p] = string(data)
		s.Markdown[p] = string(data)
		return nil
	})
	if err != nil {
		return s, fmt.Errorf("recorriendo %s: %w", docsDir, err)
	}
	data, err := root.ReadFile(glossaryFile)
	if errors.Is(err, fs.ErrNotExist) {
		return s, fmt.Errorf("falta %s en la raíz: ahí se definen los términos", glossaryFile)
	}
	if err != nil {
		return s, fmt.Errorf("leyendo %s: %w", glossaryFile, err)
	}
	s.Markdown[glossaryFile] = string(data)
	s.Code, err = listCode(root)
	return s, err
}

// listCode recorre codeDirs y devuelve los archivos que deben estar documentados.
// Una carpeta que no existe no es un error: ese repositorio no tiene ese código.
func listCode(root *os.Root) ([]string, error) {
	var out []string
	for _, c := range codeDirs {
		err := fs.WalkDir(root.FS(), c.dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if strings.HasSuffix(p, c.suffix) && !strings.HasSuffix(p, "_test.go") {
				out = append(out, p)
			}
			return nil
		})
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("recorriendo %s: %w", c.dir, err)
		}
	}
	return out, nil
}

// gitChanges lista los commits y cambios sin commit que tocaron sources
// después de verified (los segundos solo con uncommitted). Error si verified no es un commit del repositorio.
func gitChanges(ctx context.Context, root, verified string, sources []string, uncommitted bool) ([]string, error) {
	if _, err := git(ctx, root, "rev-parse", "--verify", "--quiet", verified+"^{commit}"); err != nil {
		return nil, fmt.Errorf("%q no es un commit de este repositorio", verified)
	}
	args := append([]string{"log", "--format=commit %h", verified + "..HEAD", "--"}, sources...)
	logged, err := git(ctx, root, args...)
	if err != nil {
		return nil, err
	}
	pending := ""
	if uncommitted {
		args = append([]string{"status", "--porcelain", "--"}, sources...)
		if pending, err = git(ctx, root, args...); err != nil {
			return nil, err
		}
	}
	var out []string
	for _, l := range strings.Split(logged+pending, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if !strings.HasPrefix(l, "commit ") {
				l = "sin commit: " + l
			}
			out = append(out, l)
		}
	}
	return out, nil
}

// git ejecuta un comando git en root y devuelve su salida estándar.
func git(ctx context.Context, root string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
