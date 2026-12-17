package tacky

import "cc260717/internal/node"

type Program struct {
	FuncDef Function
}

func (n *Program) String() string {
	return node.Join("program", n.FuncDef)
}

type Function struct {
	Name string
	Ins  []Instruction
}

func (n *Function) String() string {
	return node.Join("function", n.Name, n.Ins)
}
