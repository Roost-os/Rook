package parser

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/lexer"
)

// GetEnvStmt represents `get_env: HOME --> myVar`.
type GetEnvStmt struct {
	Key    string
	Target string
	Line   int
	Col    int
}

func (GetEnvStmt) stmtNode() {}

func (p *parser) parseGetEnv(tok lexer.Token) (GetEnvStmt, error) {
	if p.peek().Type != lexer.TokenColon {
		return GetEnvStmt{}, fmt.Errorf("line %d:%d: expected ':' after 'get_env'", tok.Line, tok.Col)
	}
	p.next()
	keyTok := p.next()
	if keyTok.Type != lexer.TokenIdent && keyTok.Type != lexer.TokenString && keyTok.Type != lexer.TokenSingleString {
		return GetEnvStmt{}, fmt.Errorf("line %d:%d: expected environment variable name after 'get_env:', got %q", keyTok.Line, keyTok.Col, keyTok.Literal)
	}
	if p.peek().Type != lexer.TokenMinusMinus {
		t := p.peek()
		return GetEnvStmt{}, fmt.Errorf("line %d:%d: expected '-->' after env key, got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	if p.peek().Type != lexer.TokenGt {
		t := p.peek()
		return GetEnvStmt{}, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	targetTok := p.next()
	if targetTok.Type != lexer.TokenIdent {
		return GetEnvStmt{}, fmt.Errorf("line %d:%d: expected target variable name after '-->', got %q", targetTok.Line, targetTok.Col, targetTok.Literal)
	}
	if err := p.expectEndOfStmt(); err != nil {
		return GetEnvStmt{}, err
	}
	return GetEnvStmt{Key: keyTok.Literal, Target: targetTok.Literal, Line: tok.Line, Col: tok.Col}, nil
}
