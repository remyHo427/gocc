package parsetest

import (
	"fmt"
	"os"
	"testing"

	"cc260717/cmd/cc/cfront/lex"
	"cc260717/cmd/cc/cfront/parse"
	"cc260717/internal/unittest"
)

func TestVarDecl(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "declare int",
			Src:    "int a = 0;",
			Expect: "(declaration a 0)",
		},
		{
			Name:   "declare int no init",
			Src:    "int a;",
			Expect: "(declaration a)",
		},
		{
			Name:   "declare int expr",
			Src:    "int a = 1 + 1;",
			Expect: "(declaration a (binary ADD 1 1))",
		},
	}

	check_decl(t, tt)
}
func TestFuncDecl(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "function declaration",
			Src:    "int f(void);",
			Expect: "(func-decl f ())",
		},
		{
			Name:   "function declaration with one parameter",
			Src:    "int f(int a);",
			Expect: "(func-decl f (a))",
		},
		{
			Name:   "function declaration with two parameters",
			Src:    "int f(int a, int b);",
			Expect: "(func-decl f (a b))",
		},
		{
			Name:   "function declaration with three parameters",
			Src:    "int f(int a, int b, int c);",
			Expect: "(func-decl f (a b c))",
		},
		{
			Name:   "function definition",
			Src:    "int f(void) { 1; }",
			Expect: "(func-def f () 1)",
		},
	}

	check_decl(t, tt)
}

func check_decl(t *testing.T, tt []unittest.NamedTestPair) {
	unittest.TestPair(t, make_ast, tt)
}
func make_ast(src string) string {
	l := lex.New("", src)
	toks := l.LexAll()
	if errors, has := l.GetErrors(); has {
		for _, err := range errors {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
		return ""
	}

	return parse.New(toks).ParseDecl().String()
}
