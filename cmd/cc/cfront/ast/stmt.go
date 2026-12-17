package ast

import (
	"cc260717/cmd/cc/util"
	"cc260717/internal/node"
)

type Stmt interface {
	node.Node
}

type ReturnStmt struct {
	Expr Expr
}

func (s *ReturnStmt) String() string {
	return node.RecJoin("return", s.Expr)
}

type ExprStmt struct {
	Expr Expr
}

func (s *ExprStmt) String() string {
	return s.Expr.String()
}

type NullStmt struct{}

func (s *NullStmt) String() string {
	return node.RecJoin("null")
}

type IfStmt struct {
	Condition Expr
	Then      Stmt
	Else      Stmt
}

func (s *IfStmt) String() string {
	if s.Else == nil {
		return node.RecJoin("if", s.Condition, s.Then)
	} else {
		return node.RecJoin("if", s.Condition, s.Then, s.Else)
	}
}

type CompoundStmt struct {
	Block Block
}

func (s *CompoundStmt) String() string {
	return node.RecJoin(s.Block.String())
}

type BreakStmt struct {
	Label string
}

func (s *BreakStmt) String() string {
	if s.Label != "" {
		return node.RecJoin("break", s.Label)
	} else {
		return node.RecJoin("break")
	}
}

type ContinueStmt struct {
	Label string
}

func (s *ContinueStmt) String() string {
	if s.Label != "" {
		return node.RecJoin("continue", s.Label)
	} else {
		return node.RecJoin("continue")
	}
}

type WhileStmt struct {
	Label     string
	Condition Expr
	Body      Stmt
}

func (s *WhileStmt) String() string {
	if s.Label != "" {
		return node.RecJoin("while", s.Label, s.Condition, s.Body)
	} else {
		return node.RecJoin("while", s.Condition, s.Body)
	}
}

type DoWhileStmt struct {
	Label     string
	Body      Stmt
	Condition Expr
}

func (s *DoWhileStmt) String() string {
	if s.Label != "" {
		return node.RecJoin("do-while", s.Label, s.Body, s.Condition)
	} else {
		return node.RecJoin("do-while", s.Body, s.Condition)
	}
}

type ForStmt struct {
	Label     string
	Init      ForInit
	Condition *Expr
	Post      *Expr
	Body      Stmt
}

func (s *ForStmt) String() string {
	var cond, post string

	if s.Condition == nil {
		cond = "(null)"
	} else {
		cond = (*s.Condition).String()
	}
	if s.Post == nil {
		post = "(null)"
	} else {
		post = (*s.Post).String()
	}

	if s.Label != "" {
		return node.RecJoin("for", s.Label, s.Init.String(), cond, post, s.Body)
	} else {
		return node.RecJoin("for", s.Init.String(), cond, post, s.Body)
	}
}

type ForInitType int

const (
	FOR_INIT_NULL ForInitType = iota
	FOR_INIT_DECL
	FOR_INIT_EXPR
)

type ForInit struct {
	Type     ForInitType
	InitDecl VarDecl
	InitExpr Expr
}

func (s *ForInit) String() string {
	switch s.Type {
	case FOR_INIT_DECL:
		return s.InitDecl.String()
	case FOR_INIT_EXPR:
		return s.InitExpr.String()
	case FOR_INIT_NULL:
		return "(null)"
	default:
		util.Exit_with_println("unknown ForInit type")
		return ""
	}
}
