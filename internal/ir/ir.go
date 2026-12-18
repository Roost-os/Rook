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
	OpStoreInt
	OpStoreFloat
	OpPrintInt
	OpPrintFloat
	OpTakeInt
	OpTakeFloat
	OpExit
)

// Instr is a single backend-independent IR instruction.
type Instr struct {
	Op       OpKind
	Text     string
	Slot     int
	IntVal   int64
	FloatVal float64
	Code     int
}

type varSym struct {
	typ  parser.VarType
	slot int
}

// Module holds the lowered IR instructions and variable slot count.
type Module struct {
	Instrs   []Instr
	NumSlots int
}

// Lower converts a parsed AST into a flat IR module.
func Lower(prog *parser.Program) (*Module, error) {
	mod := &Module{}
	vars := make(map[string]varSym)

	for _, stmt := range prog.Statements {
		switch s := stmt.(type) {
		case parser.DeclStmt:
			if _, exists := vars[s.Name]; exists {
				return nil, fmt.Errorf("line %d:%d: variable %q already declared", s.Line, s.Col, s.Name)
			}
			slot := mod.NumSlots
			mod.NumSlots++
			vars[s.Name] = varSym{typ: s.Type, slot: slot}
			if s.Type == parser.TypeInt {
				mod.Instrs = append(mod.Instrs, Instr{
					Op:     OpStoreInt,
					Slot:   slot,
					IntVal: s.IntVal,
				})
			} else {
				mod.Instrs = append(mod.Instrs, Instr{
					Op:       OpStoreFloat,
					Slot:     slot,
					FloatVal: s.FloatVal,
				})
			}

		case parser.ShowStmt:
			if !s.IsVar {
				// Append newline so terminal output ends cleanly on its own line.
				mod.Instrs = append(mod.Instrs, Instr{
					Op:   OpPrint,
					Text: s.Text + "\n",
				})
				continue
			}
			sym, ok := vars[s.VarName]
			if !ok {
				return nil, fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.VarName)
			}
			if sym.typ == parser.TypeInt {
				mod.Instrs = append(mod.Instrs, Instr{Op: OpPrintInt, Slot: sym.slot})
			} else {
				mod.Instrs = append(mod.Instrs, Instr{Op: OpPrintFloat, Slot: sym.slot})
			}

		case parser.TakeStmt:
			sym, ok := vars[s.VarName]
			if !ok {
				return nil, fmt.Errorf("line %d:%d: undeclared variable %q (declare it first with int or float)", s.Line, s.Col, s.VarName)
			}
			if sym.typ == parser.TypeInt {
				mod.Instrs = append(mod.Instrs, Instr{Op: OpTakeInt, Slot: sym.slot})
			} else {
				mod.Instrs = append(mod.Instrs, Instr{Op: OpTakeFloat, Slot: sym.slot})
			}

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
		case OpStoreInt:
			fmt.Fprintf(&sb, "%04d: STORE_INT slot[%d] = %d\n", i, instr.Slot, instr.IntVal)
		case OpStoreFloat:
			fmt.Fprintf(&sb, "%04d: STORE_FLOAT slot[%d] = %v\n", i, instr.Slot, instr.FloatVal)
		case OpPrintInt:
			fmt.Fprintf(&sb, "%04d: PRINT_INT slot[%d]\n", i, instr.Slot)
		case OpPrintFloat:
			fmt.Fprintf(&sb, "%04d: PRINT_FLOAT slot[%d]\n", i, instr.Slot)
		case OpTakeInt:
			fmt.Fprintf(&sb, "%04d: TAKE_INT slot[%d]\n", i, instr.Slot)
		case OpTakeFloat:
			fmt.Fprintf(&sb, "%04d: TAKE_FLOAT slot[%d]\n", i, instr.Slot)
		case OpExit:
			fmt.Fprintf(&sb, "%04d: EXIT %d\n", i, instr.Code)
		}
	}
	return sb.String()
}
