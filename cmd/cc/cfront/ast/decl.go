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
	if d.Init == nil {
		return node.RecJoin("declaration", d.Name)
	} else {
		return node.RecJoin("declaration", d.Name, d.Init)
	}
}
