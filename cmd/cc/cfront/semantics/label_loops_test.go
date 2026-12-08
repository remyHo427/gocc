package semantics

import (
	"cc260717/internal/unittest"

	"testing"
)

func TestWhileLabeling(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "break",
			Src:    "while (1) break;",
			Expect: "(while w:0 1 (break w:0))",
		},
		{
			Name:   "continue",
			Src:    "while (1) continue;",
			Expect: "(while w:0 1 (continue w:0))",
		},
		{
			Name:   "nested while with a single break",
			Src:    "while (1) while (1) break;",
			Expect: "(while w:0 1 (while w:1 1 (break w:1)))",
		},
		{
			Name:   "nested while with two breaks",
			Src:    "while (1) { while (1) break; break; }",
			Expect: "(while w:0 1 ((while w:1 1 (break w:1)) (break w:0)))",
		},
	}

	check_stmt(t, tt)
}

func TestDoWhileLabeling(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "break",
			Src:    "do break; while (1);",
			Expect: "(do-while d:0 (break d:0) 1)",
		},
		{
			Name:   "continue",
			Src:    "do continue; while (1);",
			Expect: "(do-while d:0 (continue d:0) 1)",
		},
		{
			Name:   "nested do-while with a single break",
			Src:    "do do break; while (1); while (1);",
			Expect: "(do-while d:0 (do-while d:1 (break d:1) 1) 1)",
		},
		{
			Name:   "nested do-while with two breaks",
			Src:    "do { do break; while (1); break; } while (1);",
			Expect: "(do-while d:0 ((do-while d:1 (break d:1) 1) (break d:0)) 1)",
		},
	}

	check_stmt(t, tt)
}

func TestForLoopLabeling(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "break",
			Src:    "for (;;) break;",
			Expect: "(for f:0 (null) (null) (null) (break f:0))",
		},
		// write more tests here
	}

	check_stmt(t, tt)
}
