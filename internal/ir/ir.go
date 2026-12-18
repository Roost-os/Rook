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
	OpAssignInt
	OpPrintInt
	OpPrintFloat
	OpTakeInt
	OpTakeFloat
	OpLabel
	OpJump
	OpJumpIf
	OpExit
)

// Operand represents either an integer slot or an immediate integer value.
type Operand struct {
	IsVar bool
	Slot  int
	Imm   int64
}

// Instr is a single backend-independent IR instruction.
type Instr struct {
	Op       OpKind
	Text     string
	Slot     int
	IntVal   int64
	FloatVal float64
	Left     Operand
	BinOp    string // "", "+", "-"
	Right    Operand
	Cond     string // "<", "<=", ">", ">=", "==", "!="
	Label    string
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

type lowerer struct {
	mod      *Module
	vars     map[string]varSym
	labelSeq int
}

func (l *lowerer) newLabel(prefix string) string {
	l.labelSeq++
	return fmt.Sprintf("L_%s_%d", prefix, l.labelSeq)
}

func (l *lowerer) allocTempSlot() int {
	s := l.mod.NumSlots
	l.mod.NumSlots++
	return s
}

func (l *lowerer) resolveIntOp(op parser.IntOperand, line, col int) (Operand, error) {
	if !op.IsVar {
		return Operand{IsVar: false, Imm: op.Imm}, nil
	}
	sym, ok := l.vars[op.VarName]
	if !ok {
		return Operand{}, fmt.Errorf("line %d:%d: undeclared variable %q", line, col, op.VarName)
	}
	if sym.typ != parser.TypeInt {
		return Operand{}, fmt.Errorf("line %d:%d: variable %q must be int", line, col, op.VarName)
	}
	return Operand{IsVar: true, Slot: sym.slot}, nil
}

func negateCond(cond string) string {
	switch cond {
	case "<":
		return ">="
	case "<=":
		return ">"
	case ">":
		return "<="
	case ">=":
		return "<"
	case "==":
		return "!="
	case "!=":
		return "=="
	default:
		return cond
	}
}

func (l *lowerer) lowerStmts(stmts []parser.Stmt) error {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case parser.DeclStmt:
			if _, exists := l.vars[s.Name]; exists {
				return fmt.Errorf("line %d:%d: variable %q already declared", s.Line, s.Col, s.Name)
			}
			slot := l.mod.NumSlots
			l.mod.NumSlots++
			l.vars[s.Name] = varSym{typ: s.Type, slot: slot}
			if s.Type == parser.TypeInt {
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:     OpStoreInt,
					Slot:   slot,
					IntVal: s.IntVal,
				})
			} else {
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:       OpStoreFloat,
					Slot:     slot,
					FloatVal: s.FloatVal,
				})
			}

		case parser.AssignStmt:
			sym, ok := l.vars[s.Name]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.Name)
			}
			if sym.typ != parser.TypeInt {
				return fmt.Errorf("line %d:%d: assignment only supported on int variables (%q)", s.Line, s.Col, s.Name)
			}
			left, err := l.resolveIntOp(s.Expr.Left, s.Line, s.Col)
			if err != nil {
				return err
			}
			var right Operand
			if s.Expr.Op != "" {
				right, err = l.resolveIntOp(s.Expr.Right, s.Line, s.Col)
				if err != nil {
					return err
				}
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:    OpAssignInt,
				Slot:  sym.slot,
				Left:  left,
				BinOp: s.Expr.Op,
				Right: right,
			})

		case parser.ShowStmt:
			if !s.IsVar {
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:   OpPrint,
					Text: s.Text + "\n",
				})
				continue
			}
			sym, ok := l.vars[s.VarName]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.VarName)
			}
			if sym.typ == parser.TypeInt {
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintInt, Slot: sym.slot})
			} else {
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintFloat, Slot: sym.slot})
			}

		case parser.TakeStmt:
			sym, ok := l.vars[s.VarName]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q (declare it first with int or float)", s.Line, s.Col, s.VarName)
			}
			if sym.typ == parser.TypeInt {
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpTakeInt, Slot: sym.slot})
			} else {
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpTakeFloat, Slot: sym.slot})
			}

		case parser.LoopStmt:
			countOp, err := l.resolveIntOp(s.Count, s.Line, s.Col)
			if err != nil {
				return err
			}
			counterSlot := l.allocTempSlot()
			limitSlot := l.allocTempSlot()
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpStoreInt, Slot: counterSlot, IntVal: 0},
				Instr{Op: OpAssignInt, Slot: limitSlot, Left: countOp},
			)
			startLbl := l.newLabel("loop_start")
			endLbl := l.newLabel("loop_end")
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpLabel, Label: startLbl},
				Instr{
					Op:    OpJumpIf,
					Left:  Operand{IsVar: true, Slot: counterSlot},
					Cond:  ">=",
					Right: Operand{IsVar: true, Slot: limitSlot},
					Label: endLbl,
				},
			)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{
					Op:    OpAssignInt,
					Slot:  counterSlot,
					Left:  Operand{IsVar: true, Slot: counterSlot},
					BinOp: "+",
					Right: Operand{IsVar: false, Imm: 1},
				},
				Instr{Op: OpJump, Label: startLbl},
				Instr{Op: OpLabel, Label: endLbl},
			)

		case parser.ForStmt:
			savedVars := make(map[string]varSym, len(l.vars))
			for k, v := range l.vars {
				savedVars[k] = v
			}
			if s.Init != nil {
				if decl, ok := s.Init.(parser.DeclStmt); ok {
					// Allow for-loop init to declare a loop-scoped variable even if
					// an earlier for-loop used the same name.
					delete(l.vars, decl.Name)
				}
				if err := l.lowerStmts([]parser.Stmt{s.Init}); err != nil {
					return err
				}
			}
			left, err := l.resolveIntOp(s.Cond.Left, s.Line, s.Col)
			if err != nil {
				return err
			}
			right, err := l.resolveIntOp(s.Cond.Right, s.Line, s.Col)
			if err != nil {
				return err
			}
			startLbl := l.newLabel("cfor_start")
			endLbl := l.newLabel("cfor_end")
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpLabel, Label: startLbl},
				Instr{
					Op:    OpJumpIf,
					Left:  left,
					Cond:  negateCond(s.Cond.Op),
					Right: right,
					Label: endLbl,
				},
			)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			if s.Step != nil {
				if err := l.lowerStmts([]parser.Stmt{s.Step}); err != nil {
					return err
				}
			}
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpJump, Label: startLbl},
				Instr{Op: OpLabel, Label: endLbl},
			)
			l.vars = savedVars

		case parser.ForRangeStmt:
			startOp, err := l.resolveIntOp(s.Start, s.Line, s.Col)
			if err != nil {
				return err
			}
			endOp, err := l.resolveIntOp(s.End, s.Line, s.Col)
			if err != nil {
				return err
			}
			sym, exists := l.vars[s.VarName]
			if !exists {
				sym = varSym{typ: parser.TypeInt, slot: l.allocTempSlot()}
				l.vars[s.VarName] = sym
			} else if sym.typ != parser.TypeInt {
				return fmt.Errorf("line %d:%d: for loop variable %q must be int", s.Line, s.Col, s.VarName)
			}
			limitSlot := l.allocTempSlot()
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpAssignInt, Slot: sym.slot, Left: startOp},
				Instr{Op: OpAssignInt, Slot: limitSlot, Left: endOp},
			)
			startLbl := l.newLabel("for_start")
			endLbl := l.newLabel("for_end")
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpLabel, Label: startLbl},
				Instr{
					Op:    OpJumpIf,
					Left:  Operand{IsVar: true, Slot: sym.slot},
					Cond:  ">=",
					Right: Operand{IsVar: true, Slot: limitSlot},
					Label: endLbl,
				},
			)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{
					Op:    OpAssignInt,
					Slot:  sym.slot,
					Left:  Operand{IsVar: true, Slot: sym.slot},
					BinOp: "+",
					Right: Operand{IsVar: false, Imm: 1},
				},
				Instr{Op: OpJump, Label: startLbl},
				Instr{Op: OpLabel, Label: endLbl},
			)

		case parser.WhileStmt:
			left, err := l.resolveIntOp(s.Cond.Left, s.Line, s.Col)
			if err != nil {
				return err
			}
			right, err := l.resolveIntOp(s.Cond.Right, s.Line, s.Col)
			if err != nil {
				return err
			}
			startLbl := l.newLabel("while_start")
			endLbl := l.newLabel("while_end")
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpLabel, Label: startLbl},
				Instr{
					Op:    OpJumpIf,
					Left:  left,
					Cond:  negateCond(s.Cond.Op),
					Right: right,
					Label: endLbl,
				},
			)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpJump, Label: startLbl},
				Instr{Op: OpLabel, Label: endLbl},
			)

		case parser.DoWhileStmt:
			left, err := l.resolveIntOp(s.Cond.Left, s.Line, s.Col)
			if err != nil {
				return err
			}
			right, err := l.resolveIntOp(s.Cond.Right, s.Line, s.Col)
			if err != nil {
				return err
			}
			startLbl := l.newLabel("dowhile_start")
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: startLbl})
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{
					Op:    OpJumpIf,
					Left:  left,
					Cond:  s.Cond.Op,
					Right: right,
					Label: startLbl,
				},
			)

		default:
			return fmt.Errorf("unsupported AST statement %T", stmt)
		}
	}
	return nil
}

// Lower converts a parsed AST into a flat IR module.
func Lower(prog *parser.Program) (*Module, error) {
	l := &lowerer{
		mod:  &Module{},
		vars: make(map[string]varSym),
	}
	if err := l.lowerStmts(prog.Statements); err != nil {
		return nil, err
	}
	l.mod.Instrs = append(l.mod.Instrs, Instr{
		Op:   OpExit,
		Code: 0,
	})
	return l.mod, nil
}

func formatOperand(op Operand) string {
	if op.IsVar {
		return fmt.Sprintf("slot[%d]", op.Slot)
	}
	return fmt.Sprintf("%d", op.Imm)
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
		case OpAssignInt:
			if instr.BinOp == "" {
				fmt.Fprintf(&sb, "%04d: ASSIGN slot[%d] = %s\n", i, instr.Slot, formatOperand(instr.Left))
			} else {
				fmt.Fprintf(&sb, "%04d: ASSIGN slot[%d] = %s %s %s\n", i, instr.Slot, formatOperand(instr.Left), instr.BinOp, formatOperand(instr.Right))
			}
		case OpPrintInt:
			fmt.Fprintf(&sb, "%04d: PRINT_INT slot[%d]\n", i, instr.Slot)
		case OpPrintFloat:
			fmt.Fprintf(&sb, "%04d: PRINT_FLOAT slot[%d]\n", i, instr.Slot)
		case OpTakeInt:
			fmt.Fprintf(&sb, "%04d: TAKE_INT slot[%d]\n", i, instr.Slot)
		case OpTakeFloat:
			fmt.Fprintf(&sb, "%04d: TAKE_FLOAT slot[%d]\n", i, instr.Slot)
		case OpLabel:
			fmt.Fprintf(&sb, "%04d: LABEL %s\n", i, instr.Label)
		case OpJump:
			fmt.Fprintf(&sb, "%04d: JUMP %s\n", i, instr.Label)
		case OpJumpIf:
			fmt.Fprintf(&sb, "%04d: JUMP_IF %s %s %s -> %s\n", i, formatOperand(instr.Left), instr.Cond, formatOperand(instr.Right), instr.Label)
		case OpExit:
			fmt.Fprintf(&sb, "%04d: EXIT %d\n", i, instr.Code)
		}
	}
	return sb.String()
}
