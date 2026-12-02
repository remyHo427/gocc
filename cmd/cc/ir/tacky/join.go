package tacky

import (
	"cc260717/cmd/cc/util"
)

func (op UnaryOpType) String() string {
	var strmap = map[UnaryOpType]string{
		NEGATE:     "-",
		COMPLEMENT: "~",
		NOT:        "!",
	}

	s, ok := strmap[op]
	if !ok {
		util.Exit_with_printf(
			"UnaryOpType %d doesn't have a corresponding string\n", op)
	}

	return s
}
func (op BinaryOpType) String() string {
	var strmap = map[BinaryOpType]string{
		ADD:    "+",
		SUB:    "-",
		MUL:    "*",
		DIV:    "/",
		REM:    "%",
		BAND:   "&",
		BOR:    "|",
		BXOR:   "^",
		LSHIFT: "<<",
		RSHIFT: ">>",
		EQ:     "==",
		NEQ:    "!=",
		LT:     "<",
		GT:     ">",
		LEQ:    "<=",
		GEQ:    ">=",
		AND:    "&&",
		OR:     "||",
	}

	s, ok := strmap[op]
	if !ok {
		util.Exit_with_printf(
			"BinaryOpType %d doesn't have a corresponding string\n", op)
	}

	return s
}
