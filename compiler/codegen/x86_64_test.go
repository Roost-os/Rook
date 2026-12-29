package codegen

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Roost-os/Rook/compiler/elf"
	"github.com/Roost-os/Rook/compiler/ir"
	"github.com/Roost-os/Rook/compiler/lexer"
	"github.com/Roost-os/Rook/compiler/parser"
)

func compileAndRun(t *testing.T, src string, stdin string) string {
	t.Helper()
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	mod, err := ir.Lower(prog)
	if err != nil {
		t.Fatalf("ir error: %v", err)
	}
	payload, bssSize, err := CompileX86_64(mod)
	if err != nil {
		t.Fatalf("codegen error: %v", err)
	}

	binPath := filepath.Join(t.TempDir(), "testbin")
	if err := elf.WriteExecutable(binPath, payload, bssSize); err != nil {
		t.Fatalf("write elf error: %v", err)
	}

	cmd := exec.Command(binPath)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run error: %v (output: %q)", err, string(out))
	}
	return string(out)
}

func TestVarsShowAndTake(t *testing.T) {
	src := `
int a = 10
float b = 10.10
show: a
show: b
take :a
take: b
show: a
show: b
`
	got := compileAndRun(t, src, "-42\n3.14\n")
	want := "10\n10.1\n-42\n3.14\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestLoops(t *testing.T) {
	src := `
// Repeat loop with dynamic take: n and nested take inside loop
int n = 0
int x = 0
take: n
loop(n) {
    take: x
    show: x
}

// Python-style for loop
for i in range(1, 4) {
    show: i
}

// Python-style while loop
int w = 2
while w > 0 {
    show: w
    w = w - 1
}

// do-while loop (runs at least once)
int d = 5
do {
    show: d
    d = d + 1
} while d < 5
`
	got := compileAndRun(t, src, "2\n100\n200\n")
	want := "100\n200\n1\n2\n3\n2\n1\n5\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestDeclWithoutInitAndCppLoops(t *testing.T) {
	src := `
int a
float b
show: a
show: b
take: a
take: b
show: a
show: b

for (int i = 0; i < 3; i++) {
    show: i
}

for (int i = 2; i > 0; i--) {
    show: i
}

int w = 2
while (w > 0) {
    show: w
    w--
}

int d = 5
do {
    show: d
    d++
} while (d < 5);
`
	got := compileAndRun(t, src, "7\n2.5\n")
	want := "0\n0.0\n7\n2.5\n0\n1\n2\n2\n1\n2\n1\n5\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestIncludeLetSetAndLoop(t *testing.T) {
	dir := t.TempDir()
	modsDir := filepath.Join(dir, "mods")
	if err := os.MkdirAll(modsDir, 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	// File in modsDir with its own local variable `x`
	aFile := filepath.Join(modsDir, "a.rk")
	if err := os.WriteFile(aFile, []byte("int x = 11\nshow: x\n"), 0644); err != nil {
		t.Fatalf("write a.rk failed: %v", err)
	}
	bFile := filepath.Join(modsDir, "hello.rk")
	if err := os.WriteFile(bFile, []byte("show: \"from hello\"\n"), 0644); err != nil {
		t.Fatalf("write hello.rk failed: %v", err)
	}

	mainSrc := `
int x = 99
let(hello) {
    include { path=` + bFile + ` }
}
let(mods) {
    include { path=` + modsDir + ` }
}
set { a = let.hello }
set { b = let.mods|a.rk }
set { all = let.mods|* }

loop(2) {
    a
}
b
all
show: x
`
	tokens, err := lexer.Lex(mainSrc)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	mod, err := ir.LowerWithDir(prog, dir)
	if err != nil {
		t.Fatalf("ir error: %v", err)
	}
	payload, bssSize, err := CompileX86_64(mod)
	if err != nil {
		t.Fatalf("codegen error: %v", err)
	}
	binPath := filepath.Join(dir, "app")
	if err := elf.WriteExecutable(binPath, payload, bssSize); err != nil {
		t.Fatalf("write elf error: %v", err)
	}
	out, err := exec.Command(binPath).CombinedOutput()
	if err != nil {
		t.Fatalf("run error: %v (output: %q)", err, string(out))
	}
	want := "from hello\nfrom hello\n11\n11\nfrom hello\n99\n"
	if string(out) != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", string(out), want)
	}
}

func TestIfElseIfElse(t *testing.T) {
	src := `
int a
for (int i = 0; i < 4; i++) {
    take: a
    if (a < 0) {
        show: "neg"
    } else if (a == 0) {
        show: "zero"
    } else if (a < 10) {
        show: "small"
    } else {
        show: "big"
    }
}
`
	got := compileAndRun(t, src, "-3\n0\n7\n25\n")
	want := "neg\nzero\nsmall\nbig\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestRunCommand(t *testing.T) {
	src := `
loop(2) {
    run: "echo hi-from-sh"
}
run: "printf 'done\n'"
`
	got := compileAndRun(t, src, "")
	want := "hi-from-sh\nhi-from-sh\ndone\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestDynamicRunAndSingleQuotes(t *testing.T) {
	src := `
run: 'echo static-sq'
run('echo paren-sq')
loop(2) {
    take : 'run()'
    run()
}
`
	got := compileAndRun(t, src, "echo first-dyn\necho second-dyn\n")
	want := "static-sq\nparen-sq\nfirst-dyn\nsecond-dyn\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestFuncCliDirectAndLoopAlias(t *testing.T) {
	src := `
func cli {
    take: 'run()'
    run()
}

cli()
take: cli()
take: a.cli()
loop(2) {
    a
}
`
	got := compileAndRun(t, src, "echo direct\necho via-take\necho repeated\n")
	want := "direct\nvia-take\nrepeated\nrepeated\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestStringVariables(t *testing.T) {
	src := `
string osname = "roost"
string cmd
show: osname
show: cmd
take: cmd
show: cmd
run(cmd)
`
	got := compileAndRun(t, src, "echo dynamic-cmd\n")
	want := "roost\n\necho dynamic-cmd\ndynamic-cmd\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestMathFloatAndBreakContinue(t *testing.T) {
	src := `
int a = 7
a = a * 3
show: a
a = a / 4
show: a
a = a % 3
show: a

float f = 1.5
f = f + 2.5
show: f
f = f * 2.0
show: f
f = f / 4.0
show: f
f = f - 0.5
show: f

if (f > 1.0) {
    show: "gt"
} else {
    show: "le"
}

for (int i = 0; i < 6; i++) {
    if (i == 1) {
        continue
    }
    if (i == 4) {
        break
    }
    show: i
}
`
	got := compileAndRun(t, src, "")
	want := "21\n5\n2\n4.0\n8.0\n2.0\n1.5\ngt\n0\n2\n3\n"
	if got != want {
		t.Fatalf("got output:\n%q\nwant:\n%q", got, want)
	}
}

func TestCreateFile(t *testing.T) {
	dir := t.TempDir()
	nestedPath := filepath.Join(dir, "sub", "dir", "features.txt")
	varPath := filepath.Join(dir, "from_var.txt")

	src := `
create: ` + nestedPath + `
string p = "` + varPath + `"
create: p
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("unexpected output: %q", got)
	}
	if _, err := os.Stat(nestedPath); err != nil {
		t.Fatalf("expected %s to exist: %v", nestedPath, err)
	}
	if _, err := os.Stat(varPath); err != nil {
		t.Fatalf("expected %s to exist: %v", varPath, err)
	}
}

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	rkFile := filepath.Join(dir, "target.rk")
	if err := os.WriteFile(rkFile, []byte("show: \"old\"\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	strTarget := filepath.Join(dir, "from_str.txt")

	src := `
let(t) {
    include { path=` + rkFile + ` }
}
set { a = let.t }
write(a) {hello world}

string p = "` + strTarget + `"
string msg = "from string var"
create: p
write(p) {msg}
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("unexpected output: %q", got)
	}
	b1, err := os.ReadFile(rkFile)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(b1) != "hello world\n" {
		t.Fatalf("got %q, want %q", string(b1), "hello world\n")
	}
	b2, err := os.ReadFile(strTarget)
	if err != nil {
		t.Fatalf("read strTarget failed: %v", err)
	}
	if string(b2) != "from string var" {
		t.Fatalf("got %q, want %q", string(b2), "from string var")
	}
}

func TestDeleteFile(t *testing.T) {
	dir := t.TempDir()
	rkFile := filepath.Join(dir, "todel.rk")
	if err := os.WriteFile(rkFile, []byte("show: \"bye\"\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	varFile := filepath.Join(dir, "var_todel.txt")
	if err := os.WriteFile(varFile, []byte("bye\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	src := `
let(d) {
    include { path=` + rkFile + ` }
}
set { a = let.d }
delete: a

string p = "` + varFile + `"
delete: p
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("unexpected output: %q", got)
	}
	if _, err := os.Stat(rkFile); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be deleted", rkFile)
	}
	if _, err := os.Stat(varFile); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be deleted", varFile)
	}
}

func TestEditAppendFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "notes.rk")
	if err := os.WriteFile(target, []byte("first\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	src := `
let(n) {
    include { path=` + target + ` }
}
set { a = let.n }
edit: a --> write(a) {second}
string p = "` + target + `"
edit: p --> write(p) {third}
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("unexpected output: %q", got)
	}
	b, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	want := "first\nsecond\nthird\n"
	if string(b) != want {
		t.Fatalf("got %q, want %q", string(b), want)
	}
}

func TestExistsCheck(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "present.txt")
	if err := os.WriteFile(existing, []byte("hi"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	missing := filepath.Join(dir, "missing.txt")

	src := `
let(f) {
    include { path=` + existing + ` }
}
set { a = let.f }
if (exists(a)) {
    show: "set_exists"
}
if (!exists(a)) {
    show: "bad"
}
string p = "` + missing + `"
if (!exists(p)) {
    show: "str_missing"
}
if (exists(p)) {
    show: "bad2"
}
create: ` + missing + `
if (exists(p)) {
    show: "created"
}
`
	got := compileAndRun(t, src, "")
	want := "set_exists\nstr_missing\ncreated\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRunStatus(t *testing.T) {
	src := `
show: status
run: 'true'
show: status
run: 'false'
show: status
if (status != 0) {
    show: "failed"
}
run: 'exit 42'
show: status
`
	got := compileAndRun(t, src, "")
	want := "0\n0\n1\nfailed\n42\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestIsRootCheck(t *testing.T) {
	src := `
if (is_root()) {
    show: "root"
}
if (!is_root()) {
    show: "user"
}
`
	got := compileAndRun(t, src, "")
	want := "user\n"
	if os.Geteuid() == 0 {
		want = "root\n"
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLinkSymlink(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "target.rk")
	if err := os.WriteFile(srcFile, []byte("hello"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	dstLink1 := filepath.Join(dir, "link1.rk")
	dstLink2 := filepath.Join(dir, "link2.rk")

	src := `
let(cfg) {
    include { path=` + srcFile + ` }
}
set { a = let.cfg }
link: a --> ` + dstLink1 + `
string s = "` + srcFile + `"
string d = "` + dstLink2 + `"
link: s --> d
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	target1, err := os.Readlink(dstLink1)
	if err != nil || target1 != srcFile {
		t.Fatalf("link1 readlink = (%q, %v), want %q", target1, err, srcFile)
	}
	target2, err := os.Readlink(dstLink2)
	if err != nil || target2 != srcFile {
		t.Fatalf("link2 readlink = (%q, %v), want %q", target2, err, srcFile)
	}

	// Verify linking to an already-existing destination fails cleanly without overwriting.
	failSrc := `
link: ` + srcFile + ` --> ` + dstLink1 + `
show: "should_not_reach"
`
	tokens, err := lexer.Lex(failSrc)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	mod, err := ir.Lower(prog)
	if err != nil {
		t.Fatalf("lower failed: %v", err)
	}
	code, bssSize, err := CompileX86_64(mod)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	elfBytes := elf.BuildExecutable(code, bssSize)
	bin := filepath.Join(dir, "fail_link")
	if err := os.WriteFile(bin, elfBytes, 0755); err != nil {
		t.Fatalf("write bin failed: %v", err)
	}
	cmd := exec.Command(bin)
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("expected non-zero exit when destination exists, got success: %q", string(out))
	}
	if !strings.Contains(string(out), "link failed") {
		t.Fatalf("expected link failed message, got %q", string(out))
	}
}

func TestDryRunMode(t *testing.T) {
	dir := t.TempDir()
	created := filepath.Join(dir, "new.txt")
	linked := filepath.Join(dir, "sym.txt")
	ranMarker := filepath.Join(dir, "ran.txt")

	src := `
show: "start"
create: ` + created + `
string p = "` + created + `"
write(p) {hello}
edit: p --> write(p) {world}
link: ` + created + ` --> ` + linked + `
delete: ` + created + `
run: 'touch ` + ranMarker + `'
`
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	mod, err := ir.Lower(prog)
	if err != nil {
		t.Fatalf("lower failed: %v", err)
	}
	code, bssSize, err := CompileX86_64(mod)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	elfBytes := elf.BuildExecutable(code, bssSize)
	bin := filepath.Join(dir, "app")
	if err := os.WriteFile(bin, elfBytes, 0755); err != nil {
		t.Fatalf("write bin failed: %v", err)
	}

	outBytes, err := exec.Command(bin, "--dry").CombinedOutput()
	if err != nil {
		t.Fatalf("run --dry failed: %v (%s)", err, string(outBytes))
	}
	want := "start\n" +
		"[dry-run] create " + created + "\n" +
		"[dry-run] write " + created + "\n" +
		"[dry-run] edit " + created + "\n" +
		"[dry-run] link " + created + " --> " + linked + "\n" +
		"[dry-run] delete " + created + "\n" +
		"[dry-run] run touch " + ranMarker + "\n"
	if string(outBytes) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", string(outBytes), want)
	}
	for _, p := range []string{created, linked, ranMarker} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected %s not to exist in dry-run", p)
		}
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "src.txt")
	if err := os.WriteFile(srcFile, []byte("hello\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	dstOver := filepath.Join(dir, "over.txt")
	if err := os.WriteFile(dstOver, []byte("old_content\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	dstAppend := filepath.Join(dir, "app.txt")
	if err := os.WriteFile(dstAppend, []byte("first\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	src := `
let(f) {
    include { path=` + srcFile + ` }
}
set { a = let.f }
copy: a --> ` + dstOver + ` overwrite
string s = "` + srcFile + `"
string d = "` + dstAppend + `"
copy: s --> d append
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	bOver, err := os.ReadFile(dstOver)
	if err != nil || string(bOver) != "hello\n" {
		t.Fatalf("over = (%q, %v), want %q", string(bOver), err, "hello\n")
	}
	bApp, err := os.ReadFile(dstAppend)
	if err != nil || string(bApp) != "first\nhello\n" {
		t.Fatalf("append = (%q, %v), want %q", string(bApp), err, "first\nhello\n")
	}
}

func TestMoveFile(t *testing.T) {
	dir := t.TempDir()
	srcOver := filepath.Join(dir, "src1.txt")
	dstOver := filepath.Join(dir, "dst1.txt")
	if err := os.WriteFile(srcOver, []byte("moved1\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := os.WriteFile(dstOver, []byte("old1\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	srcApp := filepath.Join(dir, "src2.txt")
	dstApp := filepath.Join(dir, "dst2.txt")
	if err := os.WriteFile(srcApp, []byte("part2\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := os.WriteFile(dstApp, []byte("part1\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	src := `
move: ` + srcOver + ` --> ` + dstOver + ` overwrite
string s = "` + srcApp + `"
string d = "` + dstApp + `"
move: s --> d append
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	if _, err := os.Stat(srcOver); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed after move overwrite", srcOver)
	}
	if _, err := os.Stat(srcApp); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed after move append", srcApp)
	}
	b1, err := os.ReadFile(dstOver)
	if err != nil || string(b1) != "moved1\n" {
		t.Fatalf("dstOver = (%q, %v), want %q", string(b1), err, "moved1\n")
	}
	b2, err := os.ReadFile(dstApp)
	if err != nil || string(b2) != "part1\npart2\n" {
		t.Fatalf("dstApp = (%q, %v), want %q", string(b2), err, "part1\npart2\n")
	}
}

func TestCaptureCmd(t *testing.T) {
	src := `
string out
capture: 'echo hello_rook' --> out
show: out
string cmd = "printf 'line2\n'"
capture: cmd --> out
show: out
capture: 'false' --> out
show: status
`
	got := compileAndRun(t, src, "")
	want := "hello_rook\nline2\n1\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWhenStmt(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "present.txt")
	if err := os.WriteFile(present, []byte("ok"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	missing := filepath.Join(dir, "missing.txt")

	src := `
int a = 10
when (a > 5) --> show: "gt5"
when (a < 5) --> show: "bad"
string p = "` + present + `"
string m = "` + missing + `"
when (exists(p)) --> show: "p_ok"
when (!exists(m)) --> create: ` + missing + `
when (exists(m)) --> show: "m_created"
run: 'true'
when (status == 0) --> show: "status_ok"
when (!is_root()) --> show: "not_root"
when (is_root()) --> show: "is_root"
`
	got := compileAndRun(t, src, "")
	rootLine := "not_root\n"
	if os.Geteuid() == 0 {
		rootLine = "is_root\n"
	}
	want := "gt5\np_ok\nm_created\nstatus_ok\n" + rootLine
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func compileBin(t *testing.T, src string) string {
	t.Helper()
	tokens, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	mod, err := ir.Lower(prog)
	if err != nil {
		t.Fatalf("lower failed: %v", err)
	}
	code, bssSize, err := CompileX86_64(mod)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	elfBytes := elf.BuildExecutable(code, bssSize)
	bin := filepath.Join(t.TempDir(), "app")
	if err := os.WriteFile(bin, elfBytes, 0755); err != nil {
		t.Fatalf("write bin failed: %v", err)
	}
	return bin
}

func TestExitStmt(t *testing.T) {
	bin1 := compileBin(t, `
show: "before"
exit: 7
show: "after"
`)
	cmd1 := exec.Command(bin1)
	out1, err1 := cmd1.CombinedOutput()
	if err1 == nil {
		t.Fatalf("expected non-zero exit")
	}
	if cmd1.ProcessState.ExitCode() != 7 || string(out1) != "before\n" {
		t.Fatalf("got code=%d out=%q, want code=7 out=%q", cmd1.ProcessState.ExitCode(), string(out1), "before\n")
	}

	bin2 := compileBin(t, `
run: 'exit 23'
when (status != 0) --> exit: status
show: "unreachable"
`)
	cmd2 := exec.Command(bin2)
	out2, err2 := cmd2.CombinedOutput()
	if err2 == nil {
		t.Fatalf("expected non-zero exit")
	}
	if cmd2.ProcessState.ExitCode() != 23 || string(out2) != "" {
		t.Fatalf("got code=%d out=%q, want code=23 out=\"\"", cmd2.ProcessState.ExitCode(), string(out2))
	}
}

func TestArgc(t *testing.T) {
	bin := compileBin(t, `
show: argc
when (argc == 2) --> show: "two"
`)
	out0, err := exec.Command(bin).CombinedOutput()
	if err != nil || string(out0) != "0\n" {
		t.Fatalf("no args: got (%q, %v), want %q", string(out0), err, "0\n")
	}
	out2, err := exec.Command(bin, "alpha", "--dry", "beta").CombinedOutput()
	if err != nil || string(out2) != "2\ntwo\n" {
		t.Fatalf("two user args: got (%q, %v), want %q", string(out2), err, "2\ntwo\n")
	}
}

func TestGetArgArrow(t *testing.T) {
	bin := compileBin(t, `
string a1
string a2
string missing
arg(1) --> a1
int idx = 2
arg(idx) --> a2
arg(9) --> missing
show: a1
show: a2
show: missing
`)
	out, err := exec.Command(bin, "hello", "--dry", "world").CombinedOutput()
	if err != nil || string(out) != "hello\nworld\n\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "hello\nworld\n\n")
	}
}

func TestStringArgDecl(t *testing.T) {
	bin := compileBin(t, `
string prog = arg(0)
string cmd = arg(1)
show: cmd
when (argc == 1) --> show: "one"
`)
	out, err := exec.Command(bin, "deploy").CombinedOutput()
	if err != nil || string(out) != "deploy\none\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "deploy\none\n")
	}
}

func TestMkdir(t *testing.T) {
	dir := t.TempDir()
	nested1 := filepath.Join(dir, "a", "b", "c")
	nested2 := filepath.Join(dir, "x", "y")

	src := `
mkdir: ` + nested1 + `
string d = "` + nested2 + `"
mkdir: d
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	for _, p := range []string{nested1, nested2} {
		info, err := os.Stat(p)
		if err != nil || !info.IsDir() {
			t.Fatalf("expected %s to be directory, got (%v, %v)", p, info, err)
		}
	}
}

func TestRmdir(t *testing.T) {
	dir := t.TempDir()
	d1 := filepath.Join(dir, "empty1")
	d2 := filepath.Join(dir, "empty2")

	src := `
mkdir: ` + d1 + `
string d = "` + d2 + `"
mkdir: d
rmdir: ` + d1 + `
rmdir: d
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	for _, p := range []string{d1, d2} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be removed", p)
		}
	}
}

func TestRmdirRecursive(t *testing.T) {
	dir := t.TempDir()
	tree := filepath.Join(dir, "tree")
	nestedFile := filepath.Join(tree, "sub", "file.txt")

	src := `
create: ` + nestedFile + `
rmdir: -r ` + tree + `
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	if _, err := os.Stat(tree); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed recursively", tree)
	}
}

func TestChmod(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "script.sh")
	f2 := filepath.Join(dir, "data.txt")

	src := `
create: ` + f1 + `
create: ` + f2 + `
chmod: 0755 --> ` + f1 + `
string p = "` + f2 + `"
chmod: 600 --> p
show: "ok"
`
	got := compileAndRun(t, src, "")
	if got != "ok\n" {
		t.Fatalf("got %q, want %q", got, "ok\n")
	}
	info1, err := os.Stat(f1)
	if err != nil || info1.Mode().Perm() != 0755 {
		t.Fatalf("f1 perm = (%v, %v), want 0755", info1.Mode().Perm(), err)
	}
	info2, err := os.Stat(f2)
	if err != nil || info2.Mode().Perm() != 0600 {
		t.Fatalf("f2 perm = (%v, %v), want 0600", info2.Mode().Perm(), err)
	}
}

func TestChownNumeric(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "owned.txt")
	uid := os.Getuid()
	gid := os.Getgid()

	src := `
create: ` + f1 + `
chown: ` + fmt.Sprintf("%d:%d", uid, gid) + ` --> ` + f1 + `
show: "ok"
`
	bin := compileBin(t, src)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil || string(out) != "ok\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "ok\n")
	}
	dryOut, err := exec.Command(bin, "--dry").CombinedOutput()
	wantDry := "[dry-run] create " + f1 + "\n[dry-run] chown " + fmt.Sprintf("%d:%d", uid, gid) + " --> " + f1 + "\nok\n"
	if err != nil || string(dryOut) != wantDry {
		t.Fatalf("dry got (%q, %v), want %q", string(dryOut), err, wantDry)
	}
}

func TestChownNames(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Skipf("user.Current failed: %v", err)
	}
	dir := t.TempDir()
	f1 := filepath.Join(dir, "named.txt")
	src := `
create: ` + f1 + `
chown: ` + u.Username + ` --> ` + f1 + `
show: "ok"
`
	bin := compileBin(t, src)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil || string(out) != "ok\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "ok\n")
	}
	dryOut, err := exec.Command(bin, "--dry").CombinedOutput()
	wantDry := "[dry-run] create " + f1 + "\n[dry-run] chown " + u.Username + " --> " + f1 + "\nok\n"
	if err != nil || string(dryOut) != wantDry {
		t.Fatalf("dry got (%q, %v), want %q", string(dryOut), err, wantDry)
	}
}

func TestGetEnv(t *testing.T) {
	bin := compileBin(t, `
string v
string missing
get_env: ROOK_TEST_ENV --> v
get_env: ROOK_NOT_SET --> missing
show: v
show: missing
`)
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "ROOK_TEST_ENV=arch_rook")
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "arch_rook\n\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "arch_rook\n\n")
	}
}

func TestSetEnv(t *testing.T) {
	bin := compileBin(t, `
set_env: ROOK_MSG = "from_rook"
string out
capture: 'echo "$ROOK_MSG"' --> out
show: out
string val = "updated_val"
set_env: ROOK_MSG = val
string cur
get_env: ROOK_MSG --> cur
show: cur
`)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil || string(out) != "from_rook\nupdated_val\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "from_rook\nupdated_val\n")
	}
	dryOut, err := exec.Command(bin, "--dry").CombinedOutput()
	wantDry := "[dry-run] set_env ROOK_MSG=from_rook\n[dry-run] capture echo \"$ROOK_MSG\"\n\n[dry-run] set_env ROOK_MSG=updated_val\n\n"
	if err != nil || string(dryOut) != wantDry {
		t.Fatalf("dry got (%q, %v), want %q", string(dryOut), err, wantDry)
	}
}

func TestSetEnvWithWhenAndRun(t *testing.T) {
	bin := compileBin(t, `
when (argc == 1) --> set_env: ROOK_ENV = "prod"
string envVal
get_env: ROOK_ENV --> envVal
show: envVal
run: 'test "$ROOK_ENV" = "prod"'
when (status == 0) --> show: "env_verified"
`)
	out, err := exec.Command(bin, "apply").CombinedOutput()
	if err != nil || string(out) != "prod\nenv_verified\n" {
		t.Fatalf("got (%q, %v), want %q", string(out), err, "prod\nenv_verified\n")
	}
}

func TestStringCmp(t *testing.T) {
	bin := compileBin(t, `
string cmd = arg(1)
string target = "install"
if (cmd == "install") {
    show: "installing"
} else {
    show: "other"
}
when (cmd == target) --> show: "matched_var"
when (cmd != "remove") --> show: "not_remove"
when ("install" == cmd) --> show: "lit_left"
`)
	out1, err := exec.Command(bin, "install").CombinedOutput()
	if err != nil || string(out1) != "installing\nmatched_var\nnot_remove\nlit_left\n" {
		t.Fatalf("install got (%q, %v)", string(out1), err)
	}
	out2, err := exec.Command(bin, "remove").CombinedOutput()
	if err != nil || string(out2) != "other\n" {
		t.Fatalf("remove got (%q, %v)", string(out2), err)
	}
}

func TestShowInterpolation(t *testing.T) {
	src := `
string user = "rook"
int port = 8080
float ver = 1.5
show: "hello {user}, port={port}, v={ver}, literal={unknown}"
`
	got := compileAndRun(t, src, "")
	want := "hello rook, port=8080, v=1.5, literal={unknown}\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWriteAndSetEnvInterpolation(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "cfg.txt")
	src := `
string host = "localhost"
int port = 9090
float ratio = 2.5
create: ` + outFile + `
string p = "` + outFile + `"
write(p) {"host={host} port={port}\n"}
edit: p --> write(p) {"ratio={ratio}\n"}
edit: p --> write(p) {'raw={host}'}
set_env: ROOK_URL = "http://{host}:{port}"
string url
get_env: ROOK_URL --> url
show: url
`
	got := compileAndRun(t, src, "")
	if got != "http://localhost:9090\n" {
		t.Fatalf("stdout got %q, want %q", got, "http://localhost:9090\n")
	}
	b, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	wantFile := "host=localhost port=9090\nratio=2.5\nraw={host}"
	if string(b) != wantFile {
		t.Fatalf("file got %q, want %q", string(b), wantFile)
	}
}

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(dir, "b.txt")
	missing := filepath.Join(dir, "missing.txt")
	if err := os.WriteFile(f1, []byte("hello rook"), 0o644); err != nil {
		t.Fatalf("write f1: %v", err)
	}
	if err := os.WriteFile(f2, []byte("from-var"), 0o644); err != nil {
		t.Fatalf("write f2: %v", err)
	}
	src := `
string c1
string c2
string c3 = "prev"
string p2 = "` + f2 + `"
read: ` + f1 + ` --> c1
read: p2 --> c2
read: ` + missing + ` --> c3
show: "c1={c1}|c2={c2}|c3={c3}"
`
	got := compileAndRun(t, src, "")
	want := "c1=hello rook|c2=from-var|c3=\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestContainsCheck(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "conf.txt")
	missing := filepath.Join(dir, "nope.txt")
	if err := os.WriteFile(f, []byte("server=roost\nport=8080\n"), 0o644); err != nil {
		t.Fatalf("write f: %v", err)
	}
	src := `
string p = "` + f + `"
string key = "port=8080"
if (contains(` + f + `, "roost")) {
	show: "hit1"
}
if (!contains(p, "missing")) {
	show: "hit2"
}
when (contains(p, key)) --> show: "hit3"
when (!contains(` + missing + `, "anything")) --> show: "hit4"
`
	got := compileAndRun(t, src, "")
	want := "hit1\nhit2\nhit3\nhit4\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHasCmdCheck(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "mytool")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write bin: %v", err)
	}
	src := `
string c = "sh"
if (has_cmd("sh")) {
	show: "sh_ok"
}
if (has_cmd(c)) {
	show: "var_ok"
}
if (!has_cmd("definitely_missing_rook_cmd_999")) {
	show: "miss_ok"
}
when (has_cmd("` + bin + `")) --> show: "path_ok"
`
	got := compileAndRun(t, src, "")
	want := "sh_ok\nvar_ok\nmiss_ok\npath_ok\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSleep(t *testing.T) {
	src := `
int s = 0
sleep: 0
sleep: s
show: "awake"
`
	got := compileAndRun(t, src, "")
	if got != "awake\n" {
		t.Fatalf("got %q, want %q", got, "awake\n")
	}

	drySrc := `
int sec = 3
sleep: 2
sleep: sec
`
	bin := compileBin(t, drySrc)
	out, err := exec.Command(bin, "--dry").CombinedOutput()
	if err != nil {
		t.Fatalf("run --dry failed: %v (%s)", err, string(out))
	}
	wantDry := "[dry-run] sleep 2\n[dry-run] sleep 3\n"
	if string(out) != wantDry {
		t.Fatalf("dry got %q, want %q", string(out), wantDry)
	}
}
