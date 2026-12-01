package semantics

import (
	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/util"
)

func (c *Checker) label_loops(program ast.Program) ast.Program {
	var currentLabel string

	return ast.Program{
		FuncDef: ast.FunctionDefinition{
			Block: ast.Block{
				BlockItems: c.label_blocks(
					program.FuncDef.Block.BlockItems,
					currentLabel,
				),
			},
		},
	}
}

func (c *Checker) label_blocks(blocks []ast.BlockItem, currentLabel string) []ast.BlockItem {
	result := []ast.BlockItem{}

	for _, item := range blocks {
		result = append(result, *c.label_block_item(item, currentLabel))
	}

	return result
}

func (c *Checker) label_block_item(item ast.BlockItem, currentLabel string) *ast.BlockItem {
	switch item.Type {
	case ast.DECL:
		return &item
	case ast.STMT:
		return &ast.BlockItem{
			Type: ast.STMT,
			Stmt: c.label_stmt(item.Stmt, currentLabel),
		}
	default:
		util.Exit_with_printf("unknown block item type\n")
		return nil
	}
}

func (c *Checker) label_stmt(stmt ast.Stmt, currentLabel string) ast.Stmt {
	switch t := stmt.(type) {
	case *ast.ReturnStmt:
		return t
	case *ast.ExprStmt:
		return t
	case *ast.NullStmt:
		return t
	case *ast.IfStmt:
		return c.annotate_stmt(t, currentLabel)
	case *ast.CompoundStmt:
		return c.annotate_stmt(t, currentLabel)
	case *ast.BreakStmt:
		if currentLabel == "" {
			util.Exit_with_println("break statement outside of loop")
			return nil
		} else {
			return c.annotate_stmt(t, currentLabel)
		}
	case *ast.ContinueStmt:
		if currentLabel == "" {
			util.Exit_with_println("continue statement outside of loop")
			return nil
		} else {
			return c.annotate_stmt(t, currentLabel)
		}
	case *ast.WhileStmt:
		new_label := c.make_label("while")
		labeled_body := c.label_stmt(t.Body, new_label)
		labeled_stmt := ast.WhileStmt{
			Condition: t.Condition,
			Body:      labeled_body,
		}
		return c.annotate_stmt(&labeled_stmt, new_label)
	case *ast.DoWhileStmt:
		new_label := c.make_label("do")
		labeled_body := c.label_stmt(t.Body, new_label)
		labeled_stmt := ast.DoWhileStmt{
			Condition: t.Condition,
			Body:      labeled_body,
		}
		return c.annotate_stmt(&labeled_stmt, new_label)
	case *ast.ForStmt:
		new_label := c.make_label("for")
		labeled_body := c.label_stmt(t.Body, new_label)
		labeled_stmt := ast.ForStmt{
			Init:      t.Init,
			Condition: t.Condition,
			Post:      t.Post,
			Body:      labeled_body,
		}
		return c.annotate_stmt(&labeled_stmt, new_label)
	case nil:
		// do nothing
		return nil
	default:
		util.Exit_with_printf("unknown stmt %v (%T)\n", t, t)
		return nil
	}
}

func (c *Checker) annotate_stmt(stmt ast.Stmt, currentLabel string) ast.Stmt {
	switch t := stmt.(type) {
	case *ast.ReturnStmt:
		return t
	case *ast.ExprStmt:
		return t
	case *ast.NullStmt:
		return t
	case *ast.IfStmt:
		return &ast.IfStmt{
			Condition: t.Condition,
			Then:      c.annotate_stmt(t.Then, currentLabel),
			Else:      c.annotate_stmt(t.Else, currentLabel),
		}
	case *ast.CompoundStmt:
		return &ast.CompoundStmt{
			Block: ast.Block{
				BlockItems: c.label_blocks(t.Block.BlockItems, currentLabel),
			},
		}
	case *ast.BreakStmt:
		return &ast.BreakStmt{
			Label: currentLabel,
		}
	case *ast.ContinueStmt:
		return &ast.ContinueStmt{
			Label: currentLabel,
		}
	case *ast.WhileStmt:
		return &ast.WhileStmt{
			Condition: t.Condition,
			Body:      c.annotate_stmt(t.Body, currentLabel),
		}
	case *ast.DoWhileStmt:
		return &ast.DoWhileStmt{
			Body:      c.annotate_stmt(t.Body, currentLabel),
			Condition: t.Condition,
		}
	case *ast.ForStmt:
		return &ast.ForStmt{
			Init:      t.Init,
			Condition: t.Condition,
			Post:      t.Post,
			Body:      c.annotate_stmt(t.Body, currentLabel),
		}
	case nil:
		// do nothing
		return nil
	default:
		util.Exit_with_printf("unknown stmt %v (%T)\n", t, t)
		return nil
	}
}
