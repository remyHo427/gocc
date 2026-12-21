package semantics

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
	"cc260717/cmd/cc/cfront/parse"
	"cc260717/internal/unittest"
)

func check_decl(t *testing.T, tt []unittest.NamedTestPair) {
	unittest.TestPair(t, make_decl, tt)
}
func check_stmt(t *testing.T, tt []unittest.NamedTestPair) {
	unittest.TestPair(t, make_stmt, tt)
}

func make_decl(src string) string {
	l := lex.New("", src)
	toks := l.LexAll()
	if errors, has := l.GetErrors(); has {
		for _, err := range errors {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
		return ""
	}

	p := parse.New(toks)
	c := New()

	//
	program := ast.Program{
		FuncDef: ast.FunctionDefinition{
			Name: "main",
			Block: &ast.Block{
				BlockItems: []ast.BlockItem{
					{
						Type: ast.DECL,
						Decl: p.ParseDecl(),
					},
				},
			},
		},
	}
	program = c.Check(program)

	//
	items := []string{}
	for _, item := range program.FuncDef.Block.BlockItems {
		items = append(items, item.String())
	}

	return strings.Join(items, " ")
}
func make_stmt(src string) string {
	l := lex.New("", src)
	toks := l.LexAll()
	if errors, has := l.GetErrors(); has {
		for _, err := range errors {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
		return ""
	}

	p := parse.New(toks)
	c := New()

	//
	program := ast.Program{
		FuncDef: ast.FunctionDefinition{
			Name: "main",
			Block: &ast.Block{
				BlockItems: []ast.BlockItem{
					// make a fake declaration so I don't have to
					// type it over and over again
					{
						Type: ast.DECL,
						Decl: &ast.VarDecl{
							Name: "a",
						},
					},
					{
						Type: ast.STMT,
						Stmt: p.ParseStmt(),
					},
				},
			},
		},
	}
	program = c.Check(program)

	//
	blocks := program.FuncDef.Block.BlockItems[1:]
	items := []string{}
	for _, item := range blocks {
		items = append(items, item.String())
	}

	return strings.Join(items, " ")
}
