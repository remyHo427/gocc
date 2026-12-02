package ast

import (
	"fmt"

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
	return fmt.Sprintf("%d", e.Value)
}

type UnaryExpr struct {
	Operator lex.Toktype
	Expr     Expr
}

func (e *UnaryExpr) String() string {
	return node.ToSExpression("unary", e.Operator, e.Expr)
}

type BinaryExpr struct {
	Operator lex.Toktype
	Left     Expr
	Right    Expr
}

func (e *BinaryExpr) String() string {
	return node.ToSExpression("binary", e.Operator, e.Left, e.Right)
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
	return node.ToSExpression("assign", e.Left, e.Right)
}

type TernaryExpr struct {
	Condition Expr
	Then      Expr
	Else      Expr
}

func (e *TernaryExpr) String() string {
	return node.ToSExpression("ternary", e.Condition, e.Then, e.Else)
}
