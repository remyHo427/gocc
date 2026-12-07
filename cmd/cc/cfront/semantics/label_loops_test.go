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
