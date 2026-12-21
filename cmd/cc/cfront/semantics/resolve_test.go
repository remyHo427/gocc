package semantics

import (
	"testing"

	"cc260717/internal/unittest"
)

func TestDeclaration(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "declaration with no init",
			Src:    "int a;",
			Expect: "(declaration a.0)",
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
			Expect: "(if a.0 a.0)",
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
			Expect: "(a.0 (declaration b.1) (a.0 b.1))",
		},
		{
			Name:   "while",
			Src:    "while (a) a;",
			Expect: "(while w.0 a.0 a.0)",
		},
		{
			Name:   "do while",
			Src:    "do a; while (a);",
			Expect: "(do-while d.0 a.0 a.0)",
		},
	}

	check_stmt(t, tt)
}

func TestForStmt(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "no init, no cond, no post",
			Src:    "for (;;) a;",
			Expect: "(for f.0 (null) (null) (null) a.0)",
		},
		{
			Name:   "init, no cond, no post",
			Src:    "for (a;;) a;",
			Expect: "(for f.0 a.0 (null) (null) a.0)",
		},
		{
			Name:   "no init, cond, no post",
			Src:    "for (;a;) a;",
			Expect: "(for f.0 (null) a.0 (null) a.0)",
		},
		{
			Name:   "init, cond, no post",
			Src:    "for (;;a) a;",
			Expect: "(for f.0 (null) (null) a.0 a.0)",
		},
		{
			Name:   "init, cond, post",
			Src:    "for (a;a;a) a;",
			Expect: "(for f.0 a.0 a.0 a.0 a.0)",
		},
		{
			Name:   "decl init",
			Src:    "for (int b = 0;b;b) b;",
			Expect: "(for f.0 (declaration b.1 0) b.1 b.1 b.1)",
		},
		{
			Name:   "decl without init expr",
			Src:    "for (int b;b;b) b;",
			Expect: "(for f.0 (declaration b.1) b.1 b.1 b.1)",
		},
	}

	check_stmt(t, tt)
}

// failing
// func TestFuncDecl(t *testing.T) {
// 	tt := []unittest.NamedTestPair{
// 		{
// 			Name:   "declaration",
// 			Src:    "int f(void);",
// 			Expect: "(func-decl f ())",
// 		},
// 	}

// 	check_stmt(t, tt)
// }
