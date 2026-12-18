package parser

import (
	"testing"

	"github.com/TattvaOrg/Rook/internal/lexer"
)

func TestParseShow(t *testing.T) {
	tokens, err := lexer.Lex("show: \"helloworld\"\nshow: a\n")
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
	if !ok || first.IsVar || first.Text != "helloworld" {
		t.Errorf("stmt[0] = %#v, want ShowStmt{Text: \"helloworld\"}", prog.Statements[0])
	}

	second, ok := prog.Statements[1].(ShowStmt)
	if !ok || !second.IsVar || second.VarName != "a" {
		t.Errorf("stmt[1] = %#v, want ShowStmt{IsVar: true, VarName: \"a\"}", prog.Statements[1])
	}
}

func TestParseDeclAndTake(t *testing.T) {
	tokens, err := lexer.Lex("int a = 10\nfloat b = 10.10\ntake :a\n")
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 3 {
		t.Fatalf("got %d statements, want 3", len(prog.Statements))
	}
	d0 := prog.Statements[0].(DeclStmt)
	if d0.Type != TypeInt || d0.Name != "a" || d0.IntVal != 10 {
		t.Errorf("unexpected decl[0]: %#v", d0)
	}
	d1 := prog.Statements[1].(DeclStmt)
	if d1.Type != TypeFloat || d1.Name != "b" || d1.FloatVal != 10.10 {
		t.Errorf("unexpected decl[1]: %#v", d1)
	}
	tk := prog.Statements[2].(TakeStmt)
	if tk.VarName != "a" {
		t.Errorf("unexpected take: %#v", tk)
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
