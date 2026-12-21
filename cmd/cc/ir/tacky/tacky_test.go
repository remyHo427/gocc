package tacky

import (
	"fmt"
	"os"
	"testing"

	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
	"cc260717/cmd/cc/cfront/parse"
	"cc260717/cmd/cc/cfront/semantics"
	"cc260717/internal/unittest"
)

func TestReturn(t *testing.T) {
	tt := []unittest.NamedTestObj{
		{
			Name: "return with value",
			Src:  "return 3;",
			Expect: []string{
				"return 3;",
			},
		},
		{
			Name: "void return",
			Src:  "return;",
			Expect: []string{
				"return ;",
			},
		},
	}

	Check(t, tt)
}
func TestUnary(t *testing.T) {
	tt := []unittest.NamedTestObj{
		{
			Name:   "negate",
			Src:    "-2;",
			Expect: []string{"unary - 2 tmp.0;"},
		},
		{
			Name:   "complement",
			Src:    "~2;",
			Expect: []string{"unary ~ 2 tmp.0;"},
		},
		{
			Name:   "logical NOT",
			Src:    "!2;",
			Expect: []string{"unary ! 2 tmp.0;"},
		},
		{
			Name: "nested",
			Src:  "-(-2);",
			Expect: []string{
				"unary - 2 tmp.0;",
				"unary - tmp.0 tmp.1;",
			},
		},
	}

	Check(t, tt)
}
func TestDecl(t *testing.T) {
	tt := []unittest.NamedTestObj{
		{
			Name:   "declaration",
			Src:    "int a;",
			Expect: []string{},
		},
		{
			Name:   "declaration with init",
			Src:    "int a = 0;",
			Expect: []string{"copy 0 a.0;"},
		},
	}

	Check(t, tt)
}

func TestBinary(t *testing.T) {
	tt := []unittest.NamedTestObj{
		{
			Name:   "plus",
			Src:    "1 + 2;",
			Expect: []string{"binary + 1 2 tmp.0;"},
		},
		{
			Name:   "sub",
			Src:    "1 - 2;",
			Expect: []string{"binary - 1 2 tmp.0;"},
		},
		{
			Name:   "mul",
			Src:    "1 * 2;",
			Expect: []string{"binary * 1 2 tmp.0;"},
		},
		{
			Name:   "div",
			Src:    "1 / 2;",
			Expect: []string{"binary / 1 2 tmp.0;"},
		},
		{
			Name:   "remainder",
			Src:    "1 % 2;",
			Expect: []string{"binary % 1 2 tmp.0;"},
		},
		{
			Name:   "bitwise AND",
			Src:    "1 & 2;",
			Expect: []string{"binary & 1 2 tmp.0;"},
		},
		{
			Name:   "bitwise OR",
			Src:    "1 | 2;",
			Expect: []string{"binary | 1 2 tmp.0;"},
		},
		{
			Name:   "left shift",
			Src:    "1 << 2;",
			Expect: []string{"binary << 1 2 tmp.0;"},
		},
		{
			Name:   "right shift",
			Src:    "1 >> 2;",
			Expect: []string{"binary >> 1 2 tmp.0;"},
		},
		{
			Name:   "equal",
			Src:    "1 == 2;",
			Expect: []string{"binary == 1 2 tmp.0;"},
		},
		{
			Name:   "not equal",
			Src:    "1 != 2;",
			Expect: []string{"binary != 1 2 tmp.0;"},
		},
		{
			Name:   "less than",
			Src:    "1 < 2;",
			Expect: []string{"binary < 1 2 tmp.0;"},
		},
		{
			Name:   "greater than",
			Src:    "1 > 2;",
			Expect: []string{"binary > 1 2 tmp.0;"},
		},
		{
			Name:   "less than or equal",
			Src:    "1 <= 2;",
			Expect: []string{"binary <= 1 2 tmp.0;"},
		},
		{
			Name:   "greater than or equal",
			Src:    "1 >= 2;",
			Expect: []string{"binary >= 1 2 tmp.0;"},
		},
		{
			Name: "nested",
			Src:  "1 + 2 + 3;",
			Expect: []string{
				"binary + 1 2 tmp.0;",
				"binary + tmp.0 3 tmp.1;",
			},
		},
	}

	Check(t, tt)
}

func TestLogicalBinary(t *testing.T) {
	tt := []unittest.NamedTestObj{
		// label format: "lb." + ( "and.false" | "and.end" ) + ".<lblCount>"
		{
			Name: "logical and",
			Src:  "1 && 0;",
			Expect: []string{
				"jump_if_zero 1 lb.and.false.0;",
				"jump_if_zero 0 lb.and.false.0;",
				"copy 1 tmp.0;",
				"jump lb.and.end.1;",
				"label lb.and.false.0;",
				"copy 0 tmp.0;",
				"label lb.and.end.1;",
			},
		},
		// label format: "lb." + ( "or.true" | "or.end" ) + ".<lblCount>"
		{
			Name: "logical or",
			Src:  "1 || 0;",
			Expect: []string{
				"jump_if_not_zero 1 lb.or.true.0;",
				"jump_if_not_zero 0 lb.or.true.0;",
				"copy 0 tmp.0;",
				"jump lb.or.end.1;",
				"label lb.or.true.0;",
				"copy 1 tmp.0;",
				"label lb.or.end.1;",
			},
		},
	}

	Check(t, tt)
}

func TestIfStmt(t *testing.T) {
	// label format: "lb." + ( "if.end" | "if.else" ) + ".<lblCount>"
	tt := []unittest.NamedTestObj{
		{
			Name: "if",
			Src:  "if (1) ;",
			Expect: []string{
				"jump_if_zero 1 lb.if.end.0;",
				// then part, empy here
				"jump lb.if.end.0;",
				// no else
				"label lb.if.end.0;",
			},
		},
		{
			Name: "if else",
			Src:  "if (1) ; else ;",
			Expect: []string{
				"jump_if_zero 1 lb.if.else.1;",
				// then part, empty here
				"jump lb.if.end.0;",
				"label lb.if.else.1;",
				// else part, empty here
				"label lb.if.end.0;",
			},
		},
		// complete this test
		// {
		// 	Name: "if else if else",
		// 	Src:  "if (1) ; else if (2) ; else ;",
		// 	Expect: []string{
		// 	},
		// },
	}

	Check(t, tt)
}
func TestDoWhileStmt(t *testing.T) {
	// label format: "lb." + "<loop_label>" + ( ".b" | ".c" )? + ".<lblCount>"
	tt := []unittest.NamedTestObj{
		{
			Name: "a single loop",
			Src:  "do ; while (1);",
			Expect: []string{
				"label lb.d.0.0;",
				// body, empty here
				"label lb.d.0.c.1;",
				"jump_if_not_zero 1 lb.d.0.0;",
				"label lb.d.0.b.2;",
			},
		},
		// add more tests here
	}

	Check(t, tt)
}

func TestWhileStmt(t *testing.T) {
	// label format: "lb." + "<loop_label>" + ( ".b" | ".c" ) + ".<lblCount>"
	tt := []unittest.NamedTestObj{
		{
			Name: "a single loop",
			Src:  "while (1) ;",
			Expect: []string{
				"label lb.w.0.c.0;",
				"jump_if_zero 1 lb.w.0.b.1;",
				// body, empty here
				"jump lb.w.0.c.0;",
				"label lb.w.0.b.1;",
			},
		},
		// add more tests here
	}

	Check(t, tt)
}
func TestForStmt(t *testing.T) {
	// label format: "lb." + "<loop_label>" + ( ".b" | ".c" )? + ".<lblCount>"
	tt := []unittest.NamedTestObj{
		{
			Name: "a single loop",
			Src:  "for (;;) ;",
			Expect: []string{
				// init, empty here
				"label lb.f.0.0;",
				// cond, empty here
				// body, empty here
				"label lb.f.0.c.1;",
				// post, empty here
				"label lb.f.0.0;",
				"label lb.f.0.b.2;",
			},
		},
		// add more tests here
	}

	Check(t, tt)
}

func Check(t *testing.T, tt []unittest.NamedTestObj) {
	unittest.TestObj(t, make_tacky, tt)
}
func make_tacky(src string) []string {
	l := lex.New("", src)
	toks := l.LexAll()

	if errors, has := l.GetErrors(); has {
		for _, err := range errors {
			fmt.Fprintln(os.Stderr, err.Error())
		}
	}

	p := parse.New(toks)
	checker := semantics.New()

	program := ast.Program{
		FuncDef: ast.FunctionDefinition{
			Name: "main",
			Block: &ast.Block{
				BlockItems: []ast.BlockItem{*p.ParseBlockItem()},
			},
		},
	}
	program = checker.Check(program)

	//
	generator := New()
	result := []string{}
	for _, ins := range generator.Generate(program).FuncDef.Ins {
		result = append(result, ins.String())
	}

	return result
}
