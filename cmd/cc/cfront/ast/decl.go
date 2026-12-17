package ast

import (
	"cc260717/internal/node"
	"fmt"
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
	params := fmt.Sprintf("(%s)", strings.Join(d.Params, " "))
	if d.Body == nil {
		return node.RecJoin("func-decl", d.Name, params)
	} else {
		return node.RecJoin("func-def", d.Name, params, d.Body)
	}
}
