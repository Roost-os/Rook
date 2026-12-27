package parser

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/lexer"
)

func (p *parser) parseCppFor(forTok lexer.Token) (Stmt, error) {
	p.next() // consume '('

	var initStmt Stmt
	if p.peek().Type != lexer.TokenSemicolon {
		t := p.next()
		if t.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected init statement in for(...)", t.Line, t.Col)
		}
		if t.Literal == "int" || t.Literal == "float" {
			decl, err := p.parseDecl(t)
			if err != nil {
				return nil, err
			}
			initStmt = decl
		} else if s, ok, err := p.parseAssignOrInc(t); ok || err != nil {
			if err != nil {
				return nil, err
			}
			initStmt = s
		} else {
			return nil, fmt.Errorf("line %d:%d: invalid init statement in for(...)", t.Line, t.Col)
		}
	}
	semi1 := p.next()
	if semi1.Type != lexer.TokenSemicolon {
		return nil, fmt.Errorf("line %d:%d: expected ';' after for init, got %q", semi1.Line, semi1.Col, semi1.Literal)
	}

	cond, err := p.parseCondExpr()
	if err != nil {
		return nil, err
	}
	semi2 := p.next()
	if semi2.Type != lexer.TokenSemicolon {
		return nil, fmt.Errorf("line %d:%d: expected ';' after for condition, got %q", semi2.Line, semi2.Col, semi2.Literal)
	}

	var stepStmt Stmt
	if p.peek().Type != lexer.TokenRParen {
		t := p.next()
		if t.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected step statement in for(...)", t.Line, t.Col)
		}
		s, ok, err := p.parseAssignOrInc(t)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("line %d:%d: invalid step statement in for(...)", t.Line, t.Col)
		}
		stepStmt = s
	}
	rp := p.next()
	if rp.Type != lexer.TokenRParen {
		return nil, fmt.Errorf("line %d:%d: expected ')' after for header, got %q", rp.Line, rp.Col, rp.Literal)
	}

	body, err := p.parseBraceBlock()
	if err != nil {
		return nil, err
	}
	return ForStmt{
		Init: initStmt,
		Cond: cond,
		Step: stepStmt,
		Body: body,
		Line: forTok.Line,
		Col:  forTok.Col,
	}, nil
}
