package parser

import (
	"fmt"
	"strconv"

	"github.com/TattvaOrg/Rook/internal/lexer"
)

// VarType identifies a variable's type.
type VarType int

const (
	TypeInt VarType = iota
	TypeFloat
)

// Program is the root AST node for a Rook source file.
type Program struct {
	Statements []Stmt
}

// Stmt represents a top-level statement in Rook.
type Stmt interface {
	stmtNode()
}

// ShowStmt represents `show: "text"` or `show: varName`.
type ShowStmt struct {
	Text    string
	VarName string
	IsVar   bool
	Line    int
	Col     int
}

func (ShowStmt) stmtNode() {}

// DeclStmt represents `int a = 10` or `float b = 10.10`.
type DeclStmt struct {
	Type     VarType
	Name     string
	IntVal   int64
	FloatVal float64
	Line     int
	Col      int
}

func (DeclStmt) stmtNode() {}

// TakeStmt represents `take: a` or `take :a`.
type TakeStmt struct {
	VarName string
	Line    int
	Col     int
}

func (TakeStmt) stmtNode() {}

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
			return nil, fmt.Errorf("line %d:%d: expected statement, got %q", tok.Line, tok.Col, tok.Literal)
		}

		switch tok.Literal {
		case "show":
			if i+1 >= len(tokens) || tokens[i+1].Type != lexer.TokenColon {
				return nil, fmt.Errorf("line %d:%d: expected ':' after 'show'", tok.Line, tok.Col)
			}
			if i+2 >= len(tokens) {
				return nil, fmt.Errorf("line %d:%d: expected string or variable after 'show:'", tok.Line, tok.Col)
			}
			arg := tokens[i+2]
			switch arg.Type {
			case lexer.TokenString:
				prog.Statements = append(prog.Statements, ShowStmt{
					Text: arg.Literal,
					Line: tok.Line,
					Col:  tok.Col,
				})
			case lexer.TokenIdent:
				prog.Statements = append(prog.Statements, ShowStmt{
					VarName: arg.Literal,
					IsVar:   true,
					Line:    tok.Line,
					Col:     tok.Col,
				})
			default:
				return nil, fmt.Errorf("line %d:%d: expected string or variable after 'show:', got %q", arg.Line, arg.Col, arg.Literal)
			}
			i += 3

		case "take":
			if i+1 >= len(tokens) || tokens[i+1].Type != lexer.TokenColon {
				return nil, fmt.Errorf("line %d:%d: expected ':' after 'take'", tok.Line, tok.Col)
			}
			if i+2 >= len(tokens) || tokens[i+2].Type != lexer.TokenIdent {
				next := tokens[i+1]
				if i+2 < len(tokens) {
					next = tokens[i+2]
				}
				return nil, fmt.Errorf("line %d:%d: expected variable name after 'take:'", next.Line, next.Col)
			}
			prog.Statements = append(prog.Statements, TakeStmt{
				VarName: tokens[i+2].Literal,
				Line:    tok.Line,
				Col:     tok.Col,
			})
			i += 3

		case "int", "float":
			varType := TypeInt
			if tok.Literal == "float" {
				varType = TypeFloat
			}
			if i+1 >= len(tokens) || tokens[i+1].Type != lexer.TokenIdent {
				return nil, fmt.Errorf("line %d:%d: expected variable name after %q", tok.Line, tok.Col, tok.Literal)
			}
			nameTok := tokens[i+1]
			if i+2 >= len(tokens) || tokens[i+2].Type != lexer.TokenEqual {
				return nil, fmt.Errorf("line %d:%d: expected '=' after %q", nameTok.Line, nameTok.Col, nameTok.Literal)
			}
			valIdx := i + 3
			neg := false
			if valIdx < len(tokens) && tokens[valIdx].Type == lexer.TokenMinus {
				neg = true
				valIdx++
			}
			if valIdx >= len(tokens) {
				return nil, fmt.Errorf("line %d:%d: expected numeric literal after '='", nameTok.Line, nameTok.Col)
			}
			valTok := tokens[valIdx]
			stmt := DeclStmt{
				Type: varType,
				Name: nameTok.Literal,
				Line: tok.Line,
				Col:  tok.Col,
			}
			if varType == TypeInt {
				if valTok.Type != lexer.TokenInt {
					return nil, fmt.Errorf("line %d:%d: expected integer literal for 'int %s', got %q", valTok.Line, valTok.Col, nameTok.Literal, valTok.Literal)
				}
				v, err := strconv.ParseInt(valTok.Literal, 10, 64)
				if err != nil {
					return nil, fmt.Errorf("line %d:%d: invalid integer %q: %v", valTok.Line, valTok.Col, valTok.Literal, err)
				}
				if neg {
					v = -v
				}
				stmt.IntVal = v
			} else {
				if valTok.Type != lexer.TokenFloat && valTok.Type != lexer.TokenInt {
					return nil, fmt.Errorf("line %d:%d: expected float literal for 'float %s', got %q", valTok.Line, valTok.Col, nameTok.Literal, valTok.Literal)
				}
				v, err := strconv.ParseFloat(valTok.Literal, 64)
				if err != nil {
					return nil, fmt.Errorf("line %d:%d: invalid float %q: %v", valTok.Line, valTok.Col, valTok.Literal, err)
				}
				if neg {
					v = -v
				}
				stmt.FloatVal = v
			}
			prog.Statements = append(prog.Statements, stmt)
			i = valIdx + 1

		default:
			return nil, fmt.Errorf("line %d:%d: unknown handler or keyword %q", tok.Line, tok.Col, tok.Literal)
		}

		if i < len(tokens) && tokens[i].Type != lexer.TokenNewline && tokens[i].Type != lexer.TokenEOF {
			extra := tokens[i]
			return nil, fmt.Errorf("line %d:%d: unexpected token %q after statement", extra.Line, extra.Col, extra.Literal)
		}
	}

	return prog, nil
}
