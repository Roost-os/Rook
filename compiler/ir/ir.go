package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Roost-os/Rook/compiler/lexer"
	"github.com/Roost-os/Rook/compiler/parser"
)

// OpKind represents an Intermediate Representation opcode.
type OpKind int

const (
	OpPrint OpKind = iota
	OpRun
	OpRunDynamic
	OpTakeRun
	OpCapture
	OpCreateFile
	OpCreateFileVar
	OpWriteFile
	OpDeleteFile
	OpLink
	OpCopyFile
	OpMoveFile
	OpStoreInt
	OpStoreFloat
	OpStoreString
	OpAssignInt
	OpAssignFloat
	OpPrintInt
	OpPrintFloat
	OpPrintString
	OpTakeInt
	OpTakeFloat
	OpLabel
	OpJump
	OpJumpIf
	OpJumpIfFloat
	OpJumpIfExists
	OpJumpIfRoot
	OpExit
)

// Operand represents an int/float slot or immediate literal.
type Operand struct {
	IsVar    bool
	IsFloat  bool
	Slot     int
	Imm      int64
	FloatImm float64
}

// Instr is a single backend-independent IR instruction.
type Instr struct {
	Op           OpKind
	Text         string
	Path         string
	Slot         int
	CmdBuf       int
	ContentBuf   int
	PathIsVar    bool
	ContentIsVar bool
	Append       bool
	Negated      bool
	IntVal       int64
	FloatVal     float64
	Left         Operand
	BinOp        string // "", "+", "-"
	Right        Operand
	Cond         string // "<", "<=", ">", ">=", "==", "!="
	Label        string
	Code         int
}

type varSym struct {
	typ  parser.VarType
	slot int
}

// Module holds the lowered IR instructions and variable slot count.
type Module struct {
	Instrs     []Instr
	NumSlots   int
	NumCmdBufs int
	DryRun     bool
}

type includedFile struct {
	name string
	abs  string
	dir  string
	prog *parser.Program
}

type boundFunc struct {
	body   []parser.Stmt
	cmdBuf int
}

type loopLabels struct {
	breakLbl    string
	continueLbl string
}

type lowerer struct {
	mod           *Module
	vars          map[string]varSym
	lets          map[string][]includedFile
	aliases       map[string][]includedFile
	funcs         map[string][]parser.Stmt
	funcAliases   map[string]boundFunc
	activeCmdBuf  int
	baseDir       string
	labelSeq      *int
	visiting      map[string]bool
	visitingFuncs map[string]bool
	loopStack     []loopLabels
}

func (l *lowerer) newLabel(prefix string) string {
	*l.labelSeq++
	return fmt.Sprintf("L_%s_%d", prefix, *l.labelSeq)
}

func (l *lowerer) allocTempSlot() int {
	s := l.mod.NumSlots
	l.mod.NumSlots++
	return s
}

func (l *lowerer) allocCmdBuf() int {
	if l.mod.NumCmdBufs == 0 {
		// Reserve slot 0 for default `take: 'run()'` / `run()`.
		l.mod.NumCmdBufs = 1
	}
	b := l.mod.NumCmdBufs
	l.mod.NumCmdBufs++
	return b
}

func (l *lowerer) ensureCmdBuf(idx int) {
	if idx+1 > l.mod.NumCmdBufs {
		l.mod.NumCmdBufs = idx + 1
	}
}

func (l *lowerer) resolveIntOp(op parser.IntOperand, line, col int) (Operand, error) {
	if op.IsFloat {
		return Operand{}, fmt.Errorf("line %d:%d: expected integer, got float", line, col)
	}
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

func (l *lowerer) isFloatOperand(op parser.IntOperand) bool {
	if op.IsFloat {
		return true
	}
	if op.IsVar {
		if sym, ok := l.vars[op.VarName]; ok && sym.typ == parser.TypeFloat {
			return true
		}
	}
	return false
}

func (l *lowerer) resolveFloatOp(op parser.IntOperand, line, col int) (Operand, error) {
	if op.IsFloat {
		return Operand{IsFloat: true, FloatImm: op.FloatImm}, nil
	}
	if !op.IsVar {
		return Operand{IsFloat: true, FloatImm: float64(op.Imm)}, nil
	}
	sym, ok := l.vars[op.VarName]
	if !ok {
		return Operand{}, fmt.Errorf("line %d:%d: undeclared variable %q", line, col, op.VarName)
	}
	if sym.typ != parser.TypeFloat {
		return Operand{}, fmt.Errorf("line %d:%d: cannot mix int variable %q in float expression", line, col, op.VarName)
	}
	return Operand{IsVar: true, IsFloat: true, Slot: sym.slot}, nil
}

func (l *lowerer) resolvePathOperand(name string, maybeVar bool, role string, line, col int) (string, bool, int, error) {
	if maybeVar {
		if sym, ok := l.vars[name]; ok {
			if sym.typ != parser.TypeString {
				return "", false, 0, fmt.Errorf("line %d:%d: %s %q must be string or set binding", line, col, role, name)
			}
			return "", true, sym.slot, nil
		}
		if files, ok := l.aliases[name]; ok && len(files) > 0 {
			return files[0].abs, false, 0, nil
		}
	}
	return name, false, 0, nil
}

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

func (l *lowerer) pushLoop(breakLbl, continueLbl string) {
	l.loopStack = append(l.loopStack, loopLabels{breakLbl: breakLbl, continueLbl: continueLbl})
}

func (l *lowerer) popLoop() {
	l.loopStack = l.loopStack[:len(l.loopStack)-1]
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
			if s.Type == parser.TypeString {
				bufIdx := l.allocCmdBuf()
				l.vars[s.Name] = varSym{typ: s.Type, slot: bufIdx}
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:     OpStoreString,
					CmdBuf: bufIdx,
					Text:   s.StrVal,
				})
				continue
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
			if sym.typ == parser.TypeFloat {
				if s.Expr.Op == "%" {
					return fmt.Errorf("line %d:%d: modulo '%%' is only supported on int", s.Line, s.Col)
				}
				left, err := l.resolveFloatOp(s.Expr.Left, s.Line, s.Col)
				if err != nil {
					return err
				}
				var right Operand
				if s.Expr.Op != "" {
					right, err = l.resolveFloatOp(s.Expr.Right, s.Line, s.Col)
					if err != nil {
						return err
					}
				}
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:    OpAssignFloat,
					Slot:  sym.slot,
					Left:  left,
					BinOp: s.Expr.Op,
					Right: right,
				})
				continue
			}
			if sym.typ != parser.TypeInt {
				return fmt.Errorf("line %d:%d: assignment only supported on int and float variables (%q)", s.Line, s.Col, s.Name)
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
			switch sym.typ {
			case parser.TypeInt:
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintInt, Slot: sym.slot})
			case parser.TypeFloat:
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintFloat, Slot: sym.slot})
			case parser.TypeString:
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintString, CmdBuf: sym.slot})
			}

		case parser.CaptureStmt:
			dstSym, ok := l.vars[s.Target]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.Target)
			}
			if dstSym.typ != parser.TypeString {
				return fmt.Errorf("line %d:%d: capture target %q must be string", s.Line, s.Col, s.Target)
			}
			var srcIsVar bool
			var srcBuf int
			if s.IsVar {
				srcSym, ok := l.vars[s.Cmd]
				if !ok {
					return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.Cmd)
				}
				if srcSym.typ != parser.TypeString {
					return fmt.Errorf("line %d:%d: capture command variable %q must be string", s.Line, s.Col, s.Cmd)
				}
				srcIsVar = true
				srcBuf = srcSym.slot
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:           OpCapture,
				Text:         s.Cmd,
				ContentIsVar: srcIsVar,
				ContentBuf:   srcBuf,
				CmdBuf:       dstSym.slot,
			})

		case parser.RunStmt:
			if !s.IsVar {
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:   OpRun,
					Text: s.Cmd,
				})
				continue
			}
			sym, ok := l.vars[s.VarName]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.VarName)
			}
			if sym.typ != parser.TypeString {
				return fmt.Errorf("line %d:%d: run variable %q must be string", s.Line, s.Col, s.VarName)
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:     OpRunDynamic,
				CmdBuf: sym.slot,
			})

		case parser.RunDynamicStmt:
			l.ensureCmdBuf(l.activeCmdBuf)
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:     OpRunDynamic,
				CmdBuf: l.activeCmdBuf,
			})

		case parser.TakeRunStmt:
			l.ensureCmdBuf(l.activeCmdBuf)
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:     OpTakeRun,
				CmdBuf: l.activeCmdBuf,
			})

		case parser.CreateStmt:
			if s.MaybeVar {
				if sym, ok := l.vars[s.Path]; ok {
					if sym.typ != parser.TypeString {
						return fmt.Errorf("line %d:%d: create path variable %q must be string", s.Line, s.Col, s.Path)
					}
					l.mod.Instrs = append(l.mod.Instrs, Instr{
						Op:     OpCreateFileVar,
						CmdBuf: sym.slot,
					})
					continue
				}
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:   OpCreateFile,
				Text: s.Path,
			})

		case parser.WriteStmt:
			var contentIsVar bool
			var contentBuf int
			contentText := s.Content
			if s.ContentMaybeVar {
				if csym, ok := l.vars[s.Content]; ok {
					if csym.typ != parser.TypeString {
						return fmt.Errorf("line %d:%d: write content variable %q must be string", s.Line, s.Col, s.Content)
					}
					contentIsVar = true
					contentBuf = csym.slot
				} else {
					contentText = s.Content + "\n"
				}
			}
			if sym, ok := l.vars[s.Target]; ok {
				if sym.typ != parser.TypeString {
					return fmt.Errorf("line %d:%d: write target %q must be string or set binding", s.Line, s.Col, s.Target)
				}
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:           OpWriteFile,
					PathIsVar:    true,
					CmdBuf:       sym.slot,
					ContentIsVar: contentIsVar,
					ContentBuf:   contentBuf,
					Text:         contentText,
					Append:       s.Append,
				})
				continue
			}
			files, ok := l.aliases[s.Target]
			if !ok {
				return fmt.Errorf("line %d:%d: undefined write target %q", s.Line, s.Col, s.Target)
			}
			for _, f := range files {
				l.mod.Instrs = append(l.mod.Instrs, Instr{
					Op:           OpWriteFile,
					Path:         f.abs,
					ContentIsVar: contentIsVar,
					ContentBuf:   contentBuf,
					Text:         contentText,
					Append:       s.Append,
				})
			}

		case parser.MoveStmt:
			srcPath, srcIsVar, srcBuf, err := l.resolvePathOperand(s.Source, s.SourceMaybeVar, "move source", s.Line, s.Col)
			if err != nil {
				return err
			}
			destPath, destIsVar, destBuf, err := l.resolvePathOperand(s.Dest, s.DestMaybeVar, "move destination", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:           OpMoveFile,
				Text:         srcPath,
				ContentIsVar: srcIsVar,
				ContentBuf:   srcBuf,
				Path:         destPath,
				PathIsVar:    destIsVar,
				CmdBuf:       destBuf,
				Append:       s.Append,
			})

		case parser.CopyStmt:
			srcPath, srcIsVar, srcBuf, err := l.resolvePathOperand(s.Source, s.SourceMaybeVar, "copy source", s.Line, s.Col)
			if err != nil {
				return err
			}
			destPath, destIsVar, destBuf, err := l.resolvePathOperand(s.Dest, s.DestMaybeVar, "copy destination", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:           OpCopyFile,
				Text:         srcPath,
				ContentIsVar: srcIsVar,
				ContentBuf:   srcBuf,
				Path:         destPath,
				PathIsVar:    destIsVar,
				CmdBuf:       destBuf,
				Append:       s.Append,
			})

		case parser.LinkStmt:
			srcPath, srcIsVar, srcBuf, err := l.resolvePathOperand(s.Source, s.SourceMaybeVar, "link source", s.Line, s.Col)
			if err != nil {
				return err
			}
			destPath, destIsVar, destBuf, err := l.resolvePathOperand(s.Dest, s.DestMaybeVar, "link destination", s.Line, s.Col)
			if err != nil {
				return err
			}

			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:           OpLink,
				Text:         srcPath,
				ContentIsVar: srcIsVar,
				ContentBuf:   srcBuf,
				Path:         destPath,
				PathIsVar:    destIsVar,
				CmdBuf:       destBuf,
			})

		case parser.DeleteStmt:
			if s.MaybeVar {
				if sym, ok := l.vars[s.Target]; ok {
					if sym.typ != parser.TypeString {
						return fmt.Errorf("line %d:%d: delete target %q must be string or set binding", s.Line, s.Col, s.Target)
					}
					l.mod.Instrs = append(l.mod.Instrs, Instr{
						Op:        OpDeleteFile,
						PathIsVar: true,
						CmdBuf:    sym.slot,
					})
					continue
				}
				if files, ok := l.aliases[s.Target]; ok {
					for _, f := range files {
						l.mod.Instrs = append(l.mod.Instrs, Instr{
							Op:   OpDeleteFile,
							Path: f.abs,
						})
					}
					continue
				}
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:   OpDeleteFile,
				Path: s.Target,
			})

		case parser.TakeStmt:
			sym, ok := l.vars[s.VarName]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q (declare it first with int or float)", s.Line, s.Col, s.VarName)
			}
			switch sym.typ {
			case parser.TypeInt:
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpTakeInt, Slot: sym.slot})
			case parser.TypeFloat:
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpTakeFloat, Slot: sym.slot})
			case parser.TypeString:
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpTakeRun, CmdBuf: sym.slot})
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
			stepLbl := l.newLabel("loop_step")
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
			l.pushLoop(endLbl, stepLbl)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.popLoop()
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpLabel, Label: stepLbl},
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
					delete(l.vars, decl.Name)
				}
				if err := l.lowerStmts([]parser.Stmt{s.Init}); err != nil {
					return err
				}
			}
			startLbl := l.newLabel("cfor_start")
			stepLbl := l.newLabel("cfor_step")
			endLbl := l.newLabel("cfor_end")
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: startLbl})
			if err := l.emitCondJump(s.Cond, endLbl, true, s.Line, s.Col); err != nil {
				return err
			}
			l.pushLoop(endLbl, stepLbl)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.popLoop()
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: stepLbl})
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
			stepLbl := l.newLabel("for_step")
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
			l.pushLoop(endLbl, stepLbl)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.popLoop()
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpLabel, Label: stepLbl},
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
			startLbl := l.newLabel("while_start")
			endLbl := l.newLabel("while_end")
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: startLbl})
			if err := l.emitCondJump(s.Cond, endLbl, true, s.Line, s.Col); err != nil {
				return err
			}
			l.pushLoop(endLbl, startLbl)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.popLoop()
			l.mod.Instrs = append(l.mod.Instrs,
				Instr{Op: OpJump, Label: startLbl},
				Instr{Op: OpLabel, Label: endLbl},
			)

		case parser.DoWhileStmt:
			startLbl := l.newLabel("dowhile_start")
			condLbl := l.newLabel("dowhile_cond")
			endLbl := l.newLabel("dowhile_end")
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: startLbl})
			l.pushLoop(endLbl, condLbl)
			if err := l.lowerStmts(s.Body); err != nil {
				return err
			}
			l.popLoop()
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: condLbl})
			if err := l.emitCondJump(s.Cond, startLbl, false, s.Line, s.Col); err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: endLbl})

		case parser.BreakStmt:
			if len(l.loopStack) == 0 {
				return fmt.Errorf("line %d:%d: 'break' used outside of a loop", s.Line, s.Col)
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpJump, Label: l.loopStack[len(l.loopStack)-1].breakLbl})

		case parser.ContinueStmt:
			if len(l.loopStack) == 0 {
				return fmt.Errorf("line %d:%d: 'continue' used outside of a loop", s.Line, s.Col)
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpJump, Label: l.loopStack[len(l.loopStack)-1].continueLbl})

		case parser.IfStmt:
			endLbl := l.newLabel("if_end")
			for _, br := range s.Branches {
				nextLbl := l.newLabel("if_next")
				if err := l.emitCondJump(br.Cond, nextLbl, true, s.Line, s.Col); err != nil {
					return err
				}
				if err := l.lowerStmts(br.Body); err != nil {
					return err
				}
				l.mod.Instrs = append(l.mod.Instrs,
					Instr{Op: OpJump, Label: endLbl},
					Instr{Op: OpLabel, Label: nextLbl},
				)
			}
			if len(s.ElseBody) > 0 {
				if err := l.lowerStmts(s.ElseBody); err != nil {
					return err
				}
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: endLbl})

		case parser.WhenStmt:
			endLbl := l.newLabel("when_end")
			if err := l.emitCondJump(s.Cond, endLbl, true, s.Line, s.Col); err != nil {
				return err
			}
			if err := l.lowerStmts([]parser.Stmt{s.Body}); err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpLabel, Label: endLbl})

		case parser.IncludeStmt:
			files, err := l.loadIncludes([]parser.IncludeStmt{s})
			if err != nil {
				return err
			}
			for _, f := range files {
				if err := l.runIncluded(f); err != nil {
					return err
				}
			}

		case parser.LetStmt:
			files, err := l.loadIncludes(s.Includes)
			if err != nil {
				return err
			}
			l.lets[s.Name] = files

		case parser.SetStmt:
			files, ok := l.lets[s.LetName]
			if !ok {
				return fmt.Errorf("line %d:%d: undefined let binding %q", s.Line, s.Col, s.LetName)
			}
			if s.FileName == "" || s.FileName == "*" {
				l.aliases[s.VarName] = files
				continue
			}
			var matched []includedFile
			for _, f := range files {
				if f.name == s.FileName {
					matched = append(matched, f)
					break
				}
			}
			if len(matched) == 0 {
				return fmt.Errorf("line %d:%d: file %q not found in let.%s", s.Line, s.Col, s.FileName, s.LetName)
			}
			l.aliases[s.VarName] = matched

		case parser.FuncStmt:
			if _, exists := l.funcs[s.Name]; exists {
				return fmt.Errorf("line %d:%d: function %q already declared", s.Line, s.Col, s.Name)
			}
			l.funcs[s.Name] = s.Body

		case parser.TakeCallStmt:
			body, ok := l.funcs[s.FuncName]
			if !ok {
				return fmt.Errorf("line %d:%d: undefined function %q", s.Line, s.Col, s.FuncName)
			}
			if s.Alias == "" {
				if err := l.callFunc(s.FuncName, body, 0, s.Line, s.Col); err != nil {
					return err
				}
				continue
			}
			var takeStmts []parser.Stmt
			var actionStmts []parser.Stmt
			for _, st := range body {
				if _, isTake := st.(parser.TakeRunStmt); isTake {
					takeStmts = append(takeStmts, st)
				} else {
					actionStmts = append(actionStmts, st)
				}
			}
			bufIdx := l.allocCmdBuf()
			if len(takeStmts) > 0 {
				if err := l.callFunc(s.FuncName, takeStmts, bufIdx, s.Line, s.Col); err != nil {
					return err
				}
			}
			l.funcAliases[s.Alias] = boundFunc{body: actionStmts, cmdBuf: bufIdx}

		case parser.CallStmt:
			if files, ok := l.aliases[s.Name]; ok {
				for _, f := range files {
					if err := l.runIncluded(f); err != nil {
						return err
					}
				}
				continue
			}
			if bound, ok := l.funcAliases[s.Name]; ok {
				if err := l.callFunc(s.Name, bound.body, bound.cmdBuf, s.Line, s.Col); err != nil {
					return err
				}
				continue
			}
			if body, ok := l.funcs[s.Name]; ok {
				if err := l.callFunc(s.Name, body, 0, s.Line, s.Col); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("line %d:%d: unknown statement or binding %q", s.Line, s.Col, s.Name)

		default:
			return fmt.Errorf("unsupported AST statement %T", stmt)
		}
	}
	return nil
}

func (l *lowerer) resolvePath(raw string) string {
	if filepath.IsAbs(raw) {
		return raw
	}
	joined := filepath.Join(l.baseDir, raw)
	if _, err := os.Stat(joined); err == nil {
		return joined
	}
	return raw
}

func (l *lowerer) loadFile(path string, line, col int) (includedFile, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if l.visiting[abs] {
		return includedFile{}, fmt.Errorf("line %d:%d: circular include detected for %q", line, col, path)
	}
	srcBytes, err := os.ReadFile(abs)
	if err != nil {
		return includedFile{}, fmt.Errorf("line %d:%d: failed to read %q: %v", line, col, path, err)
	}
	tokens, err := lexer.Lex(string(srcBytes))
	if err != nil {
		return includedFile{}, fmt.Errorf("%s: %v", abs, err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		return includedFile{}, fmt.Errorf("%s: %v", abs, err)
	}
	return includedFile{
		name: filepath.Base(abs),
		abs:  abs,
		dir:  filepath.Dir(abs),
		prog: prog,
	}, nil
}

func (l *lowerer) loadIncludes(includes []parser.IncludeStmt) ([]includedFile, error) {
	var out []includedFile
	for _, inc := range includes {
		for _, raw := range inc.Paths {
			resolved := l.resolvePath(raw)
			info, err := os.Stat(resolved)
			if err != nil {
				return nil, fmt.Errorf("line %d:%d: cannot access include path %q: %v", inc.Line, inc.Col, raw, err)
			}
			if !info.IsDir() {
				f, err := l.loadFile(resolved, inc.Line, inc.Col)
				if err != nil {
					return nil, err
				}
				out = append(out, f)
				continue
			}

			entries, err := os.ReadDir(resolved)
			if err != nil {
				return nil, fmt.Errorf("line %d:%d: cannot read directory %q: %v", inc.Line, inc.Col, raw, err)
			}
			var names []string
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".rk") {
					names = append(names, e.Name())
				}
			}
			sort.Strings(names)
			for _, name := range names {
				f, err := l.loadFile(filepath.Join(resolved, name), inc.Line, inc.Col)
				if err != nil {
					return nil, err
				}
				out = append(out, f)
			}
		}
	}
	return out, nil
}

func (l *lowerer) callFunc(name string, body []parser.Stmt, cmdBuf int, line, col int) error {
	if l.visitingFuncs[name] {
		return fmt.Errorf("line %d:%d: recursive call to function %q is not supported", line, col, name)
	}
	l.visitingFuncs[name] = true
	defer delete(l.visitingFuncs, name)

	child := &lowerer{
		mod:           l.mod,
		vars:          make(map[string]varSym),
		lets:          l.lets,
		aliases:       l.aliases,
		funcs:         l.funcs,
		funcAliases:   l.funcAliases,
		activeCmdBuf:  cmdBuf,
		baseDir:       l.baseDir,
		labelSeq:      l.labelSeq,
		visiting:      l.visiting,
		visitingFuncs: l.visitingFuncs,
	}
	return child.lowerStmts(body)
}

func (l *lowerer) runIncluded(f includedFile) error {
	l.visiting[f.abs] = true
	defer delete(l.visiting, f.abs)

	// Included files run with their own isolated variable scope.
	child := &lowerer{
		mod:           l.mod,
		vars:          make(map[string]varSym),
		lets:          make(map[string][]includedFile),
		aliases:       make(map[string][]includedFile),
		funcs:         make(map[string][]parser.Stmt),
		funcAliases:   make(map[string]boundFunc),
		activeCmdBuf:  l.activeCmdBuf,
		baseDir:       f.dir,
		labelSeq:      l.labelSeq,
		visiting:      l.visiting,
		visitingFuncs: make(map[string]bool),
	}
	return child.lowerStmts(f.prog.Statements)
}

// Lower converts a parsed AST into a flat IR module using "." as baseDir.
func Lower(prog *parser.Program) (*Module, error) {
	return LowerWithDir(prog, ".")
}

// LowerWithDir converts a parsed AST into a flat IR module, resolving relative
// include paths against baseDir.
func LowerWithDir(prog *parser.Program, baseDir string) (*Module, error) {
	seq := 0
	l := &lowerer{
		mod: &Module{
			NumSlots: 1, // slot 0 is reserved for built-in `status`
		},
		vars: map[string]varSym{
			"status": {typ: parser.TypeInt, slot: 0},
		},
		lets:          make(map[string][]includedFile),
		aliases:       make(map[string][]includedFile),
		funcs:         make(map[string][]parser.Stmt),
		funcAliases:   make(map[string]boundFunc),
		activeCmdBuf:  0,
		baseDir:       baseDir,
		labelSeq:      &seq,
		visiting:      make(map[string]bool),
		visitingFuncs: make(map[string]bool),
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
	if op.IsFloat {
		return fmt.Sprintf("%v", op.FloatImm)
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
		case OpRun:
			fmt.Fprintf(&sb, "%04d: RUN %q\n", i, instr.Text)
		case OpRunDynamic:
			fmt.Fprintf(&sb, "%04d: RUN_DYNAMIC\n", i)
		case OpTakeRun:
			fmt.Fprintf(&sb, "%04d: TAKE_RUN\n", i)
		case OpCapture:
			fmt.Fprintf(&sb, "%04d: CAPTURE %q --> buf[%d]\n", i, instr.Text, instr.CmdBuf)
		case OpCreateFile:
			fmt.Fprintf(&sb, "%04d: CREATE_FILE %q\n", i, instr.Text)
		case OpCreateFileVar:
			fmt.Fprintf(&sb, "%04d: CREATE_FILE_VAR buf[%d]\n", i, instr.CmdBuf)
		case OpWriteFile:
			fmt.Fprintf(&sb, "%04d: WRITE_FILE append=%v\n", i, instr.Append)
		case OpDeleteFile:
			fmt.Fprintf(&sb, "%04d: DELETE_FILE\n", i)
		case OpLink:
			fmt.Fprintf(&sb, "%04d: LINK %q --> %q\n", i, instr.Text, instr.Path)
		case OpCopyFile:
			fmt.Fprintf(&sb, "%04d: COPY %q --> %q append=%v\n", i, instr.Text, instr.Path, instr.Append)
		case OpMoveFile:
			fmt.Fprintf(&sb, "%04d: MOVE %q --> %q append=%v\n", i, instr.Text, instr.Path, instr.Append)
		case OpStoreInt:
			fmt.Fprintf(&sb, "%04d: STORE_INT slot[%d] = %d\n", i, instr.Slot, instr.IntVal)
		case OpStoreFloat:
			fmt.Fprintf(&sb, "%04d: STORE_FLOAT slot[%d] = %v\n", i, instr.Slot, instr.FloatVal)
		case OpStoreString:
			fmt.Fprintf(&sb, "%04d: STORE_STRING buf[%d] = %q\n", i, instr.CmdBuf, instr.Text)
		case OpAssignInt:
			if instr.BinOp == "" {
				fmt.Fprintf(&sb, "%04d: ASSIGN slot[%d] = %s\n", i, instr.Slot, formatOperand(instr.Left))
			} else {
				fmt.Fprintf(&sb, "%04d: ASSIGN slot[%d] = %s %s %s\n", i, instr.Slot, formatOperand(instr.Left), instr.BinOp, formatOperand(instr.Right))
			}
		case OpAssignFloat:
			if instr.BinOp == "" {
				fmt.Fprintf(&sb, "%04d: ASSIGN_FLOAT slot[%d] = %s\n", i, instr.Slot, formatOperand(instr.Left))
			} else {
				fmt.Fprintf(&sb, "%04d: ASSIGN_FLOAT slot[%d] = %s %s %s\n", i, instr.Slot, formatOperand(instr.Left), instr.BinOp, formatOperand(instr.Right))
			}
		case OpPrintInt:
			fmt.Fprintf(&sb, "%04d: PRINT_INT slot[%d]\n", i, instr.Slot)
		case OpPrintFloat:
			fmt.Fprintf(&sb, "%04d: PRINT_FLOAT slot[%d]\n", i, instr.Slot)
		case OpPrintString:
			fmt.Fprintf(&sb, "%04d: PRINT_STRING buf[%d]\n", i, instr.CmdBuf)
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
		case OpJumpIfFloat:
			fmt.Fprintf(&sb, "%04d: JUMP_IF_FLOAT %s %s %s -> %s\n", i, formatOperand(instr.Left), instr.Cond, formatOperand(instr.Right), instr.Label)
		case OpJumpIfExists:
			fmt.Fprintf(&sb, "%04d: JUMP_IF_EXISTS neg=%v -> %s\n", i, instr.Negated, instr.Label)
		case OpJumpIfRoot:
			fmt.Fprintf(&sb, "%04d: JUMP_IF_ROOT neg=%v -> %s\n", i, instr.Negated, instr.Label)
		case OpExit:
			fmt.Fprintf(&sb, "%04d: EXIT %d\n", i, instr.Code)
		}
	}
	return sb.String()
}
