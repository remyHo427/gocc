package semantics

import "fmt"

type SemanticErrorKind string

const (
	ERR_VARIABLE_REDECLARED   SemanticErrorKind = "variable redeclared"
	ERR_FUNC_REDECLARED       SemanticErrorKind = "function redeclared"
	ERR_FUNC_PARAM_REDECLARED SemanticErrorKind = "function parameter redeclared"
	ERR_INVALID_LVALUE        SemanticErrorKind = "invalid lvalue"
	ERR_UNDECLARED_VARIABLE   SemanticErrorKind = "undeclared variable"
	ERR_UNDECLARED_FUNCTION   SemanticErrorKind = "undeclared function"
	ERR_BREAK_OUTSIDE_LOOP    SemanticErrorKind = "break statement outside of loop"
	ERR_CONTINUE_OUTSIDE_LOOP SemanticErrorKind = "continue statement outside of loop"
)

type SemanticError struct {
	Kind    SemanticErrorKind
	Message string
}

func (e *SemanticError) Error() string {
	return fmt.Sprintf("error: %s %s",
		e.Kind, e.Message)
}
