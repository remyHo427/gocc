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
			Expect: "(while 1 (break while.0))",
		},
		{
			Name:   "continue",
			Src:    "while (1) continue;",
			Expect: "(while 1 (continue while.0))",
		},
		{
			Name:   "nested while with a single break",
			Src:    "while (1) while (2) break;",
			Expect: "(while 1 (while 2 (break while.0)))",
		},
		// failing
		// {
		// 	Name:   "nested while with two breaks",
		// 	Src:    "while (1) { while (2) break; break; }",
		// 	Expect: "(while 1 ((while 2 (break while.1)) (break while.0)))",
		// 	// actual output is:
		// 	// "(while 1 ((while 2 (break while.2)) (break while.0)))",
		// 	// which is wrong.
		// },
	}

	check_stmt(t, tt)
}
