package parser

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/lexer"
)

func (p *parser) parseCondExpr() (CondExpr, error) {
	hasParen := false
	if p.peek().Type == lexer.TokenLParen {
		hasParen = true
		p.next()
	}
	negated := false
	if p.peek().Type == lexer.TokenBang {
		negated = true
		p.next()
	}
	if p.peek().Type == lexer.TokenIdent && p.peek().Literal == "is_root" && p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == lexer.TokenLParen {
		p.next() // consume 'is_root'
		p.next() // consume '('
		rp := p.next()
		if rp.Type != lexer.TokenRParen {
			return CondExpr{}, fmt.Errorf("line %d:%d: expected ')' in is_root(), got %q", rp.Line, rp.Col, rp.Literal)
		}
		if hasParen {
			outer := p.peek()
			if outer.Type != lexer.TokenRParen {
				return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", outer.Line, outer.Col, outer.Literal)
			}
			p.next()
		}
		return CondExpr{Kind: "is_root", Negated: negated}, nil
	}
	if p.peek().Type == lexer.TokenIdent && p.peek().Literal == "exists" && p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == lexer.TokenLParen {
		p.next() // consume 'exists'
		p.next() // consume '('
		targetTok := p.next()
		if targetTok.Type != lexer.TokenIdent {
			return CondExpr{}, fmt.Errorf("line %d:%d: expected target name inside exists(...)", targetTok.Line, targetTok.Col)
		}
		rp := p.next()
		if rp.Type != lexer.TokenRParen {
			return CondExpr{}, fmt.Errorf("line %d:%d: expected ')' after %q, got %q", rp.Line, rp.Col, targetTok.Literal, rp.Literal)
		}
		if hasParen {
			outer := p.peek()
			if outer.Type != lexer.TokenRParen {
				return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", outer.Line, outer.Col, outer.Literal)
			}
			p.next()
		}
		return CondExpr{Kind: "exists", Target: targetTok.Literal, Negated: negated}, nil
	}
	if negated {
		t := p.peek()
		return CondExpr{}, fmt.Errorf("line %d:%d: unexpected '!' before %q", t.Line, t.Col, t.Literal)
	}
	left, err := p.parseIntOperand()
	if err != nil {
		return CondExpr{}, err
	}
	opTok := p.peek()
	switch opTok.Type {
	case lexer.TokenLt, lexer.TokenLtEq, lexer.TokenGt, lexer.TokenGtEq, lexer.TokenEqEq, lexer.TokenNotEq:
		p.next()
	default:
		return CondExpr{}, fmt.Errorf("line %d:%d: expected comparison operator (<, <=, >, >=, ==, !=), got %q", opTok.Line, opTok.Col, opTok.Literal)
	}
	right, err := p.parseIntOperand()
	if err != nil {
		return CondExpr{}, err
	}
	if hasParen {
		rp := p.peek()
		if rp.Type != lexer.TokenRParen {
			return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", rp.Line, rp.Col, rp.Literal)
		}
		p.next()
	}
	return CondExpr{Left: left, Op: opTok.Literal, Right: right}, nil
}

func (p *parser) parseIf(ifTok lexer.Token) (IfStmt, error) {
	cond, err := p.parseCondExpr()
	if err != nil {
		return IfStmt{}, err
	}
	body, err := p.parseBraceBlock()
	if err != nil {
		return IfStmt{}, err
	}
	branches := []IfBranch{{Cond: cond, Body: body}}
	var elseBody []Stmt

	for {
		// Look ahead past newlines to see if `else` follows.
		savedPos := p.pos
		p.skipNewlines()
		if p.peek().Type != lexer.TokenIdent || p.peek().Literal != "else" {
			p.pos = savedPos
			break
		}
		p.next() // consume 'else'
		p.skipNewlines()
		if p.peek().Type == lexer.TokenIdent && p.peek().Literal == "if" {
			p.next() // consume 'if'
			c, err := p.parseCondExpr()
			if err != nil {
				return IfStmt{}, err
			}
			b, err := p.parseBraceBlock()
			if err != nil {
				return IfStmt{}, err
			}
			branches = append(branches, IfBranch{Cond: c, Body: b})
			continue
		}
		eb, err := p.parseBraceBlock()
		if err != nil {
			return IfStmt{}, err
		}
		elseBody = eb
		break
	}

	return IfStmt{
		Branches: branches,
		ElseBody: elseBody,
		Line:     ifTok.Line,
		Col:      ifTok.Col,
	}, nil
}
