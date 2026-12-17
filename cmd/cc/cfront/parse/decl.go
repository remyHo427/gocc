package parse

import (
	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
)

func (p *Parser) ParseBlockItem() *ast.BlockItem {
	item := ast.BlockItem{}

	switch p.peek() {
	case lex.INT:
		if decl := p.ParseDecl(); decl != nil {
			item.Type = ast.DECL
			item.Decl = decl
			return &item
		} else {
			return nil
		}
	default:
		if stmt := p.ParseStmt(); stmt != nil {
			item.Type = ast.STMT
			item.Stmt = stmt
			return &item
		} else {
			return nil
		}
	}
}
func (p *Parser) ParseBlockItems() []ast.BlockItem {
	items := []ast.BlockItem{}

	for !p.is(lex.EOF) && !p.is(lex.RBRACE) {
		if b := p.ParseBlockItem(); b == nil {
			for !p.is(lex.SCOLON) && !p.is(lex.EOF) {
				p.adv()
			}
			p.adv()
		} else {
			items = append(items, *b)
		}
	}

	return items
}

func (p *Parser) ParseDecl() ast.Decl {
	if !p.expect(lex.INT) {
		return nil
	}
	p.adv()

	if !p.expect(lex.IDENT) {
		return nil
	}
	id := p.curr.Literal
	p.adv()

	if p.is(lex.LPAREN) {
		p.adv()
		return p.parse_func_decl(id)
	}

	return p.parse_var_decl_partial(id)
}

func (p *Parser) parse_func_decl(id string) *ast.FuncDecl {
	params := p.parse_param_list()
	if params == nil {
		return nil
	}

	if !p.expect(lex.RPAREN) {
		return nil
	}
	p.adv()

	if p.is(lex.SCOLON) {
		return &ast.FuncDecl{
			Name:   id,
			Params: params,
			Body:   nil,
		}
	}

	if block := p.ParseBlock(); block == nil {
		return nil
	} else {
		return &ast.FuncDecl{
			Name:   id,
			Params: params,
			Body:   block,
		}
	}
}
func (p *Parser) parse_param_list() []string {
	if p.is(lex.VOID) {
		p.adv()
		return []string{}
	}
	ids := []string{}
	for {
		if !p.expect(lex.INT) {
			return nil
		}
		p.adv()
		if !p.expect(lex.IDENT) {
			return nil
		}
		ids = append(ids, p.curr.Literal)
		p.adv()

		if !p.is(lex.COMMA) {
			break
		}
		p.adv()
	}

	return ids
}

func (p *Parser) parse_var_decl_partial(id string) *ast.VarDecl {
	decl := ast.VarDecl{
		Name: id,
	}

	if p.is(lex.SCOLON) {
		p.adv()
		decl.Init = nil
		return &decl
	}

	if !p.expect(lex.ASSIGN) {
		return nil
	}
	p.adv()

	init := p.ParseExpr(LOWEST)
	if init == nil {
		return nil
	}
	p.adv()

	if !p.expect(lex.SCOLON) {
		return nil
	}
	p.adv()

	decl.Init = init
	return &decl
}

func (p *Parser) parse_var_decl() *ast.VarDecl {
	decl := ast.VarDecl{}

	// vtype := p.curr.Type
	if !p.expect(lex.INT) {
		return nil
	}
	p.adv()

	if !p.expect(lex.IDENT) {
		return nil
	}
	decl.Name = p.curr.Literal
	p.adv()

	if p.is(lex.SCOLON) {
		p.adv()
		decl.Init = nil
		return &decl
	}

	if !p.expect(lex.ASSIGN) {
		return nil
	}
	p.adv()

	init := p.ParseExpr(LOWEST)
	if init == nil {
		return nil
	}
	p.adv()

	if !p.expect(lex.SCOLON) {
		return nil
	}
	p.adv()

	decl.Init = init
	return &decl
}
