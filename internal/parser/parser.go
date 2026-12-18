package parser

import (
	"fmt"

	"github.com/TattvaOrg/Rook/internal/lexer"
)

// Program is the root AST node for a Rook source file.
type Program struct {
	Statements []Stmt
}

// Stmt represents a top-level statement in Rook.
type Stmt interface {
	stmtNode()
}

// ShowStmt represents `show: "text"`.
type ShowStmt struct {
	Text string
	Line int
	Col  int
}

func (ShowStmt) stmtNode() {}

// Parse builds a Program AST from a slice of tokens.
func Parse(tokens []lexer.Token) (*Program, error) {
	prog := &Program{}
	i := 0

	for i < len(tokens) {
		tok := tokens[i]
		if tok.Type == lexer.TokenEOF {
			break
		}
		if tok.Type == lexer.TokenNewline {
			i++
			continue
		}

		if tok.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected handler name, got %q", tok.Line, tok.Col, tok.Literal)
		}

		switch tok.Literal {
		case "show":
			if i+1 >= len(tokens) || tokens[i+1].Type != lexer.TokenColon {
				return nil, fmt.Errorf("line %d:%d: expected ':' after 'show'", tok.Line, tok.Col)
			}
			if i+2 >= len(tokens) || tokens[i+2].Type != lexer.TokenString {
				next := tokens[i+1]
				if i+2 < len(tokens) {
					next = tokens[i+2]
				}
				return nil, fmt.Errorf("line %d:%d: expected string literal after 'show:'", next.Line, next.Col)
			}
			strTok := tokens[i+2]
			prog.Statements = append(prog.Statements, ShowStmt{
				Text: strTok.Literal,
				Line: tok.Line,
				Col:  tok.Col,
			})
			i += 3

			if i < len(tokens) && tokens[i].Type != lexer.TokenNewline && tokens[i].Type != lexer.TokenEOF {
				extra := tokens[i]
				return nil, fmt.Errorf("line %d:%d: unexpected token %q after statement", extra.Line, extra.Col, extra.Literal)
			}
		default:
			return nil, fmt.Errorf("line %d:%d: unknown handler %q", tok.Line, tok.Col, tok.Literal)
		}
	}

	return prog, nil
}
