package lexer

import "testing"

func TestLexShow(t *testing.T) {
	src := "// single line comment\n/* multi\nline comment */\nshow: \"helloworld\"\n"
	tokens, err := Lex(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []struct {
		typ TokenType
		lit string
	}{
		{TokenNewline, "\n"},
		{TokenNewline, "\n"},
		{TokenIdent, "show"},
		{TokenColon, ":"},
		{TokenString, "helloworld"},
		{TokenNewline, "\n"},
		{TokenEOF, ""},
	}

	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(tokens), len(want))
	}

	for i, w := range want {
		if tokens[i].Type != w.typ || tokens[i].Literal != w.lit {
			t.Errorf("token[%d] = (%v, %q), want (%v, %q)", i, tokens[i].Type, tokens[i].Literal, w.typ, w.lit)
		}
	}
}

func TestLexUnterminatedBlockComment(t *testing.T) {
	_, err := Lex("/* unclosed")
	if err == nil {
		t.Fatal("expected error for unterminated block comment, got nil")
	}
}

func TestLexHashIsRejected(t *testing.T) {
	_, err := Lex("# old comment\n")
	if err == nil {
		t.Fatal("expected error for '#' character, got nil")
	}
}

func TestLexUnterminatedString(t *testing.T) {
	_, err := Lex(`show: "unterminated`)
	if err == nil {
		t.Fatal("expected error for unterminated string, got nil")
	}
}
