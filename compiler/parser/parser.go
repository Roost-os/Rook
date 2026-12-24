package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Roost-os/Rook/compiler/lexer"
)

// VarType identifies a variable's type.
type VarType int

const (
	TypeInt VarType = iota
	TypeFloat
	TypeString
)

// Program is the root AST node for a Rook source file.
type Program struct {
	Statements []Stmt
}

// Stmt represents a statement in Rook.
type Stmt interface {
	stmtNode()
}

// IntOperand represents an integer literal, float literal, or variable name.
type IntOperand struct {
	IsVar    bool
	IsFloat  bool
	VarName  string
	Imm      int64
	FloatImm float64
}

// IntExpr represents `<left>` or `<left> (+|-|*|/|%) <right>`.
type IntExpr struct {
	Left  IntOperand
	Op    string // "", "+", "-", "*", "/", "%"
	Right IntOperand
}

// CondExpr represents `<left> (<|<=|>|>=|==|!=) <right>`, `exists(a)`, or `is_root()`.
type CondExpr struct {
	Kind    string // "", "exists", "is_root"
	Target  string
	Negated bool
	Left    IntOperand
	Op      string
	Right   IntOperand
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

// RunStmt represents `run: 'command'`, `run('command')`, `run: var`, or `run(var)`.
type RunStmt struct {
	Cmd     string
	VarName string
	IsVar   bool
	Line    int
	Col     int
}

func (RunStmt) stmtNode() {}

// RunDynamicStmt represents `run()` which executes the command read by `take: 'run()'`.
type RunDynamicStmt struct {
	Line int
	Col  int
}

func (RunDynamicStmt) stmtNode() {}

// TakeRunStmt represents `take: 'run()'`.
type TakeRunStmt struct {
	Line int
	Col  int
}

func (TakeRunStmt) stmtNode() {}

// CreateStmt represents `create: /path/to/file.txt` or `create: strVar`.
type CreateStmt struct {
	Path     string
	MaybeVar bool
	Line     int
	Col      int
}

func (CreateStmt) stmtNode() {}

// WriteStmt represents `write(target) { ... }`.
type WriteStmt struct {
	Target          string
	Content         string
	ContentMaybeVar bool
	Append          bool
	Line            int
	Col             int
}

func (WriteStmt) stmtNode() {}

// DeleteStmt represents `delete: a`, `delete: strVar`, or `delete: /path/to/file`.
type DeleteStmt struct {
	Target   string
	MaybeVar bool
	Line     int
	Col      int
}

func (DeleteStmt) stmtNode() {}

// LinkStmt represents `link: <source> --> <dest>`.
type LinkStmt struct {
	Source         string
	SourceMaybeVar bool
	Dest           string
	DestMaybeVar   bool
	Line           int
	Col            int
}

func (LinkStmt) stmtNode() {}

// CopyStmt represents `copy: <source> --> <dest> overwrite|append`.
type CopyStmt struct {
	Source         string
	SourceMaybeVar bool
	Dest           string
	DestMaybeVar   bool
	Append         bool
	Line           int
	Col            int
}

func (CopyStmt) stmtNode() {}

// MoveStmt represents `move: <source> --> <dest> overwrite|append`.
type MoveStmt struct {
	Source         string
	SourceMaybeVar bool
	Dest           string
	DestMaybeVar   bool
	Append         bool
	Line           int
	Col            int
}

func (MoveStmt) stmtNode() {}

// CaptureStmt represents `capture: '<cmd>' --> <var>` or `capture: <cmdVar> --> <var>`.
type CaptureStmt struct {
	Cmd    string
	IsVar  bool
	Target string
	Line   int
	Col    int
}

func (CaptureStmt) stmtNode() {}

// DeclStmt represents `int a = 10`, `float b = 10.10`, or `string s = "arch"`.
type DeclStmt struct {
	Type     VarType
	Name     string
	IntVal   int64
	FloatVal float64
	StrVal   string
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

// ForStmt represents C++-style `for (init; cond; step) { ... }`.
type ForStmt struct {
	Init Stmt
	Cond CondExpr
	Step Stmt
	Body []Stmt
	Line int
	Col  int
}

func (ForStmt) stmtNode() {}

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

// IfBranch represents an `if (cond) { ... }` or `else if (cond) { ... }` branch.
type IfBranch struct {
	Cond CondExpr
	Body []Stmt
}

// IfStmt represents `if (cond) { ... } [else if (cond) { ... }] [else { ... }]`.
type IfStmt struct {
	Branches []IfBranch
	ElseBody []Stmt
	Line     int
	Col      int
}

func (IfStmt) stmtNode() {}

// WhenStmt represents `when (<cond>) --> <stmt>`.
type WhenStmt struct {
	Cond CondExpr
	Body Stmt
	Line int
	Col  int
}

func (WhenStmt) stmtNode() {}

// IncludeStmt represents `include { path=... }`.
type IncludeStmt struct {
	Paths []string
	Line  int
	Col   int
}

func (IncludeStmt) stmtNode() {}

// FuncStmt represents `func name { ... }` or `func name() { ... }`.
type FuncStmt struct {
	Name string
	Body []Stmt
	Line int
	Col  int
}

func (FuncStmt) stmtNode() {}

// TakeCallStmt represents `take: cli()` or `take: a.cli()`.
type TakeCallStmt struct {
	Alias    string
	FuncName string
	Line     int
	Col      int
}

func (TakeCallStmt) stmtNode() {}

// BreakStmt represents `break`.
type BreakStmt struct {
	Line int
	Col  int
}

func (BreakStmt) stmtNode() {}

// ContinueStmt represents `continue`.
type ContinueStmt struct {
	Line int
	Col  int
}

func (ContinueStmt) stmtNode() {}

// LetStmt represents `let(name) { include { ... } }`.
type LetStmt struct {
	Name     string
	Includes []IncludeStmt
	Line     int
	Col      int
}

func (LetStmt) stmtNode() {}

// SetStmt represents `set { a = let.hello }` or `set { a = let.mods|hello.rk }`.
type SetStmt struct {
	VarName  string
	LetName  string
	FileName string
	Line     int
	Col      int
}

func (SetStmt) stmtNode() {}

// CallStmt represents invoking a `set` binding by name (e.g., `a` inside `loop(5) { a }`).
type CallStmt struct {
	Name string
	Line int
	Col  int
}

func (CallStmt) stmtNode() {}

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
	if tok.Type != lexer.TokenNewline && tok.Type != lexer.TokenEOF && tok.Type != lexer.TokenRBrace && tok.Type != lexer.TokenIdent {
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
	if tok.Type == lexer.TokenFloat {
		p.next()
		v, err := strconv.ParseFloat(tok.Literal, 64)
		if err != nil {
			return IntOperand{}, fmt.Errorf("line %d:%d: invalid float %q: %v", tok.Line, tok.Col, tok.Literal, err)
		}
		if neg {
			v = -v
		}
		return IntOperand{IsFloat: true, FloatImm: v}, nil
	}
	if tok.Type == lexer.TokenIdent && !neg {
		p.next()
		return IntOperand{IsVar: true, VarName: tok.Literal}, nil
	}
	return IntOperand{}, fmt.Errorf("line %d:%d: expected number or variable, got %q", tok.Line, tok.Col, tok.Literal)
}

func (p *parser) parseIntExpr() (IntExpr, error) {
	left, err := p.parseIntOperand()
	if err != nil {
		return IntExpr{}, err
	}
	opTok := p.peek()
	switch opTok.Type {
	case lexer.TokenPlus, lexer.TokenMinus, lexer.TokenStar, lexer.TokenSlash, lexer.TokenPercent:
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

	case "run":
		if p.peek().Type == lexer.TokenColon {
			p.next()
			arg := p.next()
			switch arg.Type {
			case lexer.TokenSingleString, lexer.TokenString:
				if err := p.expectEndOfStmt(); err != nil {
					return nil, err
				}
				return RunStmt{Cmd: arg.Literal, Line: tok.Line, Col: tok.Col}, nil
			case lexer.TokenIdent:
				if err := p.expectEndOfStmt(); err != nil {
					return nil, err
				}
				return RunStmt{VarName: arg.Literal, IsVar: true, Line: tok.Line, Col: tok.Col}, nil
			default:
				return nil, fmt.Errorf("line %d:%d: expected command string or variable after 'run:', got %q", arg.Line, arg.Col, arg.Literal)
			}
		}
		if p.peek().Type == lexer.TokenLParen {
			p.next()
			if p.peek().Type == lexer.TokenRParen {
				p.next()
				if err := p.expectEndOfStmt(); err != nil {
					return nil, err
				}
				return RunDynamicStmt{Line: tok.Line, Col: tok.Col}, nil
			}
			arg := p.next()
			var stmt RunStmt
			switch arg.Type {
			case lexer.TokenSingleString, lexer.TokenString:
				stmt = RunStmt{Cmd: arg.Literal, Line: tok.Line, Col: tok.Col}
			case lexer.TokenIdent:
				stmt = RunStmt{VarName: arg.Literal, IsVar: true, Line: tok.Line, Col: tok.Col}
			default:
				return nil, fmt.Errorf("line %d:%d: expected command string, variable, or ')' in run(...), got %q", arg.Line, arg.Col, arg.Literal)
			}
			rp := p.next()
			if rp.Type != lexer.TokenRParen {
				return nil, fmt.Errorf("line %d:%d: expected ')' after command in run(...), got %q", rp.Line, rp.Col, rp.Literal)
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return stmt, nil
		}
		return nil, fmt.Errorf("line %d:%d: expected ':' or '(' after 'run'", tok.Line, tok.Col)

	case "write":
		return p.parseWrite(tok, false)

	case "edit":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'edit'", tok.Line, tok.Col)
		}
		p.next()
		targetTok := p.next()
		if targetTok.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected target name after 'edit:'", targetTok.Line, targetTok.Col)
		}
		// Expect `-->` or `->`
		if p.peek().Type == lexer.TokenMinusMinus {
			p.next()
		} else if p.peek().Type == lexer.TokenMinus {
			p.next()
		} else {
			return nil, fmt.Errorf("line %d:%d: expected '-->' after 'edit: %s'", targetTok.Line, targetTok.Col, targetTok.Literal)
		}
		gtTok := p.next()
		if gtTok.Type != lexer.TokenGt {
			return nil, fmt.Errorf("line %d:%d: expected '>' in '-->'", gtTok.Line, gtTok.Col)
		}
		wTok := p.next()
		if wTok.Type != lexer.TokenIdent || wTok.Literal != "write" {
			return nil, fmt.Errorf("line %d:%d: expected 'write(...)' after '-->'", wTok.Line, wTok.Col)
		}
		ws, err := p.parseWrite(wTok, true)
		if err != nil {
			return nil, err
		}
		if ws.Target != targetTok.Literal {
			return nil, fmt.Errorf("line %d:%d: edit target %q does not match write target %q", tok.Line, tok.Col, targetTok.Literal, ws.Target)
		}
		return ws, nil

	case "capture":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'capture'", tok.Line, tok.Col)
		}
		p.next()
		cur := p.peek()
		var cmd string
		var isVar bool
		switch cur.Type {
		case lexer.TokenString, lexer.TokenSingleString:
			p.next()
			cmd = cur.Literal
		case lexer.TokenIdent:
			p.next()
			cmd = cur.Literal
			isVar = true
		default:
			return nil, fmt.Errorf("line %d:%d: expected command string or variable after 'capture:'", cur.Line, cur.Col)
		}
		if p.peek().Type != lexer.TokenMinusMinus {
			t := p.peek()
			return nil, fmt.Errorf("line %d:%d: expected '-->' after capture command, got %q", t.Line, t.Col, t.Literal)
		}
		p.next()
		if p.peek().Type != lexer.TokenGt {
			t := p.peek()
			return nil, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
		}
		p.next()
		targetTok := p.next()
		if targetTok.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected target variable name after '-->', got %q", targetTok.Line, targetTok.Col, targetTok.Literal)
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return CaptureStmt{
			Cmd:    cmd,
			IsVar:  isVar,
			Target: targetTok.Literal,
			Line:   tok.Line,
			Col:    tok.Col,
		}, nil

	case "move":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'move'", tok.Line, tok.Col)
		}
		p.next()
		src, srcMaybeVar, err := p.parseArrowSource("move", tok.Line, tok.Col)
		if err != nil {
			return nil, err
		}
		dest, destMaybeVar, appendMode, err := p.parseDestWithMode("move", tok.Line, tok.Col)
		if err != nil {
			return nil, err
		}
		return MoveStmt{
			Source:         src,
			SourceMaybeVar: srcMaybeVar,
			Dest:           dest,
			DestMaybeVar:   destMaybeVar,
			Append:         appendMode,
			Line:           tok.Line,
			Col:            tok.Col,
		}, nil

	case "copy":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'copy'", tok.Line, tok.Col)
		}
		p.next()
		src, srcMaybeVar, err := p.parseArrowSource("copy", tok.Line, tok.Col)
		if err != nil {
			return nil, err
		}
		dest, destMaybeVar, appendMode, err := p.parseDestWithMode("copy", tok.Line, tok.Col)
		if err != nil {
			return nil, err
		}
		return CopyStmt{
			Source:         src,
			SourceMaybeVar: srcMaybeVar,
			Dest:           dest,
			DestMaybeVar:   destMaybeVar,
			Append:         appendMode,
			Line:           tok.Line,
			Col:            tok.Col,
		}, nil

	case "link":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'link'", tok.Line, tok.Col)
		}
		p.next()
		src, srcMaybeVar, err := p.parseArrowSource("link", tok.Line, tok.Col)
		if err != nil {
			return nil, err
		}
		var dest string
		var destMaybeVar bool
		cur := p.peek()
		if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
			p.next()
			dest = cur.Literal
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
		} else {
			var sb strings.Builder
			tokCount := 0
			for {
				t := p.peek()
				if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF {
					break
				}
				p.next()
				sb.WriteString(t.Literal)
				tokCount++
				destMaybeVar = tokCount == 1 && t.Type == lexer.TokenIdent
			}
			dest = sb.String()
		}
		if dest == "" {
			return nil, fmt.Errorf("line %d:%d: expected destination path after '-->'", tok.Line, tok.Col)
		}
		return LinkStmt{
			Source:         src,
			SourceMaybeVar: srcMaybeVar,
			Dest:           dest,
			DestMaybeVar:   destMaybeVar,
			Line:           tok.Line,
			Col:            tok.Col,
		}, nil

	case "delete":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'delete'", tok.Line, tok.Col)
		}
		p.next()
		cur := p.peek()
		if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
			p.next()
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return DeleteStmt{Target: cur.Literal, Line: tok.Line, Col: tok.Col}, nil
		}
		var sb strings.Builder
		tokCount := 0
		singleIdent := false
		for {
			t := p.peek()
			if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF {
				break
			}
			p.next()
			sb.WriteString(t.Literal)
			tokCount++
			singleIdent = tokCount == 1 && t.Type == lexer.TokenIdent
		}
		if sb.Len() == 0 {
			return nil, fmt.Errorf("line %d:%d: expected target or path after 'delete:'", tok.Line, tok.Col)
		}
		return DeleteStmt{Target: sb.String(), MaybeVar: singleIdent, Line: tok.Line, Col: tok.Col}, nil

	case "create":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'create'", tok.Line, tok.Col)
		}
		p.next()
		cur := p.peek()
		if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
			p.next()
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return CreateStmt{Path: cur.Literal, Line: tok.Line, Col: tok.Col}, nil
		}
		var sb strings.Builder
		tokCount := 0
		singleIdent := false
		for {
			t := p.peek()
			if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF {
				break
			}
			p.next()
			sb.WriteString(t.Literal)
			tokCount++
			singleIdent = tokCount == 1 && t.Type == lexer.TokenIdent
		}
		if sb.Len() == 0 {
			return nil, fmt.Errorf("line %d:%d: expected file path after 'create:'", tok.Line, tok.Col)
		}
		return CreateStmt{Path: sb.String(), MaybeVar: singleIdent, Line: tok.Line, Col: tok.Col}, nil

	case "take":
		if p.peek().Type != lexer.TokenColon {
			return nil, fmt.Errorf("line %d:%d: expected ':' after 'take'", tok.Line, tok.Col)
		}
		p.next()
		arg := p.next()
		if arg.Type == lexer.TokenSingleString {
			if arg.Literal != "run()" {
				return nil, fmt.Errorf("line %d:%d: expected 'run()' in take:, got %q", arg.Line, arg.Col, arg.Literal)
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return TakeRunStmt{Line: tok.Line, Col: tok.Col}, nil
		}
		if arg.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected variable name or 'run()' after 'take:'", arg.Line, arg.Col)
		}
		if p.peek().Type == lexer.TokenLParen {
			p.next()
			rp := p.next()
			if rp.Type != lexer.TokenRParen {
				return nil, fmt.Errorf("line %d:%d: expected ')' after %q, got %q", rp.Line, rp.Col, arg.Literal, rp.Literal)
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return TakeCallStmt{FuncName: arg.Literal, Line: tok.Line, Col: tok.Col}, nil
		}
		if p.peek().Type == lexer.TokenDot {
			p.next()
			fnTok := p.next()
			if fnTok.Type != lexer.TokenIdent {
				return nil, fmt.Errorf("line %d:%d: expected function name after '%s.'", fnTok.Line, fnTok.Col, arg.Literal)
			}
			lp := p.next()
			if lp.Type != lexer.TokenLParen {
				return nil, fmt.Errorf("line %d:%d: expected '(' after '%s.%s'", lp.Line, lp.Col, arg.Literal, fnTok.Literal)
			}
			rp := p.next()
			if rp.Type != lexer.TokenRParen {
				return nil, fmt.Errorf("line %d:%d: expected ')' after '%s.%s(', got %q", rp.Line, rp.Col, arg.Literal, fnTok.Literal, rp.Literal)
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return TakeCallStmt{Alias: arg.Literal, FuncName: fnTok.Literal, Line: tok.Line, Col: tok.Col}, nil
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return TakeStmt{VarName: arg.Literal, Line: tok.Line, Col: tok.Col}, nil

	case "int", "float", "string":
		stmt, err := p.parseDecl(tok)
		if err != nil {
			return nil, err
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
		if p.peek().Type == lexer.TokenLParen {
			return p.parseCppFor(tok)
		}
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

	case "if":
		return p.parseIf(tok)

	case "when":
		cond, err := p.parseCondExpr()
		if err != nil {
			return nil, err
		}
		if p.peek().Type != lexer.TokenMinusMinus {
			t := p.peek()
			return nil, fmt.Errorf("line %d:%d: expected '-->' after when condition, got %q", t.Line, t.Col, t.Literal)
		}
		p.next()
		if p.peek().Type != lexer.TokenGt {
			t := p.peek()
			return nil, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
		}
		p.next()
		body, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		return WhenStmt{Cond: cond, Body: body, Line: tok.Line, Col: tok.Col}, nil

	case "break":
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return BreakStmt{Line: tok.Line, Col: tok.Col}, nil

	case "continue":
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return ContinueStmt{Line: tok.Line, Col: tok.Col}, nil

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
		if p.peek().Type == lexer.TokenSemicolon {
			p.next()
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, err
		}
		return DoWhileStmt{Body: body, Cond: cond, Line: tok.Line, Col: tok.Col}, nil

	case "include":
		return p.parseInclude(tok)

	case "let":
		return p.parseLet(tok)

	case "set":
		return p.parseSet(tok)

	case "func":
		nameTok := p.next()
		if nameTok.Type != lexer.TokenIdent {
			return nil, fmt.Errorf("line %d:%d: expected function name after 'func'", tok.Line, tok.Col)
		}
		if p.peek().Type == lexer.TokenLParen {
			p.next()
			rp := p.next()
			if rp.Type != lexer.TokenRParen {
				return nil, fmt.Errorf("line %d:%d: expected ')' after 'func %s(', got %q", rp.Line, rp.Col, nameTok.Literal, rp.Literal)
			}
		}
		body, err := p.parseBraceBlock()
		if err != nil {
			return nil, err
		}
		return FuncStmt{Name: nameTok.Literal, Body: body, Line: tok.Line, Col: tok.Col}, nil

	default:
		if stmt, ok, err := p.parseAssignOrInc(tok); ok || err != nil {
			if err != nil {
				return nil, err
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return stmt, nil
		}
		if p.peek().Type == lexer.TokenLParen {
			p.next()
			rp := p.next()
			if rp.Type != lexer.TokenRParen {
				return nil, fmt.Errorf("line %d:%d: expected ')' after '%s(', got %q", rp.Line, rp.Col, tok.Literal, rp.Literal)
			}
			if err := p.expectEndOfStmt(); err != nil {
				return nil, err
			}
			return CallStmt{Name: tok.Literal, Line: tok.Line, Col: tok.Col}, nil
		}
		if err := p.expectEndOfStmt(); err != nil {
			return nil, fmt.Errorf("line %d:%d: unknown handler or keyword %q", tok.Line, tok.Col, tok.Literal)
		}
		return CallStmt{Name: tok.Literal, Line: tok.Line, Col: tok.Col}, nil
	}
}

func (p *parser) parseInclude(tok lexer.Token) (IncludeStmt, error) {
	p.skipNewlines()
	lb := p.next()
	if lb.Type != lexer.TokenLBrace {
		return IncludeStmt{}, fmt.Errorf("line %d:%d: expected '{' after 'include', got %q", lb.Line, lb.Col, lb.Literal)
	}

	var paths []string
	for {
		p.skipNewlines()
		cur := p.peek()
		if cur.Type == lexer.TokenEOF {
			return IncludeStmt{}, fmt.Errorf("line %d:%d: expected '}' to close include block", cur.Line, cur.Col)
		}
		if cur.Type == lexer.TokenRBrace {
			p.next()
			break
		}

		// Optional `path=` prefix
		if cur.Type == lexer.TokenIdent && cur.Literal == "path" && p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == lexer.TokenEqual {
			p.next()
			p.next()
		}

		val := p.peek()
		if val.Type == lexer.TokenString {
			p.next()
			paths = append(paths, val.Literal)
			continue
		}

		// Reconstruct unquoted path up to newline, comma, or '}'.
		var sb strings.Builder
		for {
			t := p.peek()
			if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF || t.Type == lexer.TokenComma {
				break
			}
			p.next()
			sb.WriteString(t.Literal)
		}
		if p.peek().Type == lexer.TokenComma {
			p.next()
		}
		if sb.Len() == 0 {
			return IncludeStmt{}, fmt.Errorf("line %d:%d: expected path inside include block", val.Line, val.Col)
		}
		paths = append(paths, sb.String())
	}

	if len(paths) == 0 {
		return IncludeStmt{}, fmt.Errorf("line %d:%d: include block cannot be empty", tok.Line, tok.Col)
	}
	return IncludeStmt{Paths: paths, Line: tok.Line, Col: tok.Col}, nil
}

func (p *parser) parseLet(tok lexer.Token) (LetStmt, error) {
	lp := p.next()
	if lp.Type != lexer.TokenLParen {
		return LetStmt{}, fmt.Errorf("line %d:%d: expected '(' after 'let'", tok.Line, tok.Col)
	}
	nameTok := p.next()
	if nameTok.Type != lexer.TokenIdent && nameTok.Type != lexer.TokenInt {
		return LetStmt{}, fmt.Errorf("line %d:%d: expected name or number in let(...), got %q", nameTok.Line, nameTok.Col, nameTok.Literal)
	}
	rp := p.next()
	if rp.Type != lexer.TokenRParen {
		return LetStmt{}, fmt.Errorf("line %d:%d: expected ')' after let name, got %q", rp.Line, rp.Col, rp.Literal)
	}

	p.skipNewlines()
	lb := p.next()
	if lb.Type != lexer.TokenLBrace {
		return LetStmt{}, fmt.Errorf("line %d:%d: expected '{' after let(%s)", lb.Line, lb.Col, nameTok.Literal)
	}

	var includes []IncludeStmt
	for {
		p.skipNewlines()
		cur := p.peek()
		if cur.Type == lexer.TokenEOF {
			return LetStmt{}, fmt.Errorf("line %d:%d: expected '}' to close let block", cur.Line, cur.Col)
		}
		if cur.Type == lexer.TokenRBrace {
			p.next()
			break
		}
		if cur.Type != lexer.TokenIdent || cur.Literal != "include" {
			return LetStmt{}, fmt.Errorf("line %d:%d: expected 'include' inside let block, got %q", cur.Line, cur.Col, cur.Literal)
		}
		incTok := p.next()
		inc, err := p.parseInclude(incTok)
		if err != nil {
			return LetStmt{}, err
		}
		includes = append(includes, inc)
	}

	if len(includes) == 0 {
		return LetStmt{}, fmt.Errorf("line %d:%d: let(%s) must contain at least one include block", tok.Line, tok.Col, nameTok.Literal)
	}
	return LetStmt{Name: nameTok.Literal, Includes: includes, Line: tok.Line, Col: tok.Col}, nil
}

func (p *parser) parseSet(tok lexer.Token) (SetStmt, error) {
	p.skipNewlines()
	lb := p.next()
	if lb.Type != lexer.TokenLBrace {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected '{' after 'set'", lb.Line, lb.Col)
	}
	p.skipNewlines()

	varTok := p.next()
	if varTok.Type != lexer.TokenIdent {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected binding name in set block, got %q", varTok.Line, varTok.Col, varTok.Literal)
	}
	eqTok := p.next()
	if eqTok.Type != lexer.TokenEqual {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected '=' after %q in set block", eqTok.Line, eqTok.Col, varTok.Literal)
	}
	letKw := p.next()
	if letKw.Type != lexer.TokenIdent || letKw.Literal != "let" {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected 'let.<name>' in set block, got %q", letKw.Line, letKw.Col, letKw.Literal)
	}
	dotTok := p.next()
	if dotTok.Type != lexer.TokenDot {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected '.' after 'let' in set block", dotTok.Line, dotTok.Col)
	}
	letName := p.next()
	if letName.Type != lexer.TokenIdent && letName.Type != lexer.TokenInt {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected let name after 'let.', got %q", letName.Line, letName.Col, letName.Literal)
	}

	var fileName string
	if p.peek().Type == lexer.TokenPipe {
		p.next()
		var sb strings.Builder
		for {
			t := p.peek()
			if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF {
				break
			}
			p.next()
			sb.WriteString(t.Literal)
		}
		fileName = sb.String()
		if fileName == "" {
			return SetStmt{}, fmt.Errorf("line %d:%d: expected filename after '|'", letName.Line, letName.Col)
		}
	}

	p.skipNewlines()
	rb := p.next()
	if rb.Type != lexer.TokenRBrace {
		return SetStmt{}, fmt.Errorf("line %d:%d: expected '}' to close set block, got %q", rb.Line, rb.Col, rb.Literal)
	}

	return SetStmt{
		VarName:  varTok.Literal,
		LetName:  letName.Literal,
		FileName: fileName,
		Line:     tok.Line,
		Col:      tok.Col,
	}, nil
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

func (p *parser) parseDecl(tok lexer.Token) (DeclStmt, error) {
	varType := TypeInt
	switch tok.Literal {
	case "float":
		varType = TypeFloat
	case "string":
		varType = TypeString
	}
	nameTok := p.next()
	if nameTok.Type != lexer.TokenIdent {
		return DeclStmt{}, fmt.Errorf("line %d:%d: expected variable name after %q", tok.Line, tok.Col, tok.Literal)
	}
	stmt := DeclStmt{
		Type: varType,
		Name: nameTok.Literal,
		Line: tok.Line,
		Col:  tok.Col,
	}
	if p.peek().Type != lexer.TokenEqual {
		return stmt, nil
	}
	p.next()

	if varType == TypeString {
		valTok := p.next()
		if valTok.Type != lexer.TokenString && valTok.Type != lexer.TokenSingleString {
			return DeclStmt{}, fmt.Errorf("line %d:%d: expected string literal for 'string %s', got %q", valTok.Line, valTok.Col, nameTok.Literal, valTok.Literal)
		}
		stmt.StrVal = valTok.Literal
		return stmt, nil
	}

	neg := false
	if p.peek().Type == lexer.TokenMinus {
		neg = true
		p.next()
	}
	valTok := p.next()
	if varType == TypeInt {
		if valTok.Type != lexer.TokenInt {
			return DeclStmt{}, fmt.Errorf("line %d:%d: expected integer literal for 'int %s', got %q", valTok.Line, valTok.Col, nameTok.Literal, valTok.Literal)
		}
		v, err := strconv.ParseInt(valTok.Literal, 10, 64)
		if err != nil {
			return DeclStmt{}, fmt.Errorf("line %d:%d: invalid integer %q: %v", valTok.Line, valTok.Col, valTok.Literal, err)
		}
		if neg {
			v = -v
		}
		stmt.IntVal = v
	} else {
		if valTok.Type != lexer.TokenFloat && valTok.Type != lexer.TokenInt {
			return DeclStmt{}, fmt.Errorf("line %d:%d: expected float literal for 'float %s', got %q", valTok.Line, valTok.Col, nameTok.Literal, valTok.Literal)
		}
		v, err := strconv.ParseFloat(valTok.Literal, 64)
		if err != nil {
			return DeclStmt{}, fmt.Errorf("line %d:%d: invalid float %q: %v", valTok.Line, valTok.Col, valTok.Literal, err)
		}
		if neg {
			v = -v
		}
		stmt.FloatVal = v
	}
	return stmt, nil
}

func (p *parser) parseAssignOrInc(tok lexer.Token) (Stmt, bool, error) {
	switch p.peek().Type {
	case lexer.TokenEqual:
		p.next()
		expr, err := p.parseIntExpr()
		if err != nil {
			return nil, true, err
		}
		return AssignStmt{Name: tok.Literal, Expr: expr, Line: tok.Line, Col: tok.Col}, true, nil
	case lexer.TokenPlusPlus:
		p.next()
		return AssignStmt{
			Name: tok.Literal,
			Expr: IntExpr{
				Left:  IntOperand{IsVar: true, VarName: tok.Literal},
				Op:    "+",
				Right: IntOperand{IsVar: false, Imm: 1},
			},
			Line: tok.Line,
			Col:  tok.Col,
		}, true, nil
	case lexer.TokenMinusMinus:
		p.next()
		return AssignStmt{
			Name: tok.Literal,
			Expr: IntExpr{
				Left:  IntOperand{IsVar: true, VarName: tok.Literal},
				Op:    "-",
				Right: IntOperand{IsVar: false, Imm: 1},
			},
			Line: tok.Line,
			Col:  tok.Col,
		}, true, nil
	default:
		return nil, false, nil
	}
}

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

func (p *parser) parseWrite(tok lexer.Token, appendMode bool) (WriteStmt, error) {
	lp := p.next()
	if lp.Type != lexer.TokenLParen {
		return WriteStmt{}, fmt.Errorf("line %d:%d: expected '(' after 'write'", tok.Line, tok.Col)
	}
	targetTok := p.next()
	if targetTok.Type != lexer.TokenIdent {
		return WriteStmt{}, fmt.Errorf("line %d:%d: expected target name inside write(...)", targetTok.Line, targetTok.Col)
	}
	rp := p.next()
	if rp.Type != lexer.TokenRParen {
		return WriteStmt{}, fmt.Errorf("line %d:%d: expected ')' after %q, got %q", rp.Line, rp.Col, targetTok.Literal, rp.Literal)
	}

	p.skipNewlines()
	lb := p.next()
	if lb.Type != lexer.TokenLBrace {
		return WriteStmt{}, fmt.Errorf("line %d:%d: expected '{' after write(%s)", lb.Line, lb.Col, targetTok.Literal)
	}

	p.skipNewlines()
	// Check for single quoted string literal inside { ... }
	if cur := p.peek(); cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
		saved := p.pos
		p.next()
		p.skipNewlines()
		if p.peek().Type == lexer.TokenRBrace {
			p.next()
			return WriteStmt{
				Target:  targetTok.Literal,
				Content: cur.Literal,
				Append:  appendMode,
				Line:    tok.Line,
				Col:     tok.Col,
			}, nil
		}
		p.pos = saved
	}

	var sb strings.Builder
	tokCount := 0
	singleIdent := false
	needSpace := false
	for {
		t := p.peek()
		if t.Type == lexer.TokenEOF {
			return WriteStmt{}, fmt.Errorf("line %d:%d: expected '}' to close write block", t.Line, t.Col)
		}
		if t.Type == lexer.TokenRBrace {
			p.next()
			break
		}
		p.next()
		if t.Type == lexer.TokenNewline {
			if sb.Len() > 0 {
				sb.WriteByte('\n')
			}
			needSpace = false
			continue
		}
		if needSpace {
			sb.WriteByte(' ')
		}
		sb.WriteString(t.Literal)
		needSpace = true
		tokCount++
		singleIdent = tokCount == 1 && t.Type == lexer.TokenIdent
	}

	content := strings.TrimRight(sb.String(), "\n")
	if content != "" && !singleIdent {
		content += "\n"
	}

	return WriteStmt{
		Target:          targetTok.Literal,
		Content:         content,
		ContentMaybeVar: singleIdent,
		Append:          appendMode,
		Line:            tok.Line,
		Col:             tok.Col,
	}, nil
}

func (p *parser) parseArrowSource(op string, line, col int) (string, bool, error) {
	var src string
	var srcMaybeVar bool
	cur := p.peek()
	if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
		p.next()
		src = cur.Literal
	} else {
		var sb strings.Builder
		tokCount := 0
		for {
			t := p.peek()
			if t.Type == lexer.TokenMinusMinus {
				break
			}
			if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF {
				return "", false, fmt.Errorf("line %d:%d: expected '-->' in %s statement", line, col, op)
			}
			p.next()
			sb.WriteString(t.Literal)
			tokCount++
			srcMaybeVar = tokCount == 1 && t.Type == lexer.TokenIdent
		}
		src = sb.String()
	}
	if src == "" {
		return "", false, fmt.Errorf("line %d:%d: expected source path after '%s:'", line, col, op)
	}
	if p.peek().Type != lexer.TokenMinusMinus {
		t := p.peek()
		return "", false, fmt.Errorf("line %d:%d: expected '-->' after %s source, got %q", t.Line, t.Col, op, t.Literal)
	}
	p.next()
	if p.peek().Type != lexer.TokenGt {
		t := p.peek()
		return "", false, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	return src, srcMaybeVar, nil
}

func (p *parser) parseDestWithMode(op string, line, col int) (string, bool, bool, error) {
	var dest string
	var destMaybeVar bool
	cur := p.peek()
	if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
		p.next()
		dest = cur.Literal
	} else {
		var sb strings.Builder
		tokCount := 0
		for {
			t := p.peek()
			if t.Type == lexer.TokenNewline || t.Type == lexer.TokenRBrace || t.Type == lexer.TokenEOF {
				break
			}
			if t.Type == lexer.TokenIdent && (t.Literal == "overwrite" || t.Literal == "append") && tokCount > 0 {
				next := lexer.Token{Type: lexer.TokenEOF}
				if p.pos+1 < len(p.tokens) {
					next = p.tokens[p.pos+1]
				}
				if next.Type == lexer.TokenNewline || next.Type == lexer.TokenRBrace || next.Type == lexer.TokenEOF {
					break
				}
			}
			p.next()
			sb.WriteString(t.Literal)
			tokCount++
			destMaybeVar = tokCount == 1 && t.Type == lexer.TokenIdent
		}
		dest = sb.String()
	}
	if dest == "" {
		return "", false, false, fmt.Errorf("line %d:%d: expected destination path after '-->'", line, col)
	}
	modeTok := p.next()
	if modeTok.Type != lexer.TokenIdent || (modeTok.Literal != "overwrite" && modeTok.Literal != "append") {
		return "", false, false, fmt.Errorf("line %d:%d: expected 'overwrite' or 'append' at end of %s statement, got %q", modeTok.Line, modeTok.Col, op, modeTok.Literal)
	}
	if err := p.expectEndOfStmt(); err != nil {
		return "", false, false, err
	}
	return dest, destMaybeVar, modeTok.Literal == "append", nil
}
