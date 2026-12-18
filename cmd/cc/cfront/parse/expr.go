package parse

import (
	"fmt"

	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
	"cc260717/cmd/cc/util"
)

type Prec uint

const (
	LOWEST  Prec = iota
	COMMA        // , 							(left-to-right)
	ASSIGN       // = += -= etc.				(right-to-left)
	COND         // a ? 1 : 0					(left-to-right)
	OR           // ||							(left-to-right)
	AND          // &&							(left-to-right)
	BOR          // |							(left-to-right)
	BXOR         // ^							(left-to-right)
	BAND         // &							(left-to-right)
	EQ           // == !=						(left-to-right)
	ORDER        // < <= > >=					(left-to-right)
	SHIFT        // << >>						(left-to-right)
	SUM          // + -							(left-to-right)
	PRODUCT      // * / %						(left-to-right)
	PREFIX       // ++i --i +i -i !a ~a			(right-to-left)
	POSTFIX      // i++ i-- printf() a[] . ->	(left-to-right)
)

var prec = map[lex.Toktype]Prec{
	lex.INC:        POSTFIX,
	lex.DEC:        POSTFIX,
	lex.LPAREN:     POSTFIX,
	lex.LBRACKET:   POSTFIX,
	lex.DOT:        POSTFIX,
	lex.ARROW:      POSTFIX,
	lex.MUL:        PRODUCT,
	lex.DIV:        PRODUCT,
	lex.MOD:        PRODUCT,
	lex.ADD:        SUM,
	lex.SUB:        SUM,
	lex.LSHIFT:     SHIFT,
	lex.RSHIFT:     SHIFT,
	lex.GT:         ORDER,
	lex.LT:         ORDER,
	lex.GEQ:        ORDER,
	lex.LEQ:        ORDER,
	lex.EQ:         EQ,
	lex.NEQ:        EQ,
	lex.BAND:       BAND,
	lex.BXOR:       BXOR,
	lex.BOR:        BOR,
	lex.AND:        AND,
	lex.OR:         OR,
	lex.QMARK:      COND,
	lex.ASSIGN:     ASSIGN,
	lex.ADD_ASSIGN: ASSIGN,
	lex.SUB_ASSIGN: ASSIGN,
	lex.MUL_ASSIGN: ASSIGN,
	lex.DIV_ASSIGN: ASSIGN,
	lex.MOD_ASSIGN: ASSIGN,
	lex.RS_ASSIGN:  ASSIGN,
	lex.LS_ASSIGN:  ASSIGN,
	lex.BA_ASSIGN:  ASSIGN,
	lex.XO_ASSIGN:  ASSIGN,
	lex.BO_ASSIGN:  ASSIGN,
	lex.COMMA:      COMMA,
}

func (p *Parser) ParseExpr(currPrec Prec) ast.Expr {
	left := p.parsePrefix()

	if left == nil {
		return nil
	}

	for !p.is(lex.SCOLON) && currPrec < p.precn() {
		p.adv()

		switch p.peek() {
		case lex.ADD, lex.SUB, lex.MUL, lex.DIV, lex.MOD, lex.RSHIFT,
			lex.LSHIFT, lex.LT, lex.GT, lex.LEQ, lex.GEQ, lex.EQ,
			lex.NEQ, lex.BAND, lex.BXOR, lex.BOR, lex.AND, lex.OR, lex.DOT:
			left = p.parseInfixOperator(left)
		case lex.MOD_ASSIGN, lex.LS_ASSIGN, lex.RS_ASSIGN, lex.BO_ASSIGN,
			lex.BA_ASSIGN, lex.XO_ASSIGN, lex.DIV_ASSIGN, lex.ADD_ASSIGN,
			lex.SUB_ASSIGN, lex.MUL_ASSIGN, lex.ASSIGN:
			left = p.parseAssign(left)
		case lex.QMARK:
			left = p.parseTernaryOperator(left)
		case lex.LPAREN:
			left = p.parseFunctionCall(left)
		}
	}

	return left
}

func (p *Parser) parseInfixOperator(left ast.Expr) *ast.BinaryExpr {
	expr := &ast.BinaryExpr{
		Operator: p.peek(),
		Left:     left,
	}

	currPrec := p.prec()
	p.adv()

	if right := p.ParseExpr(currPrec); right == nil {
		return nil
	} else {
		expr.Right = right
	}

	return expr
}

func (p *Parser) parseAssign(left ast.Expr) *ast.AssignmentExpr {
	expr := ast.AssignmentExpr{
		Left: left,
	}

	// for now, enforce that assignment expr can only use =
	if ttype := p.peek(); ttype != lex.ASSIGN {
		util.Exit_with_println("assignment with operator other than = is WIP!")
	}
	p.adv()

	if right := p.ParseExpr(p.prec()); right == nil {
		return nil
	} else {
		expr.Right = right
	}

	return &expr
}

func (p *Parser) parseTernaryOperator(left ast.Expr) *ast.TernaryExpr {
	expr := &ast.TernaryExpr{
		Condition: left,
	}
	p.adv()

	if Then := p.ParseExpr(LOWEST); Then == nil {
		return nil
	} else {
		expr.Then = Then
	}
	p.adv()

	if !p.expect(lex.COLON) {
		return nil
	}
	p.adv()

	if Else := p.ParseExpr(p.prec()); Else == nil {
		return nil
	} else {
		expr.Else = Else
	}

	return expr
}

func (p *Parser) parseFunctionCall(left ast.Expr) *ast.FuncCallExpr {
	expr := ast.FuncCallExpr{}

	// for now, enforce that left must be a variable
	if left, ok := left.(*ast.VarExpr); !ok {
		return nil
	} else {
		expr.Name = left.Name
	}
	p.adv()

	args := []ast.Expr{}
	for !p.is(lex.RPAREN) && !p.is(lex.EOF) {
		if arg := p.ParseExpr(LOWEST); arg == nil {
			return nil
		} else {
			args = append(args, arg)
		}

		if !p.is(lex.COMMA) {
			p.adv()
			break
		} else {
			p.adv()
		}
	}
	expr.Args = args

	if !p.expect(lex.RPAREN) {
		return nil
	}

	return &expr
}

func (p *Parser) parsePrefix() ast.Expr {
	switch ttype := p.peek(); ttype {
	case lex.INT_CONST:
		return &ast.ConstantExpr{Value: p.curr.IntVal}
	case lex.IDENT:
		return &ast.VarExpr{Name: p.curr.Literal}
	case lex.DEC, lex.SUB, lex.BCOMP, lex.NOT:
		return p.parse_prefix_operator()
	case lex.LPAREN:
		p.adv()
		if inner := p.ParseExpr(LOWEST); inner == nil {
			return nil
		} else {
			p.adv()
			if !p.expect(lex.RPAREN) {
				return nil
			}
			return inner
		}
	default:
		tok := p.curr
		e := ParserError{
			File: tok.File,
			Line: tok.Line,
			Error: fmt.Errorf("expect primary expression, got %s",
				tok.Type.String()),
		}
		p.Err = append(p.Err, e)
		p.adv()
		return nil
	}
}

func (p *Parser) parse_prefix_operator() ast.Expr {
	expr := &ast.UnaryExpr{
		Operator: p.peek(),
	}
	p.adv()

	if right := p.ParseExpr(PREFIX); right == nil {
		return nil
	} else {
		expr.Expr = right
	}

	return expr
}

func (p *Parser) prec() Prec {
	return prec[p.curr.Type]
}
func (p *Parser) precn() Prec {
	return prec[p.next.Type]
}
