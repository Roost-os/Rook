package codegen

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TattvaOrg/Rook/internal/elf"
	"github.com/TattvaOrg/Rook/internal/ir"
	"github.com/TattvaOrg/Rook/internal/lexer"
	"github.com/TattvaOrg/Rook/internal/parser"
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
