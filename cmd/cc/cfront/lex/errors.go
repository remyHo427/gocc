package lex

import "fmt"

type LexerErrorKind string

const (
	ERR_INVALID_CHARACTER   LexerErrorKind = "invalid character"
	ERR_INVALID_INT_LITERAL LexerErrorKind = "invalid integer literal"
)

type LexerError struct {
	File    string
	Col     int
	Line    int
	Kind    LexerErrorKind
	Message string
}

func (e *LexerError) Error() string {
	return fmt.Sprintf("%s:%d Lexer error:%s %s",
		e.File, e.Line, e.Kind, e.Message)
}
