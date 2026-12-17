package ast

import (
	"cc260717/internal/node"
	"strings"
)

type Decl interface {
	node.Node
}

type VarDecl struct {
	Name string
	Init Expr
}

func (d *VarDecl) String() string {
	if d.Init == nil {
		return node.RecJoin("declaration", d.Name)
	} else {
		return node.RecJoin("declaration", d.Name, d.Init)
	}
}

type FuncDecl struct {
	Name   string
	Params []string
	Body   *Block
}

func (d *FuncDecl) String() string {
	if d.Body == nil {
		return node.Join("func-decl", d.Name, strings.Join(d.Params, " "))
	} else {
		return node.Join("func-def", d.Name, strings.Join(d.Params, " "), d.Body)
	}
}
