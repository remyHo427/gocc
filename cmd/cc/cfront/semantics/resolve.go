package semantics

import (
	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/util"
)

func (c *Checker) resolve(program ast.Program) ast.Program {
	store := map[string]Symbol{}
	return ast.Program{
		FuncDef: ast.FunctionDefinition{
			Name:  program.FuncDef.Name,
			Block: c.resolve_block(*program.FuncDef.Block, store),
		},
	}
}
func (c *Checker) resolve_block(block ast.Block, s Store) *ast.Block {
	return &ast.Block{BlockItems: c.resolve_blocks(block.BlockItems, s)}
}

func (c *Checker) resolve_blocks(blocks []ast.BlockItem, s Store) []ast.BlockItem {
	result := []ast.BlockItem{}

	for _, item := range blocks {
		result = append(result, *c.resolve_block_item(item, s))
	}

	return result
}

func (c *Checker) resolve_block_item(item ast.BlockItem, s Store) *ast.BlockItem {
	result := ast.BlockItem{
		Type: item.Type,
	}

	switch item.Type {
	case ast.DECL:
		result.Decl = c.resolve_decl(item.Decl, s)
	case ast.STMT:
		result.Stmt = c.resolve_stmt(item.Stmt, s)
	default:
		util.Exit_with_printf("unknown block item type\n")
		return nil
	}

	return &result
}

func (c *Checker) resolve_decl(decl ast.Decl, s Store) ast.Decl {
	switch t := decl.(type) {
	case *ast.VarDecl:
		return c.resolve_var_decl(*t, s)
	case *ast.FuncDecl:
		return c.resolve_func_decl(*t, s)
	default:
		util.Exit_with_printf("unknown decl %v (%T)", t, t)
		return nil
	}
}

func (c *Checker) resolve_var_decl(decl ast.VarDecl, s Store) *ast.VarDecl {
	if sym, ok := s[decl.Name]; ok && sym.fromCurrentBlock {
		util.Exit_with_printf("variable %s is already declared!\n", decl.Name)
		return nil
	}

	result := ast.VarDecl{}
	unique_name := c.make_temporary(decl.Name)
	s[decl.Name] = Symbol{
		name:             unique_name,
		fromCurrentBlock: true,
	}
	result.Name = unique_name

	if decl.Init == nil {
		return &result
	}
	result.Init = c.resolve_expr(decl.Init, s)

	return &result
}

func (c *Checker) resolve_func_decl(decl ast.FuncDecl, s Store) *ast.FuncDecl {
	if sym, ok := s[decl.Name]; ok && sym.fromCurrentBlock && !sym.hasLinkage {
		util.Exit_with_printf("function %s is already declared!\n", decl.Name)
		return nil
	}

	s[decl.Name] = Symbol{
		name:             decl.Name,
		fromCurrentBlock: true,
		hasLinkage:       true,
	}

	inner := s.copy()
	new_params := []string{}
	for _, param := range decl.Params {
		new_params = append(new_params, c.resolve_param(param, inner))
	}

	var new_body *ast.Block
	if decl.Body != nil {
		new_body = c.resolve_block(*decl.Body, s)
	}

	return &ast.FuncDecl{
		Name:   decl.Name,
		Params: new_params,
		Body:   new_body,
	}
}

func (c *Checker) resolve_param(param string, s Store) string {
	if sym, ok := s[param]; ok && sym.fromCurrentBlock {
		util.Exit_with_printf("function parameter %s is already declared!\n",
			param)
	}

	unique_name := c.make_temporary(param)
	s[unique_name] = Symbol{
		name:             unique_name,
		fromCurrentBlock: true,
	}

	return unique_name
}

func (c *Checker) resolve_stmt(stmt ast.Stmt, s Store) ast.Stmt {
	switch t := stmt.(type) {
	case *ast.ReturnStmt:
		return &ast.ReturnStmt{Expr: c.resolve_expr(t.Expr, s)}
	case *ast.ExprStmt:
		return &ast.ExprStmt{Expr: c.resolve_expr(t.Expr, s)}
	case *ast.NullStmt:
		return t
	case *ast.IfStmt:
		return &ast.IfStmt{
			Condition: c.resolve_expr(t.Condition, s),
			Then:      c.resolve_stmt(t.Then, s),
			Else:      c.resolve_stmt(t.Else, s),
		}
	case *ast.CompoundStmt:
		return &ast.CompoundStmt{
			Block: ast.Block{
				BlockItems: c.resolve_blocks(t.Block.BlockItems, s.copy()),
			},
		}
	case *ast.BreakStmt:
		return t
	case *ast.ContinueStmt:
		return t
	case *ast.WhileStmt:
		return &ast.WhileStmt{
			Condition: c.resolve_expr(t.Condition, s),
			Body:      c.resolve_stmt(t.Body, s),
		}
	case *ast.DoWhileStmt:
		return &ast.DoWhileStmt{
			Body:      c.resolve_stmt(t.Body, s),
			Condition: c.resolve_expr(t.Condition, s),
		}
	case *ast.ForStmt:
		ns := s.copy()

		for_stmt := ast.ForStmt{}
		if init := c.resolve_for_init(t.Init, ns); init != nil {
			for_stmt.Init = *init
		}

		if cond := c.resolve_optional_expr(t.Condition, ns); cond != nil {
			for_stmt.Condition = &cond
		}
		if post := c.resolve_optional_expr(t.Post, ns); post != nil {
			for_stmt.Post = &post
		}
		for_stmt.Body = c.resolve_stmt(t.Body, ns)

		return &for_stmt
	case nil:
		// do nothing
		return nil
	default:
		util.Exit_with_printf("unknown stmt %v (%T)\n", t, t)
		return nil
	}
}

func (c *Checker) resolve_for_init(init ast.ForInit, s Store) *ast.ForInit {
	switch init.Type {
	case ast.FOR_INIT_DECL:
		return &ast.ForInit{
			Type:     ast.FOR_INIT_DECL,
			InitDecl: *c.resolve_var_decl(init.InitDecl, s),
		}
	case ast.FOR_INIT_EXPR:
		return &ast.ForInit{
			Type:     ast.FOR_INIT_EXPR,
			InitExpr: c.resolve_expr(init.InitExpr, s),
		}
	case ast.FOR_INIT_NULL:
		return &ast.ForInit{}
	default:
		util.Exit_with_printf("unknown for init, %v (%T)\n", init, init)
		return nil
	}
}

func (c *Checker) resolve_optional_expr(expr *ast.Expr, s Store) ast.Expr {
	if expr == nil {
		return nil
	} else {
		return c.resolve_expr(*expr, s)
	}
}

func (c *Checker) resolve_expr(expr ast.Expr, s Store) ast.Expr {
	switch t := expr.(type) {
	case *ast.ConstantExpr:
		return &ast.ConstantExpr{Value: t.Value}
	case *ast.AssignmentExpr:
		if _, ok := t.Left.(*ast.VarExpr); !ok {
			util.Exit_with_printf("Invalid lvalue!, got %v (%T)\n", t, t)
			return nil
		} else {
			return &ast.AssignmentExpr{
				Left:  c.resolve_expr(t.Left, s),
				Right: c.resolve_expr(t.Right, s),
			}
		}
	case *ast.VarExpr:
		if sym, ok := s[t.Name]; !ok {
			util.Exit_with_printf("Undeclared variable! got %v (%T)\n",
				t.Name, t.Name)
			return nil
		} else {
			return &ast.VarExpr{Name: sym.name}
		}
	case *ast.BinaryExpr:
		return &ast.BinaryExpr{
			Operator: t.Operator,
			Left:     c.resolve_expr(t.Left, s),
			Right:    c.resolve_expr(t.Right, s),
		}
	case *ast.UnaryExpr:
		return &ast.UnaryExpr{
			Operator: t.Operator,
			Expr:     c.resolve_expr(t.Expr, s),
		}
	case *ast.TernaryExpr:
		return &ast.TernaryExpr{
			Condition: c.resolve_expr(t.Condition, s),
			Then:      c.resolve_expr(t.Then, s),
			Else:      c.resolve_expr(t.Else, s),
		}
	case *ast.FuncCallExpr:
		if sym, ok := s[t.Name]; !ok {
			util.Exit_with_printf("Undeclared function! got %v (%T)\n",
				t.Name, t.Name)
			return nil
		} else {
			newArgs := []ast.Expr{}
			for _, arg := range t.Args {
				newArgs = append(newArgs, c.resolve_expr(arg, s))
			}
			return &ast.FuncCallExpr{
				Name: sym.name,
				Args: newArgs,
			}
		}
	case nil:
		// do nothing
		return nil
	default:
		util.Exit_with_printf("unknown expr %v (%T)\n", expr, expr)
		return nil
	}
}
