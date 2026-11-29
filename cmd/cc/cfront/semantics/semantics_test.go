package semantics

import (
	"strings"
	"testing"

	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
	"cc260717/cmd/cc/cfront/parse"
	"cc260717/internal/unittest"
)

func TestDeclaration(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "declaration with no init",
			Src:    "int a;",
			Expect: "(declaration a.0 )",
		},
		{
			Name:   "declaration with integer init",
			Src:    "int a = 0;",
			Expect: "(declaration a.0 0)",
		},
		{
			Name:   "declaration with expr init",
			Src:    "int a = 1 + 2;",
			Expect: "(declaration a.0 (binary ADD 1 2))",
		},
	}

	check_decl(t, tt)
}
func TestStmt(t *testing.T) {
	tt := []unittest.NamedTestPair{
		// there is a fake variable a already declared
		// to save some repetition here
		{
			Name:   "expr",
			Src:    "a;",
			Expect: "a.0",
		},
		{
			Name:   "return",
			Src:    "return a;",
			Expect: "(return a.0)",
		},
		{
			Name:   "if",
			Src:    "if (a) a;",
			Expect: "(if a.0 a.0 )",
		},
		{
			Name:   "if else",
			Src:    "if (a) a; else a;",
			Expect: "(if a.0 a.0 a.0)",
		},
		{
			Name:   "if else if else",
			Src:    "if (a) a; else if (a) a; else a;",
			Expect: "(if a.0 a.0 (if a.0 a.0 a.0))",
		},
		{
			Name:   "compound",
			Src:    "{ a; }",
			Expect: "(a.0)",
		},
		{
			Name:   "compound nested",
			Src:    "{ a; int b; { a; b; } }",
			Expect: "(a.0 (declaration b.1 ) (a.0 b.1))",
		},
	}

	check_stmt(t, tt)
}

func check_decl(t *testing.T, tt []unittest.NamedTestPair) {
	unittest.TestPair(t, make_decl, tt)
}
func check_stmt(t *testing.T, tt []unittest.NamedTestPair) {
	unittest.TestPair(t, make_stmt, tt)
}

func make_decl(src string) string {
	l := lex.New("", src)
	toks, _ := l.LexAll()
	p := parse.New(toks)
	c := New()

	//
	program := ast.Program{
		FuncDef: ast.FunctionDefinition{
			Name: "main",
			Block: ast.Block{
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
	toks, _ := l.LexAll()
	p := parse.New(toks)
	c := New()

	//
	program := ast.Program{
		FuncDef: ast.FunctionDefinition{
			Name: "main",
			Block: ast.Block{
				BlockItems: []ast.BlockItem{
					// make a fake declaration so I don't have to
					// type it over and over again
					{
						Type: ast.DECL,
						Decl: &ast.Declaration{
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
