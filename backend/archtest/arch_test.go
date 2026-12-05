package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const module = "gitlab.com/tripmate-group/tripmate/backend/"

type layer string

const (
	domain  layer = "domain"
	appL    layer = "app"
	adapter layer = "adapter"
	cmd     layer = "cmd"
	tests   layer = "tests"
	arch    layer = "archtest"
)

func pureStdlib() []string {
	return []string{"cmp", "errors", "fmt", "iter", "maps", "regexp", "slices", "strconv", "strings", "unicode", "unicode/utf8"}
}

type file struct {
	path      string
	dir       string
	layer     layer
	test      bool
	generated bool
	ast       *ast.File
}

func classify(dir string) (layer, bool) {
	switch {
	case strings.HasPrefix(dir, "internal/domain/"):
		return domain, true
	case dir == "internal/app":
		return appL, true
	case strings.HasPrefix(dir, "internal/adapters/"):
		return adapter, true
	case strings.HasPrefix(dir, "cmd/"):
		return cmd, true
	case strings.HasPrefix(dir, "tests/"):
		return tests, true
	case dir == "archtest":
		return arch, true
	}
	return "", false
}

func adapterName(dir string) string {
	return strings.SplitN(strings.TrimPrefix(dir, "internal/adapters/"), "/", 2)[0]
}

func loadFiles(t *testing.T) []file {
	t.Helper()
	fset := token.NewFileSet()
	files := []file{}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(path, "../"))
		parsed, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		l, ok := classify(dir)
		if !ok {
			t.Errorf("%s: package directory %q belongs to no onion layer; place it under internal/{domain,app,adapters}, cmd/ or tests/", rel, dir)
		}
		files = append(files, file{
			path: rel, dir: dir, layer: l, test: strings.HasSuffix(rel, "_test.go"),
			generated: ast.IsGenerated(parsed), ast: parsed,
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func imports(f file) []string {
	out := make([]string, 0, len(f.ast.Imports))
	for _, spec := range f.ast.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err == nil {
			out = append(out, path)
		}
	}
	return out
}

func internalTarget(path string) (string, bool) {
	if !strings.HasPrefix(path, module) {
		return "", false
	}
	return strings.TrimPrefix(path, module), true
}

func importViolation(f file, target string) string {
	tl, _ := classify(target)
	switch f.layer {
	case domain:
		if tl != domain {
			return "domain is the core: it may only import other domain packages"
		}
	case appL:
		if tl != domain && tl != appL {
			return "app may only import domain; depend on a port interface declared in app instead of an adapter"
		}
	case adapter:
		if tl == adapter && adapterName(target) != adapterName(f.dir) {
			return "adapters must not import each other; wire them together in cmd/ (the composition root)"
		}
		if tl == cmd || tl == tests {
			return "adapters may not depend on cmd/ or tests/"
		}
	case tests, arch:
		if tl == cmd {
			return "tests may not import cmd/; build the object graph from internal packages"
		}
	case cmd:
		return ""
	}
	return ""
}

func TestOnionLayering(t *testing.T) {
	t.Parallel()
	for _, f := range loadFiles(t) {
		for _, imp := range imports(f) {
			target, internal := internalTarget(imp)
			if internal {
				if msg := importViolation(f, target); msg != "" {
					t.Errorf("%s imports %s: %s", f.path, imp, msg)
				}
				continue
			}
			if f.test || (f.layer != domain && f.layer != appL) {
				continue
			}
			allowed := slices.Contains(pureStdlib(), imp) || (f.layer == appL && imp == "context")
			if !allowed {
				t.Errorf("%s imports %q: %s code must stay pure. Allowed stdlib: %v. Move I/O behind a port in internal/app and implement it in internal/adapters", f.path, imp, f.layer, pureStdlib())
			}
		}
	}
}

func TestCoreIsFunctional(t *testing.T) {
	t.Parallel()
	for _, f := range loadFiles(t) {
		if f.test || f.generated || (f.layer != domain && f.layer != appL) {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncDecl:
				if node.Recv != nil && len(node.Recv.List) == 1 {
					if _, ptr := node.Recv.List[0].Type.(*ast.StarExpr); ptr {
						t.Errorf("%s: %s has a pointer receiver; core types are immutable values, return a new value instead", f.path, node.Name.Name)
					}
				}
			case *ast.GenDecl:
				if node.Tok == token.VAR {
					for _, spec := range node.Specs {
						valueSpec, ok := spec.(*ast.ValueSpec)
						if !ok {
							continue
						}
						for _, name := range valueSpec.Names {
							if !strings.HasPrefix(name.Name, "Err") {
								t.Errorf("%s: package-level var %s is shared mutable state; only Err* sentinel errors are allowed in the core", f.path, name.Name)
							}
						}
					}
				}
			case *ast.GoStmt:
				t.Errorf("%s: goroutines are side effects; concurrency belongs in adapters or cmd/", f.path)
			case *ast.ChanType:
				t.Errorf("%s: channels are side effects; concurrency belongs in adapters or cmd/", f.path)
			}
			return true
		})
	}
}

func TestNoComments(t *testing.T) {
	t.Parallel()
	directive := func(text string) bool {
		return strings.HasPrefix(text, "//go:")
	}
	for _, f := range loadFiles(t) {
		if f.generated {
			continue
		}
		for _, group := range f.ast.Comments {
			for _, c := range group.List {
				if !directive(c.Text) {
					pos := fmt.Sprintf("%s: %q", f.path, c.Text)
					t.Errorf("%s: comments are banned. They go stale and become escape hatches (//nolint). Encode intent in names, types, tests or a lint rule, and fix the root cause instead of explaining a workaround", pos)
				}
			}
		}
	}
}
