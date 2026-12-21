package semantics

import (
	"strconv"

	"cc260717/cmd/cc/cfront/ast"
)

type Store map[string]Symbol
type Symbol struct {
	name             string
	fromCurrentBlock bool
	hasLinkage       bool
}
type Checker struct {
	count    int
	lblCount int
}

func New() Checker {
	return Checker{}
}

func (c *Checker) Check(tree ast.Program) ast.Program {
	p := c.resolve(tree)
	p = c.label_loops(p)

	return p
}

func (c *Checker) make_temporary(s string) string {
	ns := s + "." + strconv.Itoa(c.count)
	c.count++
	return ns
}
func (c *Checker) make_label(s string) string {
	ns := s + "." + strconv.Itoa(c.lblCount)
	c.lblCount++
	return ns
}
func (s Store) copy() Store {
	ns := Store{}

	for k, v := range s {
		ns[k] = Symbol{
			fromCurrentBlock: false,
			name:             v.name,
		}
	}

	return ns
}
