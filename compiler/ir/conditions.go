package ir

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/parser"
)

func (l *lowerer) resolveStrCondSide(val string, isVar bool, line, col int) (string, bool, int, error) {
	if !isVar {
		return val, false, 0, nil
	}
	sym, ok := l.vars[val]
	if !ok {
		return "", false, 0, fmt.Errorf("line %d:%d: undeclared variable %q", line, col, val)
	}
	if sym.typ != parser.TypeString {
		return "", false, 0, fmt.Errorf("line %d:%d: cannot compare non-string variable %q as string", line, col, val)
	}
	return "", true, sym.slot, nil
}

func (l *lowerer) isStringOperand(op parser.IntOperand) bool {
	if !op.IsVar {
		return false
	}
	sym, ok := l.vars[op.VarName]
	return ok && sym.typ == parser.TypeString
}

func (l *lowerer) emitCondJump(cond parser.CondExpr, label string, negate bool, line, col int) error {
	if cond.Kind == "str_cmp" || ((cond.Op == "==" || cond.Op == "!=") && (l.isStringOperand(cond.Left) || l.isStringOperand(cond.Right))) {
		op := cond.Op
		if negate {
			op = negateCond(op)
		}
		leftVal, leftIsVar := cond.StrLeft, cond.StrLeftIsVar
		rightVal, rightIsVar := cond.StrRight, cond.StrRightIsVar
		if cond.Kind != "str_cmp" {
			if !cond.Left.IsVar || !cond.Right.IsVar {
				return fmt.Errorf("line %d:%d: cannot compare string with number", line, col)
			}
			leftVal, leftIsVar = cond.Left.VarName, true
			rightVal, rightIsVar = cond.Right.VarName, true
		}
		lText, lIsVar, lBuf, err := l.resolveStrCondSide(leftVal, leftIsVar, line, col)
		if err != nil {
			return err
		}
		rPath, rIsVar, rBuf, err := l.resolveStrCondSide(rightVal, rightIsVar, line, col)
		if err != nil {
			return err
		}
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:           OpJumpIfStr,
			Text:         lText,
			ContentIsVar: lIsVar,
			ContentBuf:   lBuf,
			Path:         rPath,
			PathIsVar:    rIsVar,
			CmdBuf:       rBuf,
			Negated:      op == "!=",
			Label:        label,
		})
		return nil
	}
	if cond.Kind == "is_root" {
		wantNotRoot := cond.Negated != negate
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:      OpJumpIfRoot,
			Negated: wantNotRoot,
			Label:   label,
		})
		return nil
	}
	if cond.Kind == "has_cmd" {
		wantMissing := cond.Negated != negate
		cmdText, cmdIsVar, cmdBuf, err := l.resolveStrCondSide(cond.StrLeft, cond.StrLeftIsVar, line, col)
		if err != nil {
			return err
		}
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:           OpJumpIfCmd,
			Text:         cmdText,
			ContentIsVar: cmdIsVar,
			ContentBuf:   cmdBuf,
			Negated:      wantMissing,
			Label:        label,
		})
		return nil
	}
	if cond.Kind == "contains" {
		wantNotContains := cond.Negated != negate
		path, pathIsVar, pathBuf, err := l.resolvePathOperand(cond.StrLeft, cond.StrLeftIsVar, "contains target", line, col)
		if err != nil {
			return err
		}
		needle, needleIsVar, needleBuf, err := l.resolveStrCondSide(cond.StrRight, cond.StrRightIsVar, line, col)
		if err != nil {
			return err
		}
		l.mod.Instrs = append(l.mod.Instrs, Instr{
			Op:           OpJumpIfContains,
			Path:         path,
			PathIsVar:    pathIsVar,
			CmdBuf:       pathBuf,
			Text:         needle,
			ContentIsVar: needleIsVar,
			ContentBuf:   needleBuf,
			Negated:      wantNotContains,
			Label:        label,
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
