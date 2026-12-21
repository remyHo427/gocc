package parse

import (
	"fmt"

	"cc260717/cmd/cc/cfront/ast"
	"cc260717/cmd/cc/cfront/lex"
	"cc260717/internal/error_handler"
)

type Parser struct {
	curr lex.Token
	next lex.Token
	tp   int
	toks []lex.Token
	error_handler.BaseErrorHandler
}

func New(toks []lex.Token) *Parser {
	p := &Parser{
		toks:             toks,
		BaseErrorHandler: *error_handler.New(),
	}

	p.adv()
	p.adv()

	return p
}

func (p *Parser) Parse() ast.Program {
	var program ast.Program

	func_def := p.parse_function_definition()
	if func_def == nil {
		return ast.Program{}
	}
	program.FuncDef = *func_def

	if !p.expect(lex.EOF) {
		return ast.Program{}
	}

	return program
}

func (p *Parser) parse_function_definition() *ast.FunctionDefinition {
	if !p.expect(lex.INT) {
		return nil
	}
	p.adv()

	if !p.expect(lex.IDENT) {
		return nil
	}
	id := p.curr.Literal
	p.adv()

	if !p.expect(lex.LPAREN) {
		return nil
	}
	p.adv()
	if !p.expect(lex.VOID) {
		return nil
	}
	p.adv()
	if !p.expect(lex.RPAREN) {
		return nil
	}
	p.adv()

	block, ok := p.ParseBlock()
	if !ok {
		return nil
	}

	return &ast.FunctionDefinition{
		Name:  id,
		Block: block,
	}
}
func (p *Parser) ParseBlock() (*ast.Block, bool) {
	var block ast.Block

	if !p.expect(lex.LBRACE) {
		return nil, false
	}
	p.adv()

	block.BlockItems = p.ParseBlockItems()
	if !p.expect(lex.RBRACE) {
		return nil, false
	}
	p.adv()

	return &block, true
}

func (p *Parser) peek() lex.Toktype {
	return p.curr.Type
}
func (p *Parser) is(ttype lex.Toktype) bool {
	return p.curr.Type == ttype
}
func (p *Parser) adv() {
	p.curr = p.next
	p.next = p.pop()
}
func (p *Parser) pop() lex.Token {
	if p.tp < len(p.toks) {
		tok := p.toks[p.tp]
		p.tp++
		return tok
	} else {
		return lex.EOFTOK
	}
}
func (p *Parser) expect(ttype lex.Toktype) bool {
	if tok := p.curr; tok.Type != ttype {
		p.error(p.curr, ERR_UNEXPECTED_TOKEN, fmt.Sprintf("expect %s got %s",
			ttype.String(), p.curr.Type.String()))
		return false
	} else {
		return true
	}
}
func (p *Parser) error(tok lex.Token, kind ParserErrorKind, msg string) {
	p.AddError(&ParserError{
		File:    tok.File,
		Line:    tok.Line,
		Col:     tok.Col,
		Message: fmt.Sprintf("%s %s", kind, msg),
	})
}
