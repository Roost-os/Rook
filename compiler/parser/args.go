package parser

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/lexer"
)

// ArgStmt represents `arg(n) --> myVar`.
type ArgStmt struct {
	Index  IntOperand
	Target string
	Line   int
	Col    int
}

func (ArgStmt) stmtNode() {}

func (p *parser) parseArgCall(tok lexer.Token) (IntOperand, error) {
	if p.peek().Type != lexer.TokenLParen {
		return IntOperand{}, fmt.Errorf("line %d:%d: expected '(' after 'arg'", tok.Line, tok.Col)
	}
	p.next() // consume '('
	idxOp, err := p.parseIntOperand()
	if err != nil {
		return IntOperand{}, err
	}
	rp := p.next()
	if rp.Type != lexer.TokenRParen {
		return IntOperand{}, fmt.Errorf("line %d:%d: expected ')' after arg index, got %q", rp.Line, rp.Col, rp.Literal)
	}
	return idxOp, nil
}

func (p *parser) parseArgStmt(tok lexer.Token) (ArgStmt, error) {
	idxOp, err := p.parseArgCall(tok)
	if err != nil {
		return ArgStmt{}, err
	}
	if p.peek().Type != lexer.TokenMinusMinus {
		t := p.peek()
		return ArgStmt{}, fmt.Errorf("line %d:%d: expected '-->' after arg(...), got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	if p.peek().Type != lexer.TokenGt {
		t := p.peek()
		return ArgStmt{}, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	targetTok := p.next()
	if targetTok.Type != lexer.TokenIdent {
		return ArgStmt{}, fmt.Errorf("line %d:%d: expected target variable name after '-->', got %q", targetTok.Line, targetTok.Col, targetTok.Literal)
	}
	if err := p.expectEndOfStmt(); err != nil {
		return ArgStmt{}, err
	}
	return ArgStmt{Index: idxOp, Target: targetTok.Literal, Line: tok.Line, Col: tok.Col}, nil
}
