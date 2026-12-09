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
			Expect: "(while w.0 1 (break w.0))",
		},
		{
			Name:   "nested with a single break",
			Src:    "while (1) while (1) break;",
			Expect: "(while w.0 1 (while w.1 1 (break w.1)))",
		},
		{
			Name:   "nested with two breaks",
			Src:    "while (1) { while (1) break; break; }",
			Expect: "(while w.0 1 ((while w.1 1 (break w.1)) (break w.0)))",
		},
		{
			Name:   "nested with a break first and then a dead loop",
			Src:    "while (1) { break; while (1) break; }",
			Expect: "(while w.0 1 ((break w.0) (while w.1 1 (break w.1))))",
		},
		{
			Name:   "continue",
			Src:    "while (1) continue;",
			Expect: "(while w.0 1 (continue w.0))",
		},
		{
			Name:   "nested with a single continue",
			Src:    "while (1) while (1) continue;",
			Expect: "(while w.0 1 (while w.1 1 (continue w.1)))",
		},
		{
			Name:   "nested with two continues",
			Src:    "while (1) { while (1) continue; continue; }",
			Expect: "(while w.0 1 ((while w.1 1 (continue w.1)) (continue w.0)))",
		},
		{
			Name:   "nested with a continue first and then a dead loop",
			Src:    "while (1) { continue; while (1) continue; }",
			Expect: "(while w.0 1 ((continue w.0) (while w.1 1 (continue w.1))))",
		},
		{
			Name:   "mixing continue and break in a single loop",
			Src:    "while (1) { continue; break; }",
			Expect: "(while w.0 1 ((continue w.0) (break w.0)))",
		},
	}

	check_stmt(t, tt)
}

func TestDoWhileLabeling(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "break",
			Src:    "do break; while (1);",
			Expect: "(do-while d.0 (break d.0) 1)",
		},
		{
			Name:   "nested with a single break",
			Src:    "do do break; while (1); while (1);",
			Expect: "(do-while d.0 (do-while d.1 (break d.1) 1) 1)",
		},
		{
			Name:   "nested with two breaks",
			Src:    "do { do break; while (1); break; } while (1);",
			Expect: "(do-while d.0 ((do-while d.1 (break d.1) 1) (break d.0)) 1)",
		},
		{
			Name:   "nested with a break first and then a dead loop",
			Src:    "do { break; do break; while (1); } while (1);",
			Expect: "(do-while d.0 ((break d.0) (do-while d.1 (break d.1) 1)) 1)",
		},
		{
			Name:   "continue",
			Src:    "do continue; while (1);",
			Expect: "(do-while d.0 (continue d.0) 1)",
		},
		{
			Name:   "nested with a single continue",
			Src:    "do do continue; while (1); while (1);",
			Expect: "(do-while d.0 (do-while d.1 (continue d.1) 1) 1)",
		},
		{
			Name:   "nested with two continues",
			Src:    "do { do continue; while (1); continue; } while (1);",
			Expect: "(do-while d.0 ((do-while d.1 (continue d.1) 1) (continue d.0)) 1)",
		},
		{
			Name:   "nested with a continue first and then a dead loop",
			Src:    "do { continue; do continue; while (1); } while (1);",
			Expect: "(do-while d.0 ((continue d.0) (do-while d.1 (continue d.1) 1)) 1)",
		},
		{
			Name:   "mixing continue and break in a single loop",
			Src:    "do { continue; break; } while (1);",
			Expect: "(do-while d.0 ((continue d.0) (break d.0)) 1)",
		},
	}

	check_stmt(t, tt)
}

func TestForLoopLabeling(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "break",
			Src:    "for (1;1;1) break;",
			Expect: "(for f.0 1 1 1 (break f.0))",
		},
		{
			Name:   "nested with a single break",
			Src:    "for (1;1;1) for (1;1;1) break;",
			Expect: "(for f.0 1 1 1 (for f.1 1 1 1 (break f.1)))",
		},
		{
			Name:   "nested with two breaks",
			Src:    "for (1;1;1) { for (1;1;1) break; break; }",
			Expect: "(for f.0 1 1 1 ((for f.1 1 1 1 (break f.1)) (break f.0)))",
		},
		{
			Name:   "nested with a break first and then a dead loop",
			Src:    "for (1;1;1) { break; for (1;1;1) break; }",
			Expect: "(for f.0 1 1 1 ((break f.0) (for f.1 1 1 1 (break f.1))))",
		},
		{
			Name:   "continue",
			Src:    "for (1;1;1) continue;",
			Expect: "(for f.0 1 1 1 (continue f.0))",
		},
		{
			Name:   "nested with a single continue",
			Src:    "for (1;1;1) for (1;1;1) continue;",
			Expect: "(for f.0 1 1 1 (for f.1 1 1 1 (continue f.1)))",
		},
		{
			Name:   "nested with two continues",
			Src:    "for (1;1;1) { for (1;1;1) continue; continue; }",
			Expect: "(for f.0 1 1 1 ((for f.1 1 1 1 (continue f.1)) (continue f.0)))",
		},
		{
			Name:   "nested with a continue first and then a dead loop",
			Src:    "for (1;1;1) { continue; for (1;1;1) continue; }",
			Expect: "(for f.0 1 1 1 ((continue f.0) (for f.1 1 1 1 (continue f.1))))",
		},
		{
			Name:   "mixing continue and break in a single loop",
			Src:    "for (1;1;1) { continue; break; }",
			Expect: "(for f.0 1 1 1 ((continue f.0) (break f.0)))",
		},
	}

	check_stmt(t, tt)
}

func TestMixedLoopLabeling(t *testing.T) {
	tt := []unittest.NamedTestPair{
		{
			Name:   "while with do-while",
			Src:    "while (1) do break; while (1);",
			Expect: "(while w.0 1 (do-while d.1 (break d.1) 1))",
		},
		{
			Name:   "while with for",
			Src:    "while (1) for (1;1;1) break;",
			Expect: "(while w.0 1 (for f.1 1 1 1 (break f.1)))",
		},
		{
			Name:   "do-while with while",
			Src:    "do while (1) break; while (1);",
			Expect: "(do-while d.0 (while w.1 1 (break w.1)) 1)",
		},
		{
			Name:   "do-while with for",
			Src:    "do for (1;1;1) break; while (1);",
			Expect: "(do-while d.0 (for f.1 1 1 1 (break f.1)) 1)",
		},
		{
			Name:   "for with while",
			Src:    "for (1;1;1) while (1) break;",
			Expect: "(for f.0 1 1 1 (while w.1 1 (break w.1)))",
		},
		{
			Name:   "for with do-while",
			Src:    "for (1;1;1) do break; while (1);",
			Expect: "(for f.0 1 1 1 (do-while d.1 (break d.1) 1))",
		},
		{
			Name:   "while, for, do-while",
			Src:    "while (1) for (1;1;1) do break; while (1);",
			Expect: "(while w.0 1 (for f.1 1 1 1 (do-while d.2 (break d.2) 1)))",
		},
	}

	check_stmt(t, tt)
}
