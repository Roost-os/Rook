package parser

import (
	"fmt"
	"strings"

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
	if p.peek().Type == lexer.TokenIdent && p.peek().Literal == "has_cmd" && p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == lexer.TokenLParen {
		p.next() // consume 'has_cmd'
		p.next() // consume '('
		argTok := p.next()
		var isVar bool
		switch argTok.Type {
		case lexer.TokenString, lexer.TokenSingleString:
		case lexer.TokenIdent:
			isVar = true
		default:
			return CondExpr{}, fmt.Errorf("line %d:%d: expected command string or variable inside has_cmd(...), got %q", argTok.Line, argTok.Col, argTok.Literal)
		}
		rp := p.next()
		if rp.Type != lexer.TokenRParen {
			return CondExpr{}, fmt.Errorf("line %d:%d: expected ')' in has_cmd(...), got %q", rp.Line, rp.Col, rp.Literal)
		}
		if hasParen {
			outer := p.peek()
			if outer.Type != lexer.TokenRParen {
				return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", outer.Line, outer.Col, outer.Literal)
			}
			p.next()
		}
		return CondExpr{
			Kind:         "has_cmd",
			Negated:      negated,
			StrLeft:      argTok.Literal,
			StrLeftIsVar: isVar,
		}, nil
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
	if p.peek().Type == lexer.TokenIdent && p.peek().Literal == "contains" && p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == lexer.TokenLParen {
		p.next() // consume 'contains'
		p.next() // consume '('
		var target string
		var targetMaybeVar bool
		cur := p.peek()
		if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
			p.next()
			target = cur.Literal
		} else {
			var sb strings.Builder
			tokCount := 0
			for {
				t := p.peek()
				if t.Type == lexer.TokenComma {
					break
				}
				if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRParen || t.Type == lexer.TokenEOF {
					return CondExpr{}, fmt.Errorf("line %d:%d: expected ',' in contains(...)", t.Line, t.Col)
				}
				p.next()
				sb.WriteString(t.Literal)
				tokCount++
				targetMaybeVar = tokCount == 1 && t.Type == lexer.TokenIdent
			}
			target = sb.String()
		}
		if target == "" {
			t := p.peek()
			return CondExpr{}, fmt.Errorf("line %d:%d: expected target in contains(...)", t.Line, t.Col)
		}
		if p.peek().Type != lexer.TokenComma {
			t := p.peek()
			return CondExpr{}, fmt.Errorf("line %d:%d: expected ',' in contains(...), got %q", t.Line, t.Col, t.Literal)
		}
		p.next() // consume ','
		needleTok := p.next()
		var needleIsVar bool
		switch needleTok.Type {
		case lexer.TokenString, lexer.TokenSingleString:
		case lexer.TokenIdent:
			needleIsVar = true
		default:
			return CondExpr{}, fmt.Errorf("line %d:%d: expected string or variable as second argument to contains(...), got %q", needleTok.Line, needleTok.Col, needleTok.Literal)
		}
		rp := p.next()
		if rp.Type != lexer.TokenRParen {
			return CondExpr{}, fmt.Errorf("line %d:%d: expected ')' in contains(...), got %q", rp.Line, rp.Col, rp.Literal)
		}
		if hasParen {
			outer := p.peek()
			if outer.Type != lexer.TokenRParen {
				return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", outer.Line, outer.Col, outer.Literal)
			}
			p.next()
		}
		return CondExpr{
			Kind:          "contains",
			Negated:       negated,
			StrLeft:       target,
			StrLeftIsVar:  targetMaybeVar,
			StrRight:      needleTok.Literal,
			StrRightIsVar: needleIsVar,
		}, nil
	}
	if negated {
		t := p.peek()
		return CondExpr{}, fmt.Errorf("line %d:%d: unexpected '!' before %q", t.Line, t.Col, t.Literal)
	}
	if p.peek().Type == lexer.TokenString || p.peek().Type == lexer.TokenSingleString {
		leftTok := p.next()
		opTok := p.peek()
		if opTok.Type != lexer.TokenEqEq && opTok.Type != lexer.TokenNotEq {
			return CondExpr{}, fmt.Errorf("line %d:%d: string comparison only supports == or !=, got %q", opTok.Line, opTok.Col, opTok.Literal)
		}
		p.next()
		rightTok := p.next()
		var rightIsVar bool
		switch rightTok.Type {
		case lexer.TokenString, lexer.TokenSingleString:
		case lexer.TokenIdent:
			rightIsVar = true
		default:
			return CondExpr{}, fmt.Errorf("line %d:%d: expected string or variable after %q, got %q", rightTok.Line, rightTok.Col, opTok.Literal, rightTok.Literal)
		}
		if hasParen {
			rp := p.peek()
			if rp.Type != lexer.TokenRParen {
				return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", rp.Line, rp.Col, rp.Literal)
			}
			p.next()
		}
		return CondExpr{Kind: "str_cmp", Op: opTok.Literal, StrLeft: leftTok.Literal, StrRight: rightTok.Literal, StrRightIsVar: rightIsVar}, nil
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
	if (opTok.Type == lexer.TokenEqEq || opTok.Type == lexer.TokenNotEq) && (p.peek().Type == lexer.TokenString || p.peek().Type == lexer.TokenSingleString) {
		if !left.IsVar {
			return CondExpr{}, fmt.Errorf("line %d:%d: cannot compare integer with string literal", opTok.Line, opTok.Col)
		}
		rightTok := p.next()
		if hasParen {
			rp := p.peek()
			if rp.Type != lexer.TokenRParen {
				return CondExpr{}, fmt.Errorf("line %d:%d: expected ')', got %q", rp.Line, rp.Col, rp.Literal)
			}
			p.next()
		}
		return CondExpr{Kind: "str_cmp", Op: opTok.Literal, StrLeft: left.VarName, StrLeftIsVar: true, StrRight: rightTok.Literal}, nil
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
