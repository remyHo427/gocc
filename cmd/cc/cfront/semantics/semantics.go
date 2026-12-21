package semantics

import (
	"fmt"
	"os"
	"strconv"

	"cc260717/cmd/cc/cfront/ast"
	"cc260717/internal/error_handler"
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
	error_handler.BaseErrorHandler
}

func New() Checker {
	return Checker{
		BaseErrorHandler: *error_handler.New(),
	}
}

func (c *Checker) Check(tree ast.Program) ast.Program {
	p := c.resolve(tree)
	if errors, has := c.GetErrors(); has {
		for _, err := range errors {
			fmt.Fprintln(os.Stderr, err.Error())
		}
		os.Exit(1)
		return ast.Program{}
	}

	p = c.label_loops(p)
	if errors, has := c.GetErrors(); has {
		for _, err := range errors {
			fmt.Fprintln(os.Stderr, err.Error())
		}
		os.Exit(1)
		return ast.Program{}
	}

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
func (c *Checker) error(kind SemanticErrorKind, msg string) {
	c.AddError(&SemanticError{
		Kind:    kind,
		Message: msg,
	})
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
