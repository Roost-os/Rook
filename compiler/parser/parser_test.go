package parser

import (
	"testing"

	"github.com/Roost-os/Rook/compiler/lexer"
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

func TestParseDeclWithoutInitAndCppFor(t *testing.T) {
	src := `
int a
float b
take: a
for (int i = 0; i < 3; i++) {
    show: i
}
while (a > 0) {
    a--
}
do {
    a++
} while (a < 2);
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 6 {
		t.Fatalf("got %d statements, want 6", len(prog.Statements))
	}
	d0 := prog.Statements[0].(DeclStmt)
	if d0.Type != TypeInt || d0.Name != "a" || d0.IntVal != 0 {
		t.Errorf("unexpected decl[0]: %#v", d0)
	}
	d1 := prog.Statements[1].(DeclStmt)
	if d1.Type != TypeFloat || d1.Name != "b" || d1.FloatVal != 0 {
		t.Errorf("unexpected decl[1]: %#v", d1)
	}
}

func TestParseLoops(t *testing.T) {
	src := `
int n = 3
loop(n) {
    show: "hi"
}
for i in range(1, 4) {
    show: i
}
while n > 0 {
    n = n - 1
}
do {
    n = n + 1
} while n < 2
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 5 {
		t.Fatalf("got %d statements, want 5", len(prog.Statements))
	}
}

func TestParseIncludeLetSet(t *testing.T) {
	src := `
let(hello) {
    include {
        path=/home/cachy/rook/hello.rk
        "/home/cachy/rook/other.rk"
    }
}
let(mods) {
    include { path=/home/cachy/rook }
}
set { a = let.hello }
set { b = let.mods|hello.rk }
set { all = let.mods|* }
loop(5) {
    a
    b
}
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 6 {
		t.Fatalf("got %d statements, want 6", len(prog.Statements))
	}
	let0 := prog.Statements[0].(LetStmt)
	if let0.Name != "hello" || len(let0.Includes[0].Paths) != 2 {
		t.Fatalf("unexpected let0: %#v", let0)
	}
	set1 := prog.Statements[3].(SetStmt)
	if set1.VarName != "b" || set1.LetName != "mods" || set1.FileName != "hello.rk" {
		t.Fatalf("unexpected set1: %#v", set1)
	}
	set2 := prog.Statements[4].(SetStmt)
	if set2.VarName != "all" || set2.LetName != "mods" || set2.FileName != "*" {
		t.Fatalf("unexpected set2: %#v", set2)
	}
}

func TestParseIfElseIfElse(t *testing.T) {
	src := `
int a = 5
if (a < 0) {
    show: "neg"
} else if (a == 5) {
    show: "five"
} else {
    show: "other"
}
`
	tokens, err := lexer.Lex(src)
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
	ifStmt := prog.Statements[1].(IfStmt)
	if len(ifStmt.Branches) != 2 || len(ifStmt.ElseBody) != 1 {
		t.Fatalf("unexpected ifStmt: %#v", ifStmt)
	}
}

func TestParseRun(t *testing.T) {
	tokens, err := lexer.Lex("run: \"echo hello\"\n")
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 1 {
		t.Fatalf("got %d statements, want 1", len(prog.Statements))
	}
	r, ok := prog.Statements[0].(RunStmt)
	if !ok || r.Cmd != "echo hello" {
		t.Fatalf("unexpected stmt: %#v", prog.Statements[0])
	}
}

func TestParseSingleQuoteAndDynamicRun(t *testing.T) {
	src := `
run: 'echo one'
run('echo two')
take : 'run()'
run()
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 4 {
		t.Fatalf("got %d statements, want 4", len(prog.Statements))
	}
	if r, ok := prog.Statements[0].(RunStmt); !ok || r.Cmd != "echo one" {
		t.Fatalf("stmt[0] = %#v", prog.Statements[0])
	}
	if r, ok := prog.Statements[1].(RunStmt); !ok || r.Cmd != "echo two" {
		t.Fatalf("stmt[1] = %#v", prog.Statements[1])
	}
	if _, ok := prog.Statements[2].(TakeRunStmt); !ok {
		t.Fatalf("stmt[2] = %#v, want TakeRunStmt", prog.Statements[2])
	}
	if _, ok := prog.Statements[3].(RunDynamicStmt); !ok {
		t.Fatalf("stmt[3] = %#v, want RunDynamicStmt", prog.Statements[3])
	}
}

func TestParseFuncAndTakeCall(t *testing.T) {
	src := `
func cli { take: 'run()' run() }
cli()
take: cli()
take : a.cli()
loop(2) {
    a
}
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 5 {
		t.Fatalf("got %d statements, want 5", len(prog.Statements))
	}
	fn := prog.Statements[0].(FuncStmt)
	if fn.Name != "cli" || len(fn.Body) != 2 {
		t.Fatalf("unexpected func: %#v", fn)
	}
	tc1 := prog.Statements[2].(TakeCallStmt)
	if tc1.Alias != "" || tc1.FuncName != "cli" {
		t.Fatalf("unexpected take: cli(): %#v", tc1)
	}
	tc2 := prog.Statements[3].(TakeCallStmt)
	if tc2.Alias != "a" || tc2.FuncName != "cli" {
		t.Fatalf("unexpected take: a.cli(): %#v", tc2)
	}
}

func TestParseStringVar(t *testing.T) {
	src := `
string name = "arch"
string empty
take: empty
show: name
run(empty)
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 5 {
		t.Fatalf("got %d statements, want 5", len(prog.Statements))
	}
	d0 := prog.Statements[0].(DeclStmt)
	if d0.Type != TypeString || d0.Name != "name" || d0.StrVal != "arch" {
		t.Fatalf("unexpected decl[0]: %#v", d0)
	}
	r := prog.Statements[4].(RunStmt)
	if !r.IsVar || r.VarName != "empty" {
		t.Fatalf("unexpected run stmt: %#v", r)
	}
}

func TestParseMathFloatAndBreakContinue(t *testing.T) {
	src := `
int a = 10
a = a * 2
a = a / 4
a = a % 3
float f = 1.5
f = f + 2.5
for (int i = 0; i < 5; i++) {
    if (i == 1) {
        continue
    }
    if (i == 3) {
        break
    }
}
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 7 {
		t.Fatalf("got %d statements, want 7", len(prog.Statements))
	}
}

func TestParseCreate(t *testing.T) {
	src := `
create: /tmp/rook-test/features.txt
create: "/tmp/rook-test/other.txt"
string p = "/tmp/rook-test/var.txt"
create: p
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 4 {
		t.Fatalf("got %d statements, want 4", len(prog.Statements))
	}
	c0 := prog.Statements[0].(CreateStmt)
	if c0.Path != "/tmp/rook-test/features.txt" || c0.MaybeVar {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c3 := prog.Statements[3].(CreateStmt)
	if c3.Path != "p" || !c3.MaybeVar {
		t.Fatalf("unexpected c3: %#v", c3)
	}
}

func TestParseWrite(t *testing.T) {
	src := `
write(a) {hello world}
write(p) {
    "quoted text"
}
`
	tokens, err := lexer.Lex(src)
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
	w0 := prog.Statements[0].(WriteStmt)
	if w0.Target != "a" || w0.Content != "hello world\n" || w0.Append {
		t.Fatalf("unexpected w0: %#v", w0)
	}
	w1 := prog.Statements[1].(WriteStmt)
	if w1.Target != "p" || w1.Content != "quoted text" {
		t.Fatalf("unexpected w1: %#v", w1)
	}
}

func TestParseDelete(t *testing.T) {
	src := `
delete: a
delete: /tmp/foo.txt
`
	tokens, err := lexer.Lex(src)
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
	d0 := prog.Statements[0].(DeleteStmt)
	if d0.Target != "a" || !d0.MaybeVar {
		t.Fatalf("unexpected d0: %#v", d0)
	}
	d1 := prog.Statements[1].(DeleteStmt)
	if d1.Target != "/tmp/foo.txt" || d1.MaybeVar {
		t.Fatalf("unexpected d1: %#v", d1)
	}
}

func TestParseEdit(t *testing.T) {
	src := `edit: a --> write(a) {appended line}`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 1 {
		t.Fatalf("got %d statements, want 1", len(prog.Statements))
	}
	ws := prog.Statements[0].(WriteStmt)
	if ws.Target != "a" || ws.Content != "appended line\n" || !ws.Append {
		t.Fatalf("unexpected edit stmt: %#v", ws)
	}
}

func TestParseExists(t *testing.T) {
	src := `
if (exists(a)) {
	show: "yes"
} else if (!exists(b)) {
	show: "no"
}
while (exists(c)) {
	show: "loop"
}
`
	tokens, err := lexer.Lex(src)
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
	is := prog.Statements[0].(IfStmt)
	if is.Branches[0].Cond.Kind != "exists" || is.Branches[0].Cond.Target != "a" || is.Branches[0].Cond.Negated {
		t.Fatalf("unexpected branch 0 cond: %#v", is.Branches[0].Cond)
	}
	if is.Branches[1].Cond.Kind != "exists" || is.Branches[1].Cond.Target != "b" || !is.Branches[1].Cond.Negated {
		t.Fatalf("unexpected branch 1 cond: %#v", is.Branches[1].Cond)
	}
	ws := prog.Statements[1].(WhileStmt)
	if ws.Cond.Kind != "exists" || ws.Cond.Target != "c" || ws.Cond.Negated {
		t.Fatalf("unexpected while cond: %#v", ws.Cond)
	}
}

func TestParseIsRoot(t *testing.T) {
	src := `
if (is_root()) {
	show: "root"
} else if (!is_root()) {
	show: "user"
}
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 1 {
		t.Fatalf("got %d statements, want 1", len(prog.Statements))
	}
	is := prog.Statements[0].(IfStmt)
	if is.Branches[0].Cond.Kind != "is_root" || is.Branches[0].Cond.Negated {
		t.Fatalf("unexpected branch 0 cond: %#v", is.Branches[0].Cond)
	}
	if is.Branches[1].Cond.Kind != "is_root" || !is.Branches[1].Cond.Negated {
		t.Fatalf("unexpected branch 1 cond: %#v", is.Branches[1].Cond)
	}
}

func TestParseLink(t *testing.T) {
	src := `
link: /etc/rook/a.rk --> /tmp/a.rk
link: srcVar --> dstVar
`
	tokens, err := lexer.Lex(src)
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
	l0 := prog.Statements[0].(LinkStmt)
	if l0.Source != "/etc/rook/a.rk" || l0.SourceMaybeVar || l0.Dest != "/tmp/a.rk" || l0.DestMaybeVar {
		t.Fatalf("unexpected l0: %#v", l0)
	}
	l1 := prog.Statements[1].(LinkStmt)
	if l1.Source != "srcVar" || !l1.SourceMaybeVar || l1.Dest != "dstVar" || !l1.DestMaybeVar {
		t.Fatalf("unexpected l1: %#v", l1)
	}
}

func TestParseCopy(t *testing.T) {
	src := `
copy: /tmp/a.txt --> /tmp/b.txt overwrite
copy: srcVar --> dstVar append
`
	tokens, err := lexer.Lex(src)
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
	c0 := prog.Statements[0].(CopyStmt)
	if c0.Source != "/tmp/a.txt" || c0.Dest != "/tmp/b.txt" || c0.Append {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c1 := prog.Statements[1].(CopyStmt)
	if c1.Source != "srcVar" || !c1.SourceMaybeVar || c1.Dest != "dstVar" || !c1.DestMaybeVar || !c1.Append {
		t.Fatalf("unexpected c1: %#v", c1)
	}
}

func TestParseMove(t *testing.T) {
	src := `
move: /tmp/a.txt --> /tmp/b.txt overwrite
move: srcVar --> dstVar append
`
	tokens, err := lexer.Lex(src)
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
	m0 := prog.Statements[0].(MoveStmt)
	if m0.Source != "/tmp/a.txt" || m0.Dest != "/tmp/b.txt" || m0.Append {
		t.Fatalf("unexpected m0: %#v", m0)
	}
	m1 := prog.Statements[1].(MoveStmt)
	if m1.Source != "srcVar" || !m1.SourceMaybeVar || m1.Dest != "dstVar" || !m1.DestMaybeVar || !m1.Append {
		t.Fatalf("unexpected m1: %#v", m1)
	}
}

func TestParseCapture(t *testing.T) {
	src := `
capture: 'uname -r' --> kernel
capture: cmdVar --> out
`
	tokens, err := lexer.Lex(src)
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
	c0 := prog.Statements[0].(CaptureStmt)
	if c0.Cmd != "uname -r" || c0.IsVar || c0.Target != "kernel" {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c1 := prog.Statements[1].(CaptureStmt)
	if c1.Cmd != "cmdVar" || !c1.IsVar || c1.Target != "out" {
		t.Fatalf("unexpected c1: %#v", c1)
	}
}

func TestParseWhen(t *testing.T) {
	src := `
when (exists(a)) --> run: 'ls'
when (a > 5) --> show: "big"
`
	tokens, err := lexer.Lex(src)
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
	w0 := prog.Statements[0].(WhenStmt)
	if w0.Cond.Kind != "exists" || w0.Cond.Target != "a" {
		t.Fatalf("unexpected w0 cond: %#v", w0.Cond)
	}
	if _, ok := w0.Body.(RunStmt); !ok {
		t.Fatalf("expected RunStmt body, got %T", w0.Body)
	}
	w1 := prog.Statements[1].(WhenStmt)
	if w1.Cond.Op != ">" {
		t.Fatalf("unexpected w1 cond: %#v", w1.Cond)
	}
	if _, ok := w1.Body.(ShowStmt); !ok {
		t.Fatalf("expected ShowStmt body, got %T", w1.Body)
	}
}

func TestParseExit(t *testing.T) {
	src := `
exit: 1
exit: status
`
	tokens, err := lexer.Lex(src)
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
	e0 := prog.Statements[0].(ExitStmt)
	if e0.Code.IsVar || e0.Code.Imm != 1 {
		t.Fatalf("unexpected e0: %#v", e0)
	}
	e1 := prog.Statements[1].(ExitStmt)
	if !e1.Code.IsVar || e1.Code.VarName != "status" {
		t.Fatalf("unexpected e1: %#v", e1)
	}
}

func TestParseArg(t *testing.T) {
	src := `
arg(1) --> first
arg(i) --> item
`
	tokens, err := lexer.Lex(src)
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
	a0 := prog.Statements[0].(ArgStmt)
	if a0.Index.IsVar || a0.Index.Imm != 1 || a0.Target != "first" {
		t.Fatalf("unexpected a0: %#v", a0)
	}
	a1 := prog.Statements[1].(ArgStmt)
	if !a1.Index.IsVar || a1.Index.VarName != "i" || a1.Target != "item" {
		t.Fatalf("unexpected a1: %#v", a1)
	}
}

func TestParseStringArgDecl(t *testing.T) {
	src := `string first = arg(1)`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	d := prog.Statements[0].(DeclStmt)
	if d.Type != TypeString || d.Name != "first" || !d.HasArg || d.ArgIndex.Imm != 1 {
		t.Fatalf("unexpected decl: %#v", d)
	}
}

func TestParseMkdir(t *testing.T) {
	src := `
mkdir: /tmp/a/b
mkdir: dirVar
`
	tokens, err := lexer.Lex(src)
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
	m0 := prog.Statements[0].(MkdirStmt)
	if m0.Target != "/tmp/a/b" || m0.MaybeVar {
		t.Fatalf("unexpected m0: %#v", m0)
	}
	m1 := prog.Statements[1].(MkdirStmt)
	if m1.Target != "dirVar" || !m1.MaybeVar {
		t.Fatalf("unexpected m1: %#v", m1)
	}
}

func TestParseRmdir(t *testing.T) {
	src := `
rmdir: /tmp/empty_dir
rmdir: dirVar
`
	tokens, err := lexer.Lex(src)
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
	r0 := prog.Statements[0].(RmdirStmt)
	if r0.Target != "/tmp/empty_dir" || r0.MaybeVar || r0.Recursive {
		t.Fatalf("unexpected r0: %#v", r0)
	}
	r1 := prog.Statements[1].(RmdirStmt)
	if r1.Target != "dirVar" || !r1.MaybeVar || r1.Recursive {
		t.Fatalf("unexpected r1: %#v", r1)
	}
}

func TestParseRmdirRecursive(t *testing.T) {
	src := `
rmdir: -r /tmp/tree
rmdir: -r dirVar
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	r0 := prog.Statements[0].(RmdirStmt)
	if r0.Target != "/tmp/tree" || r0.MaybeVar || !r0.Recursive {
		t.Fatalf("unexpected r0: %#v", r0)
	}
	r1 := prog.Statements[1].(RmdirStmt)
	if r1.Target != "dirVar" || !r1.MaybeVar || !r1.Recursive {
		t.Fatalf("unexpected r1: %#v", r1)
	}
}

func TestParseChmod(t *testing.T) {
	src := `
chmod: 0755 --> /tmp/script.sh
chmod: 644 --> fileVar
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	c0 := prog.Statements[0].(ChmodStmt)
	if c0.Mode != 0755 || c0.Target != "/tmp/script.sh" || c0.MaybeVar {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c1 := prog.Statements[1].(ChmodStmt)
	if c1.Mode != 0644 || c1.Target != "fileVar" || !c1.MaybeVar {
		t.Fatalf("unexpected c1: %#v", c1)
	}
}

func TestParseChownNumeric(t *testing.T) {
	src := `
chown: 1000:1000 --> /tmp/app.rk
chown: 0:0 --> fileVar
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	c0 := prog.Statements[0].(ChownStmt)
	if !c0.Numeric || c0.UID != 1000 || c0.GID != 1000 || c0.Target != "/tmp/app.rk" {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c1 := prog.Statements[1].(ChownStmt)
	if !c1.Numeric || c1.UID != 0 || c1.GID != 0 || c1.Target != "fileVar" || !c1.MaybeVar {
		t.Fatalf("unexpected c1: %#v", c1)
	}
}

func TestParseChownNames(t *testing.T) {
	src := `
chown: root:root --> /tmp/app.rk
chown: root --> fileVar
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	c0 := prog.Statements[0].(ChownStmt)
	if c0.Numeric || c0.OwnerSpec != "root:root" || c0.Target != "/tmp/app.rk" {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c1 := prog.Statements[1].(ChownStmt)
	if c1.Numeric || c1.OwnerSpec != "root" || c1.Target != "fileVar" || !c1.MaybeVar {
		t.Fatalf("unexpected c1: %#v", c1)
	}
}

func TestParseGetEnv(t *testing.T) {
	src := `
get_env: HOME --> homeDir
get_env: "ROOK_MODE" --> mode
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	g0 := prog.Statements[0].(GetEnvStmt)
	if g0.Key != "HOME" || g0.Target != "homeDir" {
		t.Fatalf("unexpected g0: %#v", g0)
	}
	g1 := prog.Statements[1].(GetEnvStmt)
	if g1.Key != "ROOK_MODE" || g1.Target != "mode" {
		t.Fatalf("unexpected g1: %#v", g1)
	}
}

func TestParseSetEnv(t *testing.T) {
	src := `
set_env: ROOK_MODE = "fast"
set_env: ROOK_USER = userVar
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	s0 := prog.Statements[0].(SetEnvStmt)
	if s0.Key != "ROOK_MODE" || s0.Value != "fast" || s0.IsVar {
		t.Fatalf("unexpected s0: %#v", s0)
	}
	s1 := prog.Statements[1].(SetEnvStmt)
	if s1.Key != "ROOK_USER" || s1.Value != "userVar" || !s1.IsVar {
		t.Fatalf("unexpected s1: %#v", s1)
	}
}

func TestParseStringCmp(t *testing.T) {
	src := `
if (cmd == "install") {
	show: "ok"
}
when ("a" != b) --> show: "diff"
when (a == b) --> show: "same"
`
	tokens, err := lexer.Lex(src)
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
	is := prog.Statements[0].(IfStmt)
	if is.Branches[0].Cond.Kind != "str_cmp" || !is.Branches[0].Cond.StrLeftIsVar || is.Branches[0].Cond.StrRight != "install" {
		t.Fatalf("unexpected if cond: %#v", is.Branches[0].Cond)
	}
	w0 := prog.Statements[1].(WhenStmt)
	if w0.Cond.Kind != "str_cmp" || w0.Cond.StrLeft != "a" || !w0.Cond.StrRightIsVar || w0.Cond.Op != "!=" {
		t.Fatalf("unexpected w0 cond: %#v", w0.Cond)
	}
}

func TestParseRead(t *testing.T) {
	src := `
string content
string p = "/tmp/test.txt"
read: /tmp/foo.txt --> content
read: p --> content
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(prog.Statements) != 4 {
		t.Fatalf("got %d statements, want 4", len(prog.Statements))
	}
	r0 := prog.Statements[2].(ReadStmt)
	if r0.Target != "/tmp/foo.txt" || r0.MaybeVar || r0.DestVar != "content" {
		t.Fatalf("unexpected r0: %#v", r0)
	}
	r1 := prog.Statements[3].(ReadStmt)
	if r1.Target != "p" || !r1.MaybeVar || r1.DestVar != "content" {
		t.Fatalf("unexpected r1: %#v", r1)
	}
}

func TestParseContains(t *testing.T) {
	src := `
if (contains(/tmp/a.txt, "hello")) {
	show: "yes"
}
when (!contains(p, needle)) --> show: "no"
`
	tokens, err := lexer.Lex(src)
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
	c0 := prog.Statements[0].(IfStmt).Branches[0].Cond
	if c0.Kind != "contains" || c0.Negated || c0.StrLeft != "/tmp/a.txt" || c0.StrLeftIsVar || c0.StrRight != "hello" || c0.StrRightIsVar {
		t.Fatalf("unexpected c0: %#v", c0)
	}
	c1 := prog.Statements[1].(WhenStmt).Cond
	if c1.Kind != "contains" || !c1.Negated || c1.StrLeft != "p" || !c1.StrLeftIsVar || c1.StrRight != "needle" || !c1.StrRightIsVar {
		t.Fatalf("unexpected c1: %#v", c1)
	}
}

func TestParseHasCmd(t *testing.T) {
	src := `
if (has_cmd("sh")) {
	show: "yes"
}
when (!has_cmd(cmdName)) --> show: "missing"
`
	tokens, err := lexer.Lex(src)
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
	h0 := prog.Statements[0].(IfStmt).Branches[0].Cond
	if h0.Kind != "has_cmd" || h0.Negated || h0.StrLeft != "sh" || h0.StrLeftIsVar {
		t.Fatalf("unexpected h0: %#v", h0)
	}
	h1 := prog.Statements[1].(WhenStmt).Cond
	if h1.Kind != "has_cmd" || !h1.Negated || h1.StrLeft != "cmdName" || !h1.StrLeftIsVar {
		t.Fatalf("unexpected h1: %#v", h1)
	}
}

func TestParseSleep(t *testing.T) {
	src := `
int sec = 2
sleep: 1
sleep: sec
`
	tokens, err := lexer.Lex(src)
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
	s1 := prog.Statements[1].(SleepStmt)
	if s1.Seconds.IsVar || s1.Seconds.Imm != 1 {
		t.Fatalf("unexpected s1: %#v", s1)
	}
	s2 := prog.Statements[2].(SleepStmt)
	if !s2.Seconds.IsVar || s2.Seconds.VarName != "sec" {
		t.Fatalf("unexpected s2: %#v", s2)
	}
}
