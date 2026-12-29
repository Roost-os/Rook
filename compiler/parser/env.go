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

// SetEnvStmt represents `set_env: KEY = "value"` or `set_env: KEY = strVar`.
type SetEnvStmt struct {
	Key          string
	Value        string
	IsVar        bool
	SingleQuoted bool
	Line         int
	Col          int
}

func (SetEnvStmt) stmtNode() {}

func (p *parser) parseSetEnv(tok lexer.Token) (SetEnvStmt, error) {
	if p.peek().Type != lexer.TokenColon {
		return SetEnvStmt{}, fmt.Errorf("line %d:%d: expected ':' after 'set_env'", tok.Line, tok.Col)
	}
	p.next()
	keyTok := p.next()
	if keyTok.Type != lexer.TokenIdent && keyTok.Type != lexer.TokenString && keyTok.Type != lexer.TokenSingleString {
		return SetEnvStmt{}, fmt.Errorf("line %d:%d: expected environment variable name after 'set_env:', got %q", keyTok.Line, keyTok.Col, keyTok.Literal)
	}
	eqTok := p.next()
	if eqTok.Type != lexer.TokenEqual {
		return SetEnvStmt{}, fmt.Errorf("line %d:%d: expected '=' after env key, got %q", eqTok.Line, eqTok.Col, eqTok.Literal)
	}
	valTok := p.next()
	var isVar bool
	switch valTok.Type {
	case lexer.TokenString, lexer.TokenSingleString:
	case lexer.TokenIdent:
		isVar = true
	default:
		return SetEnvStmt{}, fmt.Errorf("line %d:%d: expected string or variable after '=', got %q", valTok.Line, valTok.Col, valTok.Literal)
	}
	if err := p.expectEndOfStmt(); err != nil {
		return SetEnvStmt{}, err
	}
	return SetEnvStmt{
		Key:          keyTok.Literal,
		Value:        valTok.Literal,
		IsVar:        isVar,
		SingleQuoted: valTok.Type == lexer.TokenSingleString,
		Line:         tok.Line,
		Col:          tok.Col,
	}, nil
}
