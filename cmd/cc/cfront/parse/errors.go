package parse

import "fmt"

type ParserErrorKind string

const (
	ERR_UNEXPECTED_TOKEN    = "unexpected token"
	ERR_EXPECT_PRIMARY_EXPR = "expect primary expression"
	ERR_INPUT_NOT_EXHAUSTED = "input not parsed completely"
)

type ParserError struct {
	File    string
	Col     int
	Line    int
	Kind    ParserErrorKind
	Message string
}

func (e *ParserError) Error() string {
	return fmt.Sprintf("%s:%d Parser error:%s %s",
		e.File, e.Line, e.Kind, e.Message)
}
