package ir

import (
	"fmt"
	"strings"

	"github.com/TattvaOrg/Rook/internal/parser"
)

// OpKind represents an Intermediate Representation opcode.
type OpKind int

const (
	OpPrint OpKind = iota
	OpExit
)

// Instr is a single backend-independent IR instruction.
type Instr struct {
	Op   OpKind
	Text string
	Code int
}

// Module holds the lowered IR instructions for a Rook program.
type Module struct {
	Instrs []Instr
}

// Lower converts a parsed AST into a flat IR module.
func Lower(prog *parser.Program) (*Module, error) {
	mod := &Module{}
	for _, stmt := range prog.Statements {
		switch s := stmt.(type) {
		case parser.ShowStmt:
			// Append newline so terminal output ends cleanly on its own line.
			mod.Instrs = append(mod.Instrs, Instr{
				Op:   OpPrint,
				Text: s.Text + "\n",
			})
		default:
			return nil, fmt.Errorf("unsupported AST statement %T", stmt)
		}
	}

	mod.Instrs = append(mod.Instrs, Instr{
		Op:   OpExit,
		Code: 0,
	})
	return mod, nil
}

// Format returns a human-readable representation of the IR module.
func Format(mod *Module) string {
	var sb strings.Builder
	for i, instr := range mod.Instrs {
		switch instr.Op {
		case OpPrint:
			fmt.Fprintf(&sb, "%04d: PRINT %q\n", i, instr.Text)
		case OpExit:
			fmt.Fprintf(&sb, "%04d: EXIT %d\n", i, instr.Code)
		}
	}
	return sb.String()
}
