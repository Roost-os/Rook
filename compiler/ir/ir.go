package ir

import (
	"fmt"
	"strings"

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
	OpGetArg
	OpGetEnv
	OpSetEnv
	OpCreateFile
	OpCreateFileVar
	OpWriteFile
	OpReadFile
	OpDeleteFile
	OpLink
	OpCopyFile
	OpMoveFile
	OpMkdir
	OpRmdir
	OpChmod
	OpChown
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
	OpJumpIfContains
	OpJumpIfCmd
	OpJumpIfRoot
	OpJumpIfStr
	OpBufClear
	OpBufAppendLit
	OpBufAppendStr
	OpBufAppendInt
	OpBufAppendFloat
	OpSleep
	OpExit
	OpExitVar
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

func (l *lowerer) emitInterpolatedShow(text string) {
	if !strings.Contains(text, "{") {
		l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrint, Text: text + "\n"})
		return
	}
	i := 0
	var lit strings.Builder
	flushLit := func(addNL bool) {
		if addNL {
			lit.WriteByte('\n')
		}
		if lit.Len() > 0 {
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrint, Text: lit.String()})
			lit.Reset()
		}
	}
	for i < len(text) {
		if text[i] == '{' {
			end := strings.IndexByte(text[i+1:], '}')
			if end > 0 {
				name := text[i+1 : i+1+end]
				if sym, ok := l.vars[name]; ok {
					flushLit(false)
					switch sym.typ {
					case parser.TypeInt:
						l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintInt, Slot: sym.slot, Negated: true})
					case parser.TypeFloat:
						l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintFloat, Slot: sym.slot, Negated: true})
					case parser.TypeString:
						l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpPrintString, CmdBuf: sym.slot, Negated: true})
					}
					i += end + 2
					continue
				}
			}
		}
		lit.WriteByte(text[i])
		i++
	}
	flushLit(true)
}

func (l *lowerer) buildInterpolatedBuf(text string) (int, bool) {
	if !strings.Contains(text, "{") {
		return 0, false
	}
	hasVar := false
	for i := 0; i < len(text); i++ {
		if text[i] == '{' {
			end := strings.IndexByte(text[i+1:], '}')
			if end > 0 {
				if _, ok := l.vars[text[i+1:i+1+end]]; ok {
					hasVar = true
					break
				}
			}
		}
	}
	if !hasVar {
		return 0, false
	}
	dstBuf := l.allocCmdBuf()
	l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpBufClear, CmdBuf: dstBuf})
	i := 0
	var lit strings.Builder
	flushLit := func() {
		if lit.Len() > 0 {
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpBufAppendLit, CmdBuf: dstBuf, Text: lit.String()})
			lit.Reset()
		}
	}
	for i < len(text) {
		if text[i] == '{' {
			end := strings.IndexByte(text[i+1:], '}')
			if end > 0 {
				name := text[i+1 : i+1+end]
				if sym, ok := l.vars[name]; ok {
					flushLit()
					switch sym.typ {
					case parser.TypeInt:
						l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpBufAppendInt, CmdBuf: dstBuf, Slot: sym.slot})
					case parser.TypeFloat:
						l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpBufAppendFloat, CmdBuf: dstBuf, Slot: sym.slot})
					case parser.TypeString:
						l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpBufAppendStr, CmdBuf: dstBuf, ContentBuf: sym.slot})
					}
					i += end + 2
					continue
				}
			}
		}
		lit.WriteByte(text[i])
		i++
	}
	flushLit()
	return dstBuf, true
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

func (l *lowerer) pushLoop(breakLbl, continueLbl string) {
	l.loopStack = append(l.loopStack, loopLabels{breakLbl: breakLbl, continueLbl: continueLbl})
}

func (l *lowerer) popLoop() {
	l.loopStack = l.loopStack[:len(l.loopStack)-1]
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
				if s.HasArg {
					idxOp, err := l.resolveIntOp(s.ArgIndex, s.Line, s.Col)
					if err != nil {
						return err
					}
					l.mod.Instrs = append(l.mod.Instrs, Instr{
						Op:     OpGetArg,
						Left:   idxOp,
						CmdBuf: bufIdx,
					})
					continue
				}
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
				l.emitInterpolatedShow(s.Text)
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

		case parser.ArgStmt:
			dstSym, ok := l.vars[s.Target]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.Target)
			}
			if dstSym.typ != parser.TypeString {
				return fmt.Errorf("line %d:%d: arg target %q must be string", s.Line, s.Col, s.Target)
			}
			idxOp, err := l.resolveIntOp(s.Index, s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:     OpGetArg,
				Left:   idxOp,
				CmdBuf: dstSym.slot,
			})

		case parser.GetEnvStmt:
			dstSym, ok := l.vars[s.Target]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.Target)
			}
			if dstSym.typ != parser.TypeString {
				return fmt.Errorf("line %d:%d: get_env target %q must be string", s.Line, s.Col, s.Target)
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:     OpGetEnv,
				Text:   s.Key,
				CmdBuf: dstSym.slot,
			})

		case parser.SetEnvStmt:
			entryBuf := l.allocCmdBuf()
			var valIsVar bool
			var valBuf int
			if s.IsVar {
				sym, ok := l.vars[s.Value]
				if !ok {
					return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.Value)
				}
				if sym.typ != parser.TypeString {
					return fmt.Errorf("line %d:%d: set_env value variable %q must be string", s.Line, s.Col, s.Value)
				}
				valIsVar = true
				valBuf = sym.slot
			} else if !s.SingleQuoted {
				if tmpBuf, ok := l.buildInterpolatedBuf(s.Value); ok {
					valIsVar = true
					valBuf = tmpBuf
				}
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:         OpSetEnv,
				Text:       s.Key,
				Path:       s.Value,
				PathIsVar:  valIsVar,
				CmdBuf:     valBuf,
				ContentBuf: entryBuf,
			})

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

		case parser.ReadStmt:
			dstSym, ok := l.vars[s.DestVar]
			if !ok {
				return fmt.Errorf("line %d:%d: undeclared variable %q", s.Line, s.Col, s.DestVar)
			}
			if dstSym.typ != parser.TypeString {
				return fmt.Errorf("line %d:%d: read target %q must be string", s.Line, s.Col, s.DestVar)
			}
			path, pathIsVar, pathBuf, err := l.resolvePathOperand(s.Target, s.MaybeVar, "read source", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:        OpReadFile,
				Path:      path,
				PathIsVar: pathIsVar,
				CmdBuf:    pathBuf,
				Slot:      dstSym.slot,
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

		case parser.MkdirStmt:
			p, isVar, buf, err := l.resolvePathOperand(s.Target, s.MaybeVar, "mkdir target", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:        OpMkdir,
				Path:      p,
				PathIsVar: isVar,
				CmdBuf:    buf,
			})

		case parser.RmdirStmt:
			p, isVar, buf, err := l.resolvePathOperand(s.Target, s.MaybeVar, "rmdir target", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:        OpRmdir,
				Path:      p,
				PathIsVar: isVar,
				CmdBuf:    buf,
				Append:    s.Recursive,
			})

		case parser.ChmodStmt:
			p, isVar, buf, err := l.resolvePathOperand(s.Target, s.MaybeVar, "chmod target", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:        OpChmod,
				Text:      s.ModeText,
				IntVal:    int64(s.Mode),
				Path:      p,
				PathIsVar: isVar,
				CmdBuf:    buf,
			})

		case parser.ChownStmt:
			p, isVar, buf, err := l.resolvePathOperand(s.Target, s.MaybeVar, "chown target", s.Line, s.Col)
			if err != nil {
				return err
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{
				Op:        OpChown,
				Text:      s.OwnerSpec,
				IntVal:    (int64(s.UID) << 32) | int64(s.GID),
				Append:    s.Numeric,
				Path:      p,
				PathIsVar: isVar,
				CmdBuf:    buf,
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
			} else if !s.SingleQuoted {
				if tmpBuf, ok := l.buildInterpolatedBuf(contentText); ok {
					contentIsVar = true
					contentBuf = tmpBuf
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

		case parser.ExitStmt:
			op, err := l.resolveIntOp(s.Code, s.Line, s.Col)
			if err != nil {
				return err
			}
			if op.IsVar {
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpExitVar, Slot: op.Slot})
			} else {
				l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpExit, Code: int(op.Imm)})
			}

		case parser.SleepStmt:
			op, err := l.resolveIntOp(s.Seconds, s.Line, s.Col)
			if err != nil {
				return err
			}
			if op.IsFloat {
				return fmt.Errorf("line %d:%d: sleep seconds must be integer", s.Line, s.Col)
			}
			l.mod.Instrs = append(l.mod.Instrs, Instr{Op: OpSleep, Left: op})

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
			NumSlots: 2, // slot 0 = status, slot 1 = argc
		},
		vars: map[string]varSym{
			"status": {typ: parser.TypeInt, slot: 0},
			"argc":   {typ: parser.TypeInt, slot: 1},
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
		case OpGetArg:
			fmt.Fprintf(&sb, "%04d: GET_ARG %s --> buf[%d]\n", i, formatOperand(instr.Left), instr.CmdBuf)
		case OpGetEnv:
			fmt.Fprintf(&sb, "%04d: GET_ENV %q --> buf[%d]\n", i, instr.Text, instr.CmdBuf)
		case OpSetEnv:
			fmt.Fprintf(&sb, "%04d: SET_ENV %q = %q\n", i, instr.Text, instr.Path)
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
		case OpMkdir:
			fmt.Fprintf(&sb, "%04d: MKDIR %q\n", i, instr.Path)
		case OpRmdir:
			fmt.Fprintf(&sb, "%04d: RMDIR %q recursive=%v\n", i, instr.Path, instr.Append)
		case OpChmod:
			fmt.Fprintf(&sb, "%04d: CHMOD %s --> %q\n", i, instr.Text, instr.Path)
		case OpChown:
			fmt.Fprintf(&sb, "%04d: CHOWN %s --> %q\n", i, instr.Text, instr.Path)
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
		case OpJumpIfStr:
			fmt.Fprintf(&sb, "%04d: JUMP_IF_STR neg=%v -> %s\n", i, instr.Negated, instr.Label)
		case OpBufClear:
			fmt.Fprintf(&sb, "%04d: BUF_CLEAR buf[%d]\n", i, instr.CmdBuf)
		case OpBufAppendLit:
			fmt.Fprintf(&sb, "%04d: BUF_APPEND_LIT buf[%d] %q\n", i, instr.CmdBuf, instr.Text)
		case OpBufAppendStr:
			fmt.Fprintf(&sb, "%04d: BUF_APPEND_STR buf[%d] += buf[%d]\n", i, instr.CmdBuf, instr.ContentBuf)
		case OpBufAppendInt:
			fmt.Fprintf(&sb, "%04d: BUF_APPEND_INT buf[%d] += slot[%d]\n", i, instr.CmdBuf, instr.Slot)
		case OpBufAppendFloat:
			fmt.Fprintf(&sb, "%04d: BUF_APPEND_FLOAT buf[%d] += slot[%d]\n", i, instr.CmdBuf, instr.Slot)
		case OpExit:
			fmt.Fprintf(&sb, "%04d: EXIT %d\n", i, instr.Code)
		case OpExitVar:
			fmt.Fprintf(&sb, "%04d: EXIT slot[%d]\n", i, instr.Slot)
		}
	}
	return sb.String()
}
