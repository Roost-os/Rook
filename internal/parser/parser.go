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

// Stmt represents a statement in Rook.
type Stmt interface {
	stmtNode()
}

// IntOperand represents either an integer literal or an integer variable name.
type IntOperand struct {
	IsVar   bool
	VarName string
	Imm     int64
}

// IntExpr represents `<left>` or `<left> (+|-) <right>`.
type IntExpr struct {
	Left  IntOperand
	Op    string // "", "+", or "-"
	Right IntOperand
}

// CondExpr represents `<left> (<|<=|>|>=|==|!=) <right>`.
type CondExpr struct {
	Left  IntOperand
	Op    string
	Right IntOperand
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

// AssignStmt represents `a = <expr>`.
type AssignStmt struct {
	Name string
	Expr IntExpr
	Line int
	Col  int
}

func (AssignStmt) stmtNode() {}

// TakeStmt represents `take: a` or `take :a`.
type TakeStmt struct {
	VarName string
	Line    int
	Col     int
}

func (TakeStmt) stmtNode() {}

// LoopStmt represents `loop(n) { ... }`.
type LoopStmt struct {
	Count IntOperand
	Body  []Stmt
	Line  int
	Col   int
}

func (LoopStmt) stmtNode() {}

// ForRangeStmt represents `for i in range(end) { ... }` or `for i in range(start, end) { ... }`.
type ForRangeStmt struct {
	VarName string
	Start   IntOperand
	End     IntOperand
	Body    []Stmt
	Line    int
	Col     int
}

func (ForRangeStmt) stmtNode() {}

// WhileStmt represents `while <cond> { ... }`.
type WhileStmt struct {
	Cond CondExpr
	Body []Stmt
	Line int
	Col  int
}

func (WhileStmt) stmtNode() {}

// DoWhileStmt represents `do { ... } while <cond>`.
type DoWhileStmt struct {
	Body []Stmt
	Cond CondExpr
	Line int
	Col  int
}

func (DoWhileStmt) stmtNode() {}

type parser struct {
	tokens []lexer.Token
	pos    int
}

func (p *parser) peek() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *parser) next() lexer.Token {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *parser) skipNewlines() {
	for p.peek().Type == lexer.TokenNewline {
		p.pos++
	}
}

func (p *parser) expectEndOfStmt() error {
	tok := p.peek()
	if tok.Type != lexer.TokenNewline && tok.Type != lexer.TokenEOF && tok.Type != lexer.TokenRBrace {
		return fmt.Errorf("line %d:%d: unexpected token %q after statement", tok.Line, tok.Col, tok.Literal)
	}
	return nil
}

// Parse builds a Program AST from a slice of tokens.
func Parse(tokens []lexer.Token) (*Program, error) {
	p := &parser{tokens: tokens}
	stmts, err := p.parseBlock(false)
	if err != nil {
		return nil, err
	}
	return &Program{Statements: stmts}, nil
}

func (p *parser) parseBlock(untilRBrace bool) ([]Stmt, error) {
	var stmts []Stmt
	for {
		p.skipNewlines()
		tok := p.peek()
		if tok.Type == lexer.TokenEOF {
			if untilRBrace {
				return nil, fmt.Errorf("line %d:%d: expected '}' before end of file", tok.Line, tok.Col)
			}
			break
		}
		if untilRBrace && tok.Type == lexer.TokenRBrace {
			p.next()
			break
		}
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)
	}
	return stmts, nil
}

func (p *parser) parseBraceBlock() ([]Stmt, error) {
	p.skipNewlines()
	tok := p.peek()
	if tok.Type != lexer.TokenLBrace {
		return nil, fmt.Errorf("line %d:%d: expected '{', got %q", tok.Line, tok.Col, tok.Literal)
	}
	p.next()
	return p.parseBlock(true)
}

func (p *parser) parseIntOperand() (IntOperand, error) {
	tok := p.peek()
	neg := false
	if tok.Type == lexer.TokenMinus {
		neg = true
		p.next()
		tok = p.peek()
	}
	if tok.Type == lexer.TokenInt {
		p.next()
		v, err := strconv.ParseInt(tok.Literal, 10, 64)
		if err != nil {
			return IntOperand{}, fmt.Errorf("line %d:%d: invalid integer %q: %v", tok.Line, tok.Col, tok.Literal, err)
		}
		if neg {
			v = -v
		}
		return IntOperand{IsVar: false, Imm: v}, nil
	}
	if tok.Type == lexer.TokenIdent && !neg {
		p.next()
		return IntOperand{IsVar: true, VarName: tok.Literal}, nil
	}
	return IntOperand{}, fmt.Errorf("line %d:%d: expected integer or variable, got %q", tok.Line, tok.Col, tok.Literal)
}

func (p *parser) parseIntExpr() (IntExpr, error) {
	left, err := p.parseIntOperand()
	if err != nil {
		return IntExpr{}, err
	}
	opTok := p.peek()
	if opTok.Type == lexer.TokenPlus || opTok.Type == lexer.TokenMinus {
		p.next()
		right, err := p.parseIntOperand()
		if err != nil {
			return IntExpr{}, err
		}
		return IntExpr{Left: left, Op: opTok.Literal, Right: right}, nil
	}
	return IntExpr{Left: left}, nil
}

func (p *parser) parseCondExpr() (CondExpr, error) {
	hasParen := false
	if p.peek().Type == lexer.TokenLParen {
		hasParen = true
		p.next()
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

func (p *parser) parseStmt() (Stmt, error) {
	tok := p.next()
	if tok.Type != lexer.TokenIdent {
		return nil, fmt.Errorf("line %d:%d: expected statement, got %q", tok.Line, tok.Col, tok.Literal)
	}

	switch tok.Literal {
	case "show":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'show'", tok.Line, tok.Col)
		}
		p.next()
		arg := p.next()
		var stmt ShowStmt
		switch arg.Type {
		case lexer.TokenString:
			stmt = ShowStmt{Text: arg.Literal, Line: tok.Line, Col: tok.Col}
		case lexer.TokenIdent:
			stmt = ShowStmt{VarName: arg.Literal, IsVar: true, Line: tok.Line, Col: tok.Col}
		default:
			return nil, fmt.Errorf("line %d:%d: expected string or variable after 'show:', got %q", arg.Line, arg.Col, arg.Literal)
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return stmt, nil

	case "take":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'take'", tok.Line, tok.Col)
		}
		p.next()
		arg := p.next()
		if arg.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected variable name after 'take:'", arg.Line, arg.Col)
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return TakeStmt{VarName: arg.Literal, Line: tok.Line, Col: tok.Col}, nil

	case "int", "float":
		varType := TypeInt
		if tok.Literal == "float" {
			varType = TypeFloat
		}
		nameTok := p.next()
		if nameTok.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected variable name after %q", tok.Line, tok.Col, tok.Literal)
		}
		eqTok := p.next()
		if eqTok.Type != lexer.TokenEqual {
			return nil, fmt.Errorf("line %d:%d: expected '=' after %q", nameTok.Line, nameTok.Col, nameTok.Literal)
		}
		neg := false
		if p.peek().Type == lexer.TokenMinus {
			neg = true
			p.next()
		}
		valTok := p.next()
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
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return stmt, nil

	case "loop":
		lp := p.next()
		if lp.Type != lexer.TokenLParen {
			return nil, fmt.Errorf("line %d:%d: expected '(' after 'loop'", tok.Line, tok.Col)
		}
		count, err := p.parseIntOperand()
		if err != nil {
			return nil, err
		}
		rp := p.next()
		if rp.Type != lexer.TokenRParen {
			return nil, fmt.Errorf("line %d:%d: expected ')' after loop count, got %q", rp.Line, rp.Col, rp.Literal)
		}
		body, err := p.parseBraceBlock()
		if err != nil {
			return nil, err
		}
		return LoopStmt{Count: count, Body: body, Line: tok.Line, Col: tok.Col}, nil

	case "for":
		varTok := p.next()
		if varTok.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected loop variable after 'for'", tok.Line, tok.Col)
		}
		inTok := p.next()
		if inTok.Type != lexer.TokenIdent || inTok.Literal != "in" {
			return nil, fmt.Errorf("line %d:%d: expected 'in' after loop variable %q", inTok.Line, inTok.Col, varTok.Literal)
		}
		rangeTok := p.next()
		if rangeTok.Type != lexer.TokenIdent || rangeTok.Literal != "range" {
			return nil, fmt.Errorf("line %d:%d: expected 'range' after 'in'", rangeTok.Line, rangeTok.Col)
		}
		lp := p.next()
		if lp.Type != lexer.TokenLParen {
			return nil, fmt.Errorf("line %d:%d: expected '(' after 'range'", rangeTok.Line, rangeTok.Col)
		}
		first, err := p.parseIntOperand()
		if err != nil {
			return nil, err
		}
		start := IntOperand{IsVar: false, Imm: 0}
		end := first
		if p.peek().Type == lexer.TokenComma {
			p.next()
			second, err := p.parseIntOperand()
			if err != nil {
				return nil, err
			}
			start = first
			end = second
		}
		rp := p.next()
		if rp.Type != lexer.TokenRParen {
			return nil, fmt.Errorf("line %d:%d: expected ')' after range arguments, got %q", rp.Line, rp.Col, rp.Literal)
		}
		body, err := p.parseBraceBlock()
		if err != nil {
			return nil, err
		}
		return ForRangeStmt{
			VarName: varTok.Literal,
			Start:   start,
			End:     end,
			Body:    body,
			Line:    tok.Line,
			Col:     tok.Col,
		}, nil

	case "while":
		cond, err := p.parseCondExpr()
		if err != nil {
			return nil, err
		}
		body, err := p.parseBraceBlock()
		if err != nil {
			return nil, err
		}
		return WhileStmt{Cond: cond, Body: body, Line: tok.Line, Col: tok.Col}, nil

	case "do":
		body, err := p.parseBraceBlock()
		if err != nil {
			return nil, err
		}
		p.skipNewlines()
		wTok := p.next()
		if wTok.Type != lexer.TokenIdent || wTok.Literal != "while" {
			return nil, fmt.Errorf("line %d:%d: expected 'while' after 'do { ... }'", wTok.Line, wTok.Col)
		}
		cond, err := p.parseCondExpr()
		if err != nil {
			return nil, err
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return DoWhileStmt{Body: body, Cond: cond, Line: tok.Line, Col: tok.Col}, nil

	default:
		// Check for variable assignment: `a = a + 1`
		if p.peek().Type == lexer.TokenEqual {
			p.next()
			expr, err := p.parseIntExpr()
			if err != nil {
				return nil, err
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return AssignStmt{Name: tok.Literal, Expr: expr, Line: tok.Line, Col: tok.Col}, nil
		}
		return nil, fmt.Errorf("line %d:%d: unknown handler or keyword %q", tok.Line, tok.Col, tok.Literal)
	}
}
