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

func TestLexDeclAndTake(t *testing.T) {
	src := "int a = 10\nfloat b = 10.10\ntake :a\n"
	tokens, err := Lex(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenIdent || tokens[0].Literal != "int" {
		t.Fatalf("expected 'int', got %#v", tokens[0])
	}
	if tokens[3].Type != TokenInt || tokens[3].Literal != "10" {
		t.Fatalf("expected int 10, got %#v", tokens[3])
	}
	if tokens[8].Type != TokenFloat || tokens[8].Literal != "10.10" {
		t.Fatalf("expected float 10.10, got %#v", tokens[8])
	}
}

func TestLexUnterminatedString(t *testing.T) {
	_, err := Lex(`show: "unterminated`)
	if err == nil {
		t.Fatal("expected error for unterminated string, got nil")
	}
}

func TestLexSingleQuotedString(t *testing.T) {
	tokens, err := Lex("run: 'ls -la'\ntake : 'run()'\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[2].Type != TokenSingleString || tokens[2].Literal != "ls -la" {
		t.Fatalf("expected single string 'ls -la', got %#v", tokens[2])
	}
	if tokens[6].Type != TokenSingleString || tokens[6].Literal != "run()" {
		t.Fatalf("expected single string 'run()', got %#v", tokens[6])
	}
}
