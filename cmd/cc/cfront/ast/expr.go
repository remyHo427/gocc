package ast

import (
	"strconv"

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
	return node.Join(true, "unary", e.Operator, e.Expr)
}

type BinaryExpr struct {
	Operator lex.Toktype
	Left     Expr
	Right    Expr
}

func (e *BinaryExpr) String() string {
	return node.Join(true, "binary", e.Operator, e.Left, e.Right)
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
	return node.Join(true, "assign", e.Left, e.Right)
}

type TernaryExpr struct {
	Condition Expr
	Then      Expr
	Else      Expr
}

func (e *TernaryExpr) String() string {
	return node.Join(true, "ternary", e.Condition, e.Then, e.Else)
}
