package parsetest

import (
	"testing"

	"cc260717/internal/unittest"
)

func TestPrimary(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "simple integer",
			Src:    "1",
			Expect: "1",
		},
		{
			Name:   "simple integer nested",
			Src:    "(1)",
			Expect: "1",
		},
		{
			Name:   "function call",
			Src:    "a()",
			Expect: "(func-call a)",
		},
		{
			Name:   "func call with a argument",
			Src:    "a(1)",
			Expect: "(func-call a 1)",
		},
		// failing
		// {
		// 	Name:   "func call with multiple arguments",
		// 	Src:    "a(1,2)",
		// 	Expect: "(func-call a 1 2)",
		// },
	}
	check_expr(t, tt)
}
