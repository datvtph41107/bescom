package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// forbidden lists what the code under each directory must not import. Tests may
// cross layers. See docs/engineering/core-base.md.
var forbidden = map[string][]string{
	"modules/":  {"bescom/db", "bescom/services", "bescom/routers", "bescom/cmd"},
	"db/":       {"bescom/services", "bescom/routers", "bescom/cmd", "net/http"},
	"services/": {"bescom/routers", "bescom/cmd", "bescom/modules/context", "net/http", "github.com/go-chi"},
	"routers/":  {"bescom/cmd", "bescom/db/sqlc", "github.com/jackc/pgx"},
}

func TestLayers(t *testing.T) {
	for dir, denied := range forbidden {
		files := 0
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			files++
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				name, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				name = strings.TrimPrefix(name, "github.com/datvtph41107/")
				for _, prefix := range denied {
					if name == prefix || strings.HasPrefix(name, prefix+"/") {
						t.Errorf("%s must not import %s", filepath.ToSlash(path), name)
					}
				}
			}
			return nil
		})
		if err != nil || files == 0 {
			t.Errorf("%s: read %d files: %v", dir, files, err)
		}
	}
}

// A goroutine started for a request is lost with the process. Work that must happen
// later is written to the database. See docs/engineering/core-base.md.
func TestRequestsStartNoBackgroundWork(t *testing.T) {
	for _, dir := range []string{"services/", "routers/"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.GoStmt:
					t.Errorf("%s: starts a goroutine", files.Position(n.Pos()))
				case *ast.SelectorExpr:
					if x, ok := n.X.(*ast.Ident); ok && x.Name == "context" && (n.Sel.Name == "Background" || n.Sel.Name == "TODO") {
						t.Errorf("%s: context.%s ignores the request", files.Position(n.Pos()), n.Sel.Name)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	}
}
