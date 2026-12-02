package ast

import "cc260717/internal/node"

type Decl interface {
	node.Node
}

type Declaration struct {
	Name string
	Init Expr
}

func (d *Declaration) String() string {
	return node.Join(true, "declaration", d.Name, d.Init)
}
