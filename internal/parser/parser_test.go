package parser

import (
	"testing"

	"github.com/TattvaOrg/Rook/internal/lexer"
)

func TestParseShow(t *testing.T) {
	tokens, err := lexer.Lex("show: \"helloworld\"\nshow: \"again\"\n")
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}

	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(prog.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(prog.Statements))
	}

	first, ok := prog.Statements[0].(ShowStmt)
	if !ok || first.Text != "helloworld" {
		t.Errorf("stmt[0] = %#v, want ShowStmt{Text: \"helloworld\"}", prog.Statements[0])
	}
}

func TestParseUnknownHandler(t *testing.T) {
	tokens, err := lexer.Lex("unknown: \"test\"")
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	if _, err := Parse(tokens); err == nil {
		t.Fatal("expected error for unknown handler, got nil")
	}
}
