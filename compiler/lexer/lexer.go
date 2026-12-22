package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType identifies the kind of lexical token.
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenIdent
	TokenColon
	TokenEqual
	TokenEqEq
	TokenBang
	TokenNotEq
	TokenLt
	TokenLtEq
	TokenGt
	TokenGtEq
	TokenPlus
	TokenPlusPlus
	TokenMinus
	TokenMinusMinus
	TokenArrow
	TokenPercent
	TokenLParen
	TokenRParen
	TokenLBrace
	TokenRBrace
	TokenComma
	TokenSemicolon
	TokenDot
	TokenPipe
	TokenSlash
	TokenStar
	TokenInt
	TokenFloat
	TokenString
	TokenSingleString
	TokenNewline
)

// Token represents a single lexical unit with source position.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Col     int
}

// Lex converts Rook source text into a slice of tokens.
func Lex(src string) ([]Token, error) {
	var tokens []Token
	line := 1
	col := 1
	i := 0

	for i < len(src) {
		ch := src[i]

		// Skip spaces and carriage returns/tabs.
		if ch == ' ' || ch == '\t' || ch == '\r' {
			i++
			col++
			continue
		}

		// Skip single-line comments starting with '//'.
		if ch == '/' && i+1 < len(src) && src[i+1] == '/' {
			i += 2
			col += 2
			for i < len(src) && src[i] != '\n' {
				i++
				col++
			}
			continue
		}

		// Skip multi-line comments delimited by '/*' and '*/'.
		if ch == '/' && i+1 < len(src) && src[i+1] == '*' {
			startLine := line
			startCol := col
			i += 2
			col += 2
			closed := false
			for i < len(src) {
				if src[i] == '*' && i+1 < len(src) && src[i+1] == '/' {
					i += 2
					col += 2
					closed = true
					break
				}
				if src[i] == '\n' {
					i++
					line++
					col = 1
					continue
				}
				i++
				col++
			}
			if !closed {
				return nil, fmt.Errorf("line %d:%d: unterminated block comment", startLine, startCol)
			}
			continue
		}

		if ch == '\n' {
			tokens = append(tokens, Token{
				Type:    TokenNewline,
				Literal: "\n",
				Line:    line,
				Col:     col,
			})
			i++
			line++
			col = 1
			continue
		}

		if ch == ':' {
			tokens = append(tokens, Token{
				Type:    TokenColon,
				Literal: ":",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if ch == '\'' {
			startCol := col
			startLine := line
			i++
			col++
			var sb strings.Builder
			closed := false
			for i < len(src) {
				c := src[i]
				if c == '\'' {
					i++
					col++
					closed = true
					break
				}
				if c == '\n' {
					return nil, fmt.Errorf("line %d:%d: unterminated single-quoted string", startLine, startCol)
				}
				if c == '\\' {
					i++
					col++
					if i >= len(src) {
						return nil, fmt.Errorf("line %d:%d: unterminated escape sequence", startLine, startCol)
					}
					esc := src[i]
					switch esc {
					case 'n':
						sb.WriteByte('\n')
					case 't':
						sb.WriteByte('\t')
					case '\\':
						sb.WriteByte('\\')
					case '\'':
						sb.WriteByte('\'')
					default:
						sb.WriteByte('\\')
						sb.WriteByte(esc)
					}
					i++
					col++
					continue
				}
				sb.WriteByte(c)
				i++
				col++
			}
			if !closed {
				return nil, fmt.Errorf("line %d:%d: unterminated single-quoted string", startLine, startCol)
			}
			tokens = append(tokens, Token{
				Type:    TokenSingleString,
				Literal: sb.String(),
				Line:    startLine,
				Col:     startCol,
			})
			continue
		}

		if ch == '"' {
			startCol := col
			startLine := line
			i++
			col++
			var sb strings.Builder
			closed := false
			for i < len(src) {
				c := src[i]
				if c == '"' {
					i++
					col++
					closed = true
					break
				}
				if c == '\n' {
					return nil, fmt.Errorf("line %d:%d: unterminated string literal", startLine, startCol)
				}
				if c == '\\' {
					i++
					col++
					if i >= len(src) {
						return nil, fmt.Errorf("line %d:%d: unterminated escape sequence", startLine, startCol)
					}
					esc := src[i]
					switch esc {
					case 'n':
						sb.WriteByte('\n')
					case 't':
						sb.WriteByte('\t')
					case '\\':
						sb.WriteByte('\\')
					case '"':
						sb.WriteByte('"')
					default:
						return nil, fmt.Errorf("line %d:%d: unknown escape sequence '\\%c'", line, col, esc)
					}
					i++
					col++
					continue
				}
				sb.WriteByte(c)
				i++
				col++
			}
			if !closed {
				return nil, fmt.Errorf("line %d:%d: unterminated string literal", startLine, startCol)
			}
			tokens = append(tokens, Token{
				Type:    TokenString,
				Literal: sb.String(),
				Line:    startLine,
				Col:     startCol,
			})
			continue
		}

		if ch == '=' {
			if i+1 < len(src) && src[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:    TokenEqEq,
					Literal: "==",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			tokens = append(tokens, Token{
				Type:    TokenEqual,
				Literal: "=",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if ch == '!' {
			if i+1 < len(src) && src[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:    TokenNotEq,
					Literal: "!=",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			tokens = append(tokens, Token{
				Type:    TokenBang,
				Literal: "!",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if ch == '<' {
			if i+1 < len(src) && src[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:    TokenLtEq,
					Literal: "<=",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			tokens = append(tokens, Token{
				Type:    TokenLt,
				Literal: "<",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if ch == '>' {
			if i+1 < len(src) && src[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:    TokenGtEq,
					Literal: ">=",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			tokens = append(tokens, Token{
				Type:    TokenGt,
				Literal: ">",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if ch == '+' {
			if i+1 < len(src) && src[i+1] == '+' {
				tokens = append(tokens, Token{
					Type:    TokenPlusPlus,
					Literal: "++",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			tokens = append(tokens, Token{
				Type:    TokenPlus,
				Literal: "+",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if ch == '%' {
			tokens = append(tokens, Token{Type: TokenPercent, Literal: "%", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '(' {
			tokens = append(tokens, Token{Type: TokenLParen, Literal: "(", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == ')' {
			tokens = append(tokens, Token{Type: TokenRParen, Literal: ")", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '{' {
			tokens = append(tokens, Token{Type: TokenLBrace, Literal: "{", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '}' {
			tokens = append(tokens, Token{Type: TokenRBrace, Literal: "}", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == ',' {
			tokens = append(tokens, Token{Type: TokenComma, Literal: ",", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == ';' {
			tokens = append(tokens, Token{Type: TokenSemicolon, Literal: ";", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '.' {
			tokens = append(tokens, Token{Type: TokenDot, Literal: ".", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '|' {
			tokens = append(tokens, Token{Type: TokenPipe, Literal: "|", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '/' {
			tokens = append(tokens, Token{Type: TokenSlash, Literal: "/", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '*' {
			tokens = append(tokens, Token{Type: TokenStar, Literal: "*", Line: line, Col: col})
			i++
			col++
			continue
		}

		if ch == '-' {
			if i+1 < len(src) && src[i+1] == '>' {
				tokens = append(tokens, Token{
					Type:    TokenArrow,
					Literal: "->",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			if i+1 < len(src) && src[i+1] == '-' {
				tokens = append(tokens, Token{
					Type:    TokenMinusMinus,
					Literal: "--",
					Line:    line,
					Col:     col,
				})
				i += 2
				col += 2
				continue
			}
			tokens = append(tokens, Token{
				Type:    TokenMinus,
				Literal: "-",
				Line:    line,
				Col:     col,
			})
			i++
			col++
			continue
		}

		if unicode.IsDigit(rune(ch)) {
			start := i
			startCol := col
			isFloat := false
			for i < len(src) && unicode.IsDigit(rune(src[i])) {
				i++
				col++
			}
			if i < len(src) && src[i] == '.' && i+1 < len(src) && unicode.IsDigit(rune(src[i+1])) {
				isFloat = true
				i++
				col++
				for i < len(src) && unicode.IsDigit(rune(src[i])) {
					i++
					col++
				}
			}
			tokType := TokenInt
			if isFloat {
				tokType = TokenFloat
			}
			tokens = append(tokens, Token{
				Type:    tokType,
				Literal: src[start:i],
				Line:    line,
				Col:     startCol,
			})
			continue
		}

		if isIdentStart(rune(ch)) {
			start := i
			startCol := col
			for i < len(src) && isIdentPart(rune(src[i])) {
				i++
				col++
			}
			tokens = append(tokens, Token{
				Type:    TokenIdent,
				Literal: src[start:i],
				Line:    line,
				Col:     startCol,
			})
			continue
		}

		return nil, fmt.Errorf("line %d:%d: unexpected character %q", line, col, ch)
	}

	tokens = append(tokens, Token{
		Type: TokenEOF,
		Line: line,
		Col:  col,
	})
	return tokens, nil
}

func isIdentStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

func isIdentPart(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
