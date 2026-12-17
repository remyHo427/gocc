package ast

import (
	"strconv"
	"strings"

	"cc260717/cmd/cc/cfront/lex"
	"cc260717/internal/node"
)

type Expr interface {
	node.Node
}

type ConstantExpr struct {
	Value int64
}

func (e *ConstantExpr) String() string {
	return strconv.FormatInt(e.Value, 10)
}

type UnaryExpr struct {
	Operator lex.Toktype
	Expr     Expr
}

func (e *UnaryExpr) String() string {
	return node.RecJoin("unary", e.Operator, e.Expr)
}

type BinaryExpr struct {
	Operator lex.Toktype
	Left     Expr
	Right    Expr
}

func (e *BinaryExpr) String() string {
	return node.RecJoin("binary", e.Operator, e.Left, e.Right)
}

type VarExpr struct {
	Name string
}

func (e *VarExpr) String() string {
	return e.Name
}

type AssignmentExpr struct {
	Left  Expr
	Right Expr
}

func (e *AssignmentExpr) String() string {
	return node.RecJoin("assign", e.Left, e.Right)
}

type TernaryExpr struct {
	Condition Expr
	Then      Expr
	Else      Expr
}

func (e *TernaryExpr) String() string {
	return node.RecJoin("ternary", e.Condition, e.Then, e.Else)
}

type FuncCallExpr struct {
	Name string
	Args []Expr
}

func (e *FuncCallExpr) String() string {
	if len(e.Args) == 0 {
		return node.RecJoin("func-call", e.Name)
	}

	args_str := []string{}

	for _, a := range e.Args {
		args_str = append(args_str, a.String())
	}

	return node.RecJoin("func-call", e.Name, strings.Join(args_str, " "))
}
