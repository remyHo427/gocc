package tacky

import (
	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
	"cc260717/cmd/cc/util"
	"strconv"
)

type TackyGenerator struct {
	ins      []Instruction
	count    int
	lblCount int
}

func New() TackyGenerator {
	return TackyGenerator{
		ins: []Instruction{},
	}
}

func (g *TackyGenerator) Generate(tree ast.Program) Program {
	return Program{
		FuncDef: g.generate_function(tree.FuncDef),
	}
}

func (g *TackyGenerator) generate_function(tree ast.FunctionDefinition) Function {
	g.clear()
	g.generate_block(*tree.Block)
	return Function{Name: tree.Name, Ins: g.ins}
}

func (g *TackyGenerator) generate_block(block ast.Block) {
	for _, item := range block.BlockItems {
		switch item.Type {
		case ast.DECL:
			g.generate_declaration(item.Decl)
		case ast.STMT:
			g.generate_instructions(item.Stmt)
		default:
			util.Exit_with_printf("unknown block item %v (%T)\n", item, item)
		}
	}
}

func (g *TackyGenerator) generate_declaration(decl ast.Decl) {
	switch t := decl.(type) {
	case *ast.VarDecl:
		if t.Init != nil {
			v := Variable{Name: t.Name}
			rhs := g.generate_value(t.Init)
			g.push(&Copy{Src: rhs, Dst: &v})
		}
	default:
		util.Exit_with_printf("unknown decl %v (%T)\n", t, t)
	}
}

func (g *TackyGenerator) generate_instructions(body ast.Stmt) {
	switch t := body.(type) {
	case *ast.ReturnStmt:
		g.push(&Return{Value: g.generate_value(t.Expr)})
	case *ast.ExprStmt:
		g.generate_value(t.Expr)
	case *ast.IfStmt:
		g.generate_if_stmt(*t)
	case *ast.CompoundStmt:
		g.generate_block(t.Block)
	case *ast.NullStmt:
		// do nothing
	case *ast.DoWhileStmt:
		g.generate_do_while_stmt(*t)
	case *ast.WhileStmt:
		g.generate_while_stmt(*t)
	case *ast.ForStmt:
		g.generate_for_stmt(*t)
	default:
		util.Exit_with_printf("unknown stmt %v (%T)\n", t, t)
	}
}

func (g *TackyGenerator) generate_if_stmt(stmt ast.IfStmt) {
	var end_label = g.new_label("if.end")
	var else_label = g.new_label("if.else")
	var condition = g.generate_value(stmt.Condition)

	if stmt.Else != nil {
		g.push(&JumpIfZero{Condition: condition, Target: else_label})
	} else {
		g.push(&JumpIfZero{Condition: condition, Target: end_label})
	}

	g.generate_instructions(stmt.Then)
	g.push(&Jump{Target: end_label})

	// generate else part if it exists
	if stmt.Else != nil {
		g.push_label(else_label)
		g.generate_instructions(stmt.Else)
	}

	g.push(&Label{Name: end_label})
}
func (g *TackyGenerator) generate_do_while_stmt(stmt ast.DoWhileStmt) {
	var start_label = g.new_label(stmt.Label)
	var continue_label = g.new_label(stmt.Label + ".c")
	var break_label = g.new_label(stmt.Label + ".b")

	g.push_label(start_label)
	g.generate_instructions(stmt.Body)
	g.push_label(continue_label)
	v := g.generate_value(stmt.Condition)
	g.push(&JumpIfNotZero{Condition: v, Target: start_label})
	g.push_label(break_label)
}
func (g *TackyGenerator) generate_while_stmt(stmt ast.WhileStmt) {
	var continue_label = g.new_label(stmt.Label + ".c")
	var break_label = g.new_label(stmt.Label + ".b")

	g.push_label(continue_label)
	cond := g.generate_value(stmt.Condition)
	g.push(&JumpIfZero{Condition: cond, Target: break_label})
	g.generate_instructions(stmt.Body)
	g.push(&Jump{Target: continue_label})
	g.push_label(break_label)
}
func (g *TackyGenerator) generate_for_stmt(stmt ast.ForStmt) {
	var start_label = g.new_label(stmt.Label)
	var continue_label = g.new_label(stmt.Label + ".c")
	var break_label = g.new_label(stmt.Label + ".b")

	// init
	g.generate_for_init_instructions(stmt.Init)

	g.push_label(start_label)
	// cond
	if stmt.Condition != nil {
		cond := g.generate_value(*stmt.Condition)
		g.push(&JumpIfZero{Condition: cond, Target: break_label})
	}

	// for body
	g.generate_instructions(stmt.Body)
	g.push_label(continue_label)

	// post
	if stmt.Post != nil {
		g.generate_value(*stmt.Post)
	}

	g.push_label(start_label)
	g.push_label(break_label)
}

func (g *TackyGenerator) generate_for_init_instructions(init ast.ForInit) {
	switch init.Type {
	case ast.FOR_INIT_NULL:
		// do nothing
	case ast.FOR_INIT_DECL:
		g.generate_declaration(ast.Decl(&init.InitDecl))
	case ast.FOR_INIT_EXPR:
		g.generate_value(init.InitExpr)
	default:
		util.Exit_with_printf("unknown ast.ForInit value %v", init.Type)
	}
}

func (g *TackyGenerator) generate_value(expr ast.Expr) Value {
	switch t := expr.(type) {
	case *ast.ConstantExpr:
		return &Constant{Value: int(t.Value)}
	case *ast.UnaryExpr:
		return g.generate_unary_expr_value(*t)
	case *ast.BinaryExpr:
		return g.generate_binary_expr_value(*t)
	case *ast.AssignmentExpr:
		rhs := g.generate_value(t.Right)
		lhs := g.generate_value(t.Left)
		g.push(&Copy{Src: rhs, Dst: lhs})
		return lhs
	case *ast.VarExpr:
		return &Variable{Name: t.Name}
	case *ast.TernaryExpr:
		return g.generate_ternary_expr_value(*t)
	case nil:
		// do nothing
		return nil
	default:
		util.Exit_with_printf("illegal state\n")
		return nil
	}
}

func (g *TackyGenerator) generate_ternary_expr_value(expr ast.TernaryExpr) Value {
	var condition = g.generate_value(expr.Condition)
	var end_label = g.new_label("tern.end")
	var e2_label = g.new_label("tern.end2")
	var result = &Variable{Name: g.new_tmp()}

	g.push(&JumpIfZero{Condition: condition, Target: e2_label})
	v1 := g.generate_value(expr.Then)
	g.push(&Copy{Src: v1, Dst: result})
	g.push(&Jump{Target: end_label})
	g.push_label(e2_label)
	v2 := g.generate_value(expr.Else)
	g.push(&Copy{Src: v2, Dst: result})
	g.push_label(end_label)

	return result
}

var unary_op_map = map[lex.Toktype]UnaryOpType{
	lex.BCOMP: COMPLEMENT,
	lex.SUB:   NEGATE,
	lex.NOT:   NOT,
}

func (g *TackyGenerator) generate_unary_expr_value(expr ast.UnaryExpr) Value {
	src := g.generate_value(expr.Expr)
	dst_name := g.new_tmp()
	dst := &Variable{dst_name}

	op, ok := unary_op_map[expr.Operator]
	if !ok {
		util.Exit_with_printf("unknown unary operator %v (%T)\n",
			expr.Operator, expr.Operator)
	}

	g.push(&Unary{op, src, dst})

	return dst
}

var binary_op_map = map[lex.Toktype]BinaryOpType{
	lex.ADD:    ADD,
	lex.SUB:    SUB,
	lex.MUL:    MUL,
	lex.DIV:    DIV,
	lex.MOD:    REM,
	lex.BAND:   BAND,
	lex.BOR:    BOR,
	lex.BXOR:   BXOR,
	lex.LSHIFT: LSHIFT,
	lex.RSHIFT: RSHIFT,
	lex.EQ:     EQ,
	lex.NEQ:    NEQ,
	lex.LT:     LT,
	lex.GT:     GT,
	lex.LEQ:    LEQ,
	lex.GEQ:    GEQ,
	lex.AND:    AND,
	lex.OR:     OR,
}

func (g *TackyGenerator) generate_binary_expr_value(expr ast.BinaryExpr) Value {
	switch op := binary_op_map[expr.Operator]; op {
	case ADD, SUB, MUL, DIV, REM, BAND, BOR,
		BXOR, LSHIFT, RSHIFT, EQ, NEQ, LT, GT,
		LEQ, GEQ:
		return g.generate_binary(op, expr)
	case AND:
		return g.generate_logical_and(expr)
	case OR:
		return g.generate_logical_or(expr)
	default:
		util.Exit_with_printf("unknown tacky operator %v\n", op)
		return nil
	}
}

func (g *TackyGenerator) generate_binary(op BinaryOpType, expr ast.BinaryExpr) Value {
	var v1 = g.generate_value(expr.Left)
	var v2 = g.generate_value(expr.Right)
	var dst = &Variable{g.new_tmp()}

	g.push(&Binary{op, v1, v2, dst})
	return dst
}
func (g *TackyGenerator) generate_logical_and(expr ast.BinaryExpr) Value {
	var if_false_label = g.new_label("and.false")
	var end_label = g.new_label("and.end")

	v1 := g.generate_value(expr.Left)
	g.push(&JumpIfZero{
		Condition: v1,
		Target:    if_false_label,
	})

	v2 := g.generate_value(expr.Right)
	g.push(&JumpIfZero{
		Condition: v2,
		Target:    if_false_label,
	})

	result := &Variable{Name: g.new_tmp()}
	g.push(&Copy{&Constant{1}, result})
	g.push(&Jump{Target: end_label})

	g.push_label(if_false_label)
	g.push(&Copy{&Constant{0}, result})

	g.push_label(end_label)

	return result
}
func (g *TackyGenerator) generate_logical_or(expr ast.BinaryExpr) Value {
	var if_true_label = g.new_label("or.true")
	var end_label = g.new_label("or.end")

	v1 := g.generate_value(expr.Left)
	g.push(&JumpIfNotZero{
		Condition: v1,
		Target:    if_true_label,
	})

	v2 := g.generate_value(expr.Right)
	g.push(&JumpIfNotZero{
		Condition: v2,
		Target:    if_true_label,
	})

	result := &Variable{Name: g.new_tmp()}
	g.push(&Copy{&Constant{0}, result})
	g.push(&Jump{Target: end_label})

	g.push_label(if_true_label)
	g.push(&Copy{&Constant{1}, result})

	g.push_label(end_label)

	return result
}

func (g *TackyGenerator) clear() {
	g.ins = []Instruction{}
}
func (g *TackyGenerator) push(ins Instruction) {
	g.ins = append(g.ins, ins)
}
func (g *TackyGenerator) push_label(name string) {
	g.ins = append(g.ins, &Label{Name: name})
}
func (g *TackyGenerator) new_tmp() string {
	ns := "tmp." + strconv.Itoa(g.count)
	g.count++
	return ns
}
func (g *TackyGenerator) new_label(s string) string {
	ns := "lb." + s + "." + strconv.Itoa(g.lblCount)
	g.lblCount++
	return ns
}
