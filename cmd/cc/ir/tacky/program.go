package tacky

import "cc260717/internal/node"

type Program struct {
	FuncDef Function
}

func (n *Program) String() string {
	return node.Join(false, "program", n.FuncDef)
}

type Function struct {
	Name string
	Ins  []Instruction
}

func (n *Function) String() string {
	return node.Join(false, "function", n.Name, n.Ins)
}
