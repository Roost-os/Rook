package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Roost-os/Rook/compiler/lexer"
)

// MkdirStmt represents `mkdir: /path/to/dir` or `mkdir: target`.
type MkdirStmt struct {
	Target   string
	MaybeVar bool
	Line     int
	Col      int
}

func (MkdirStmt) stmtNode() {}

// RmdirStmt represents `rmdir: /path/to/dir` or `rmdir: target` (with optional `-r`).
type RmdirStmt struct {
	Target    string
	MaybeVar  bool
	Recursive bool
	Line      int
	Col       int
}

func (RmdirStmt) stmtNode() {}

// ReadStmt represents `read: <target> --> <var>`.
type ReadStmt struct {
	Target   string
	MaybeVar bool
	DestVar  string
	Line     int
	Col      int
}

func (ReadStmt) stmtNode() {}

// ChmodStmt represents `chmod: 0755 --> <target>`.
type ChmodStmt struct {
	Mode     uint32
	ModeText string
	Target   string
	MaybeVar bool
	Line     int
	Col      int
}

func (ChmodStmt) stmtNode() {}

// ChownStmt represents `chown: 1000:1000 --> <target>` or `chown: user[:group] --> <target>`.
type ChownStmt struct {
	OwnerSpec string
	UID       uint32
	GID       uint32
	Numeric   bool
	Target    string
	MaybeVar  bool
	Line      int
	Col       int
}

func (ChownStmt) stmtNode() {}

func (p *parser) parseTargetOperand(op string, tok lexer.Token) (string, bool, error) {
	if p.peek().Type != lexer.TokenColon {
		return "", false, fmt.Errorf("line %d:%d: expected ':' after '%s'", tok.Line, tok.Col, op)
	}
	p.next()
	return p.parseTargetValue(op, tok)
}

func (p *parser) parseTargetValue(op string, tok lexer.Token) (string, bool, error) {
	cur := p.peek()
	if cur.Type == lexer.TokenString || cur.Type == lexer.TokenSingleString {
		p.next()
		if err := p.expectEndOfStmt(); err != nil {
			return "", false, err
		}
		return cur.Literal, false, nil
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
		return "", false, fmt.Errorf("line %d:%d: expected path or variable after '%s:'", tok.Line, tok.Col, op)
	}
	return sb.String(), singleIdent, nil
}

func (p *parser) parseChmod(tok lexer.Token) (ChmodStmt, error) {
	if p.peek().Type != lexer.TokenColon {
		return ChmodStmt{}, fmt.Errorf("line %d:%d: expected ':' after 'chmod'", tok.Line, tok.Col)
	}
	p.next()
	modeTok := p.next()
	if modeTok.Type != lexer.TokenInt {
		return ChmodStmt{}, fmt.Errorf("line %d:%d: expected octal mode after 'chmod:', got %q", modeTok.Line, modeTok.Col, modeTok.Literal)
	}
	modeVal, err := strconv.ParseUint(modeTok.Literal, 8, 32)
	if err != nil {
		return ChmodStmt{}, fmt.Errorf("line %d:%d: invalid octal mode %q: %v", modeTok.Line, modeTok.Col, modeTok.Literal, err)
	}
	if p.peek().Type != lexer.TokenMinusMinus {
		t := p.peek()
		return ChmodStmt{}, fmt.Errorf("line %d:%d: expected '-->' after mode, got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	if p.peek().Type != lexer.TokenGt {
		t := p.peek()
		return ChmodStmt{}, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	target, maybeVar, err := p.parseTargetValue("chmod", tok)
	if err != nil {
		return ChmodStmt{}, err
	}
	return ChmodStmt{
		Mode:     uint32(modeVal),
		ModeText: modeTok.Literal,
		Target:   target,
		MaybeVar: maybeVar,
		Line:     tok.Line,
		Col:      tok.Col,
	}, nil
}

func (p *parser) parseChown(tok lexer.Token) (ChownStmt, error) {
	if p.peek().Type != lexer.TokenColon {
		return ChownStmt{}, fmt.Errorf("line %d:%d: expected ':' after 'chown'", tok.Line, tok.Col)
	}
	p.next()
	uidTok := p.next()
	if uidTok.Type != lexer.TokenInt && uidTok.Type != lexer.TokenIdent {
		return ChownStmt{}, fmt.Errorf("line %d:%d: expected user or uid after 'chown:', got %q", uidTok.Line, uidTok.Col, uidTok.Literal)
	}
	var gidTok lexer.Token
	hasGroup := false
	if p.peek().Type == lexer.TokenColon {
		p.next()
		gidTok = p.next()
		if gidTok.Type != lexer.TokenInt && gidTok.Type != lexer.TokenIdent {
			return ChownStmt{}, fmt.Errorf("line %d:%d: expected group or gid after ':', got %q", gidTok.Line, gidTok.Col, gidTok.Literal)
		}
		hasGroup = true
	}

	numeric := false
	var uid, gid uint64
	ownerSpec := uidTok.Literal
	if hasGroup {
		ownerSpec += ":" + gidTok.Literal
	}
	if uidTok.Type == lexer.TokenInt && hasGroup && gidTok.Type == lexer.TokenInt {
		var err error
		uid, err = strconv.ParseUint(uidTok.Literal, 10, 32)
		if err != nil {
			return ChownStmt{}, fmt.Errorf("line %d:%d: invalid uid %q: %v", uidTok.Line, uidTok.Col, uidTok.Literal, err)
		}
		gid, err = strconv.ParseUint(gidTok.Literal, 10, 32)
		if err != nil {
			return ChownStmt{}, fmt.Errorf("line %d:%d: invalid gid %q: %v", gidTok.Line, gidTok.Col, gidTok.Literal, err)
		}
		numeric = true
	}

	if p.peek().Type != lexer.TokenMinusMinus {
		t := p.peek()
		return ChownStmt{}, fmt.Errorf("line %d:%d: expected '-->' after owner, got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	if p.peek().Type != lexer.TokenGt {
		t := p.peek()
		return ChownStmt{}, fmt.Errorf("line %d:%d: expected '>' in '-->', got %q", t.Line, t.Col, t.Literal)
	}
	p.next()
	target, maybeVar, err := p.parseTargetValue("chown", tok)
	if err != nil {
		return ChownStmt{}, err
	}
	return ChownStmt{
		OwnerSpec: ownerSpec,
		UID:       uint32(uid),
		GID:       uint32(gid),
		Numeric:   numeric,
		Target:    target,
		MaybeVar:  maybeVar,
		Line:      tok.Line,
		Col:       tok.Col,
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
				Target:       targetTok.Literal,
				Content:      cur.Literal,
				SingleQuoted: cur.Type == lexer.TokenSingleString,
				Append:       appendMode,
				Line:         tok.Line,
				Col:          tok.Col,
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
