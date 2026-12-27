package ir

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/parser"
)

func (l *lowerer) emitCondJump(cond parser.CondExpr, label string, negate bool, line, col int) error {
	if cond.Kind == "is_root" {
		wantNotRoot := cond.Negated != negate
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:      OpJumpIfRoot,
			Negated: wantNotRoot,
			Label:   label,
		})
		return nil
	}
	if cond.Kind == "exists" {
		wantNotExists := cond.Negated != negate
		if sym, ok := l.vars[cond.Target]; ok {
			if sym.typ != parser.TypeString {
				return fmt.Errorf("line %d:%d: exists target %q must be string or set binding", line, col, cond.Target)
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:        OpJumpIfExists,
				PathIsVar: true,
				CmdBuf:    sym.slot,
				Negated:   wantNotExists,
				Label:     label,
			})
			return nil
		}
		files, ok := l.aliases[cond.Target]
		if !ok || len(files) == 0 {
			return fmt.Errorf("line %d:%d: undefined exists target %q", line, col, cond.Target)
		}
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:      OpJumpIfExists,
			Path:    files[0].abs,
			Negated: wantNotExists,
			Label:   label,
		})
		return nil
	}
	op := cond.Op
	if negate {
		op = negateCond(op)
	}
	if l.isFloatOperand(cond.Left) || l.isFloatOperand(cond.Right) {
		left, err := l.resolveFloatOp(cond.Left, line, col)
		if err != nil {
			return err
		}
		right, err := l.resolveFloatOp(cond.Right, line, col)
		if err != nil {
			return err
		}
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:    OpJumpIfFloat,
			Left:  left,
			Cond:  op,
			Right: right,
			Label: label,
		})
		return nil
	}
	left, err := l.resolveIntOp(cond.Left, line, col)
	if err != nil {
		return err
	}
	right, err := l.resolveIntOp(cond.Right, line, col)
	if err != nil {
		return err
	}
	l.mod.Instrs = append(l.mod.Instrs, Instr{
		Op:    OpJumpIf,
		Left:  left,
		Cond:  op,
		Right: right,
		Label: label,
	})
	return nil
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
