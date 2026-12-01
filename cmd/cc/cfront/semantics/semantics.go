package semantics

import (
	"fmt"

	"cc260717/cmd/cc/cfront/ast"
)

type Store map[string]Symbol
type Symbol struct {
	name             string
	fromCurrentBlock bool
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
	ns := fmt.Sprintf("%s.%d", s, c.count)
	c.count++
	return ns
}
func (c *Checker) make_label(s string) string {
	ns := fmt.Sprintf("%s.%d", s, c.lblCount)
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
