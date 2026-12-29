package codegen

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/Roost-os/Rook/compiler/ir"
)

type ripPatch struct {
	dispOffset int
	instrEnd   int
	targetKind int // 0 = rodata, 1 = bss
	offset     int
}

type relPatch struct {
	dispOffset int
	instrEnd   int
	label      string
}

type asm struct {
	code       []byte
	rodata     []byte
	labels     map[string]int
	ripPatches []ripPatch
	relPatches []relPatch
}

func newAsm() *asm {
	return &asm{
		labels: make(map[string]int),
	}
}

func (a *asm) label(name string) {
	a.labels[name] = len(a.code)
}

func (a *asm) emit(b ...byte) {
	a.code = append(a.code, b...)
}

func (a *asm) emitU32(v uint32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	a.code = append(a.code, buf[:]...)
}

func (a *asm) emitU64(v uint64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], v)
	a.code = append(a.code, buf[:]...)
}

func (a *asm) addRodata(b []byte) int {
	off := len(a.rodata)
	a.rodata = append(a.rodata, b...)
	return off
}

func (a *asm) addRodataU64(v uint64) int {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], v)
	return a.addRodata(buf[:])
}

func (a *asm) leaRodata(modrm byte, rodataOff int) {
	// 48 8d <modrm> <disp32>
	a.emit(0x48, 0x8d, modrm)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     rodataOff,
	})
}

func (a *asm) leaBss(modrm byte, bssOff int) {
	a.emit(0x48, 0x8d, modrm)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) movRaxFromBss(bssOff int) {
	// mov rax, [rip + disp32] -> 48 8b 05 <disp32>
	a.emit(0x48, 0x8b, 0x05)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) movRcxFromBss(bssOff int) {
	// mov rcx, [rip + disp32] -> 48 8b 0d <disp32>
	a.emit(0x48, 0x8b, 0x0d)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) loadRax(op ir.Operand) {
	if op.IsVar {
		a.movRaxFromBss(op.Slot * 8)
		return
	}
	a.emit(0x48, 0xb8)
	a.emitU64(uint64(op.Imm))
}

func (a *asm) loadRcx(op ir.Operand) {
	if op.IsVar {
		a.movRcxFromBss(op.Slot * 8)
		return
	}
	a.emit(0x48, 0xb9)
	a.emitU64(uint64(op.Imm))
}

func (a *asm) loadXmm0(op ir.Operand) {
	if op.IsVar {
		a.movsdXmm0FromBss(op.Slot * 8)
		return
	}
	roOff := a.addRodataU64(math.Float64bits(op.FloatImm))
	a.movsdXmm0FromRodata(roOff)
}

func (a *asm) movsdXmm1FromBss(bssOff int) {
	// movsd xmm1, [rip + disp32] -> f2 0f 10 0d <disp32>
	a.emit(0xf2, 0x0f, 0x10, 0x0d)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) loadXmm1(op ir.Operand) {
	if op.IsVar {
		a.movsdXmm1FromBss(op.Slot * 8)
		return
	}
	roOff := a.addRodataU64(math.Float64bits(op.FloatImm))
	a.movsdXmm1FromRodata(roOff)
}

func (a *asm) movBssFromRax(bssOff int) {
	// mov [rip + disp32], rax -> 48 89 05 <disp32>
	a.emit(0x48, 0x89, 0x05)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) movsdXmm0FromRodata(rodataOff int) {
	// movsd xmm0, [rip + disp32] -> f2 0f 10 05 <disp32>
	a.emit(0xf2, 0x0f, 0x10, 0x05)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     rodataOff,
	})
}

func (a *asm) movsdXmm1FromRodata(rodataOff int) {
	// movsd xmm1, [rip + disp32] -> f2 0f 10 0d <disp32>
	a.emit(0xf2, 0x0f, 0x10, 0x0d)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     rodataOff,
	})
}

func (a *asm) movsdXmm0FromBss(bssOff int) {
	a.emit(0xf2, 0x0f, 0x10, 0x05)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) movsdBssFromXmm0(bssOff int) {
	// movsd [rip + disp32], xmm0 -> f2 0f 11 05 <disp32>
	a.emit(0xf2, 0x0f, 0x11, 0x05)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     bssOff,
	})
}

func (a *asm) call(label string) {
	a.emit(0xe8)
	dispOff := len(a.code)
	a.emitU32(0)
	a.relPatches = append(a.relPatches, relPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		label:      label,
	})
}

func (a *asm) jmp(label string) {
	a.emit(0xe9)
	dispOff := len(a.code)
	a.emitU32(0)
	a.relPatches = append(a.relPatches, relPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		label:      label,
	})
}

func (a *asm) jcc(cc byte, label string) {
	a.emit(0x0f, cc)
	dispOff := len(a.code)
	a.emitU32(0)
	a.relPatches = append(a.relPatches, relPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		label:      label,
	})
}

// CompileX86_64 lowers an IR module into raw x86_64 Linux machine code
// followed by read-only data, and returns the required .bss size.
func CompileX86_64(mod *ir.Module) ([]byte, uint64, error) {
	a := newAsm()

	slotsBytes := mod.NumSlots * 8
	outBufOff := slotsBytes
	inBufOff := outBufOff + 64
	envpOff := inBufOff + 128
	runArgvOff := envpOff + 8
	cmdBufOff := runArgvOff + 40
	numCmdBufs := mod.NumCmdBufs
	if numCmdBufs < 1 {
		numCmdBufs = 1
	}
	pathBufOff := cmdBufOff + numCmdBufs*256
	wstatusOff := pathBufOff + 256
	dryFlagOff := wstatusOff + 8
	argvBaseOff := dryFlagOff + 8
	envTableOff := argvBaseOff + 8
	envCountOff := envTableOff + 256*8
	bssSize := uint64(envCountOff + 8)

	var needPrintInt, needPrintFloat, needPrintString, needPrintRaw, needStrEq, needBufInterp, needTakeInt, needTakeFloat, needRun, needTakeRun, needCapture, needGetArg, needGetEnv, needSetEnv, needHasCmd, needCreateFile, needWriteFile, needReadFile, needFileContains, needCopyFile, needMkdir, needRmdirRec, needChownName bool
	for _, instr := range mod.Instrs {
		switch instr.Op {
		case ir.OpPrintInt:
			needPrintInt = true
		case ir.OpPrintFloat:
			needPrintFloat = true
			needPrintInt = true
		case ir.OpPrintString:
			needPrintString = true
			if instr.Negated {
				needPrintRaw = true
			}
		case ir.OpJumpIfStr:
			needStrEq = true
		case ir.OpJumpIfContains:
			needFileContains = true
		case ir.OpJumpIfCmd:
			needHasCmd = true
		case ir.OpBufClear, ir.OpBufAppendLit, ir.OpBufAppendStr, ir.OpBufAppendInt, ir.OpBufAppendFloat:
			needBufInterp = true
		case ir.OpTakeInt:
			needTakeInt = true
		case ir.OpTakeFloat:
			needTakeFloat = true
		case ir.OpSleep:
			if instr.Left.IsVar {
				needPrintInt = true
			}
		case ir.OpRun, ir.OpRunDynamic:
			needRun = true
			needPrintString = true
		case ir.OpTakeRun:
			needTakeRun = true
		case ir.OpGetArg:
			needGetArg = true
		case ir.OpGetEnv:
			needGetEnv = true
		case ir.OpSetEnv:
			needSetEnv = true
			needPrintString = true
		case ir.OpCapture:
			needRun = true
			needCapture = true
			needPrintString = true
		case ir.OpCreateFile, ir.OpCreateFileVar:
			needCreateFile = true
			needPrintString = true
		case ir.OpMkdir:
			needMkdir = true
			needPrintString = true
		case ir.OpWriteFile:
			needWriteFile = true
			needPrintString = true
		case ir.OpReadFile:
			needReadFile = true
		case ir.OpDeleteFile:
			needPrintString = true
		case ir.OpChmod:
			needPrintString = true
			needPrintRaw = true
		case ir.OpChown:
			needPrintString = true
			needPrintRaw = true
			if !instr.Append {
				needChownName = true
				needRun = true
			}
		case ir.OpRmdir:
			needPrintString = true
			if instr.Append {
				needRmdirRec = true
				needRun = true
			}
		case ir.OpLink:
			needPrintString = true
			needPrintRaw = true
		case ir.OpCopyFile, ir.OpMoveFile:
			needCopyFile = true
			needPrintString = true
			needPrintRaw = true
		}
	}

	// Save initial stack pointer (points to argc, followed by argv[0..])
	a.emit(0x48, 0x89, 0xe0) // mov rax, rsp
	a.movBssFromRax(argvBaseOff)

	if mod.DryRun {
		a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00) // mov rax, 1
		a.movBssFromRax(dryFlagOff)
	}
	// Scan argv[1..argc-1]: count non-"--dry" args into slot[1] (argc) and set dryFlagOff if "--dry" seen
	a.emit(0x45, 0x31, 0xc0)                // xor r8d, r8d (user argc = 0)
	a.emit(0x48, 0x8b, 0x0c, 0x24)          // mov rcx, [rsp] (raw argc)
	a.emit(0x48, 0x83, 0xf9, 0x02)          // cmp rcx, 2
	a.jcc(0x8c, "arg_scan_done")            // jl arg_scan_done
	a.emit(0x48, 0xc7, 0xc3, 0x01, 0, 0, 0) // mov rbx, 1
	a.label("arg_scan_loop")
	a.emit(0x48, 0x39, 0xcb)                   // cmp rbx, rcx
	a.jcc(0x8d, "arg_scan_done")               // jge arg_scan_done
	a.emit(0x48, 0x8b, 0x74, 0xdc, 0x08)       // mov rsi, [rsp + rbx*8 + 8]
	a.emit(0x81, 0x3e, 0x2d, 0x2d, 0x64, 0x72) // cmp dword [rsi], "--dr"
	a.jcc(0x85, "arg_scan_user")               // jne arg_scan_user
	a.emit(0x66, 0x81, 0x7e, 0x04, 0x79, 0x00) // cmp word [rsi + 4], "y\0"
	a.jcc(0x85, "arg_scan_user")               // jne arg_scan_user
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)    // mov rax, 1
	a.movBssFromRax(dryFlagOff)
	a.jmp("arg_scan_next")
	a.label("arg_scan_user")
	a.emit(0x49, 0xff, 0xc0) // inc r8
	a.label("arg_scan_next")
	a.emit(0x48, 0xff, 0xc3) // inc rbx
	a.jmp("arg_scan_loop")
	a.label("arg_scan_done")
	a.emit(0x4c, 0x89, 0xc0) // mov rax, r8
	a.movBssFromRax(8)       // store into slot[1] (argc)

	if needRun || needGetEnv || needSetEnv || needHasCmd {
		// Copy initial envp pointers from stack into mutable envTableOff in .bss
		a.emit(0x48, 0x8b, 0x0c, 0x24)       // mov rcx, [rsp]
		a.emit(0x48, 0x8d, 0x74, 0xcc, 0x10) // lea rsi, [rsp + rcx*8 + 16]
		a.leaBss(0x3d, envTableOff)          // lea rdi, [rip + envTableOff]
		a.emit(0x31, 0xc9)                   // xor ecx, ecx (count)
		a.label("env_init_loop")
		a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0) // cmp rcx, 255
		a.jcc(0x8d, "env_init_done")
		a.emit(0x48, 0x8b, 0x04, 0xce) // mov rax, [rsi + rcx*8]
		a.emit(0x48, 0x89, 0x04, 0xcf) // mov [rdi + rcx*8], rax
		a.emit(0x48, 0x85, 0xc0)       // test rax, rax
		a.jcc(0x84, "env_init_done")
		a.emit(0x48, 0xff, 0xc1) // inc rcx
		a.jmp("env_init_loop")
		a.label("env_init_done")
		a.emit(0x48, 0xc7, 0x04, 0xcf, 0, 0, 0, 0) // mov qword [rdi + rcx*8], 0
		a.emit(0x48, 0x89, 0xc8)                   // mov rax, rcx
		a.movBssFromRax(envCountOff)
		a.leaBss(0x05, envTableOff) // lea rax, [rip + envTableOff]
		a.movBssFromRax(envpOff)
	}

	for _, instr := range mod.Instrs {
		switch instr.Op {
		case ir.OpPrint:
			textBytes := []byte(instr.Text)
			if len(textBytes) == 0 {
				continue
			}
			dataOff := a.addRodata(textBytes)
			// mov rax, 1 (sys_write)
			a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00)
			// mov rdi, 1 (stdout)
			a.emit(0x48, 0xc7, 0xc7, 0x01, 0x00, 0x00, 0x00)
			// lea rsi, [rip + disp32]
			a.leaRodata(0x35, dataOff)
			// mov rdx, len
			a.emit(0x48, 0xc7, 0xc2)
			a.emitU32(uint32(len(textBytes)))
			// syscall
			a.emit(0x0f, 0x05)

		case ir.OpRun:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "run ")
			emitDryPrintTarget(a, false, 0, instr.Text, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			cmdBytes := append([]byte(instr.Text), 0)
			cmdOff := a.addRodata(cmdBytes)
			// lea rax, [rip + cmdOff]
			a.leaRodata(0x05, cmdOff)
			a.call("fn_run_cmd")
			a.label(doneLbl)

		case ir.OpRunDynamic:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "run ")
			emitDryPrintTarget(a, true, cmdBufOff+instr.CmdBuf*256, "", true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			a.leaBss(0x05, cmdBufOff+instr.CmdBuf*256) // lea rax, [rip + cmdBuf]
			a.emit(0x80, 0x38, 0x00)                   // cmp byte [rax], 0
			a.emit(0x74, 0x05)                         // je +5 (skip 5-byte call)
			a.call("fn_run_cmd")
			a.label(doneLbl)

		case ir.OpTakeRun:
			a.leaBss(0x1d, cmdBufOff+instr.CmdBuf*256) // lea rbx, [rip + cmdBuf]
			a.emit(0x49, 0xc7, 0xc3, 0xff, 0, 0, 0)
			a.call("fn_read_line_into")

		case ir.OpGetArg:
			a.loadRax(instr.Left)
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			a.call("fn_get_arg")

		case ir.OpGetEnv:
			keyOff := a.addRodata(append([]byte(instr.Text), 0))
			a.leaRodata(0x05, keyOff)                  // lea rax, [rip + keyOff]
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			a.call("fn_get_env")

		case ir.OpSetEnv:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "set_env "+instr.Text+"=")
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			keyOff := a.addRodata(append([]byte(instr.Text), 0))
			a.leaRodata(0x05, keyOff) // lea rax, [rip + keyOff]
			if instr.PathIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + valBuf]
			} else {
				valOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x3d, valOff) // lea rdi, [rip + valOff]
			}
			a.leaBss(0x15, cmdBufOff+instr.ContentBuf*256) // lea rdx, [rip + entryBuf]
			a.call("fn_set_env")
			a.label(doneLbl)

		case ir.OpCapture:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "capture ")
			emitDryPrintTarget(a, instr.ContentIsVar, cmdBufOff+instr.ContentBuf*256, instr.Text, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.ContentIsVar {
				a.leaBss(0x05, cmdBufOff+instr.ContentBuf*256) // lea rax, [rip + cmdBuf]
			} else {
				cmdOff := a.addRodata(append([]byte(instr.Text), 0))
				a.leaRodata(0x05, cmdOff) // lea rax, [rip + cmdOff]
			}
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			a.call("fn_capture_cmd")
			a.label(doneLbl)

		case ir.OpCreateFile:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "create ")
			emitDryPrintTarget(a, false, 0, instr.Text, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			pBytes := append([]byte(instr.Text), 0)
			pOff := a.addRodata(pBytes)
			a.leaRodata(0x05, pOff) // lea rax, [rip + pOff]
			a.call("fn_create_file")
			a.label(doneLbl)

		case ir.OpCreateFileVar:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "create ")
			emitDryPrintTarget(a, true, cmdBufOff+instr.CmdBuf*256, "", true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			a.leaBss(0x05, cmdBufOff+instr.CmdBuf*256) // lea rax, [rip + buf]
			a.call("fn_create_file")
			a.label(doneLbl)

		case ir.OpMkdir:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "mkdir ")
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.PathIsVar {
				a.leaBss(0x05, cmdBufOff+instr.CmdBuf*256) // lea rax, [rip + buf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x05, pOff)
			}
			a.call("fn_mkdir")
			a.label(doneLbl)

		case ir.OpRmdir:
			verb := "rmdir "
			if instr.Append {
				verb = "rmdir -r "
			}
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, verb)
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.Append {
				if instr.PathIsVar {
					a.leaBss(0x05, cmdBufOff+instr.CmdBuf*256)
				} else {
					pOff := a.addRodata(append([]byte(instr.Path), 0))
					a.leaRodata(0x05, pOff)
				}
				a.call("fn_rmdir_rec")
			} else {
				if instr.PathIsVar {
					a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + pathBuf]
				} else {
					pOff := a.addRodata(append([]byte(instr.Path), 0))
					a.leaRodata(0x35, pOff)
				}
				a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
				a.emit(0x48, 0xc7, 0xc2, 0x00, 0x02, 0x00, 0x00) // mov rdx, 0x200 (AT_REMOVEDIR)
				a.emit(0x48, 0xc7, 0xc0, 0x07, 0x01, 0x00, 0x00) // mov rax, 263 (sys_unlinkat)
				a.emit(0x0f, 0x05)                               // syscall
			}
			a.label(doneLbl)

		case ir.OpChmod:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "chmod "+instr.Text+" --> ")
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.PathIsVar {
				a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + pathBuf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x35, pOff)
			}
			a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
			a.emit(0x48, 0xc7, 0xc2)                         // mov rdx, mode
			a.emitU32(uint32(instr.IntVal))
			a.emit(0x45, 0x31, 0xd2)                         // xor r10d, r10d (flags = 0)
			a.emit(0x48, 0xc7, 0xc0, 0x0c, 0x01, 0x00, 0x00) // mov rax, 268 (sys_fchmodat)
			a.emit(0x0f, 0x05)                               // syscall
			a.label(doneLbl)

		case ir.OpChown:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "chown "+instr.Text+" --> ")
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.Append {
				uid := uint32(instr.IntVal >> 32)
				gid := uint32(instr.IntVal & 0xffffffff)
				if instr.PathIsVar {
					a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + pathBuf]
				} else {
					pOff := a.addRodata(append([]byte(instr.Path), 0))
					a.leaRodata(0x35, pOff)
				}
				a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
				a.emit(0x48, 0xc7, 0xc2)                         // mov rdx, uid
				a.emitU32(uid)
				a.emit(0x49, 0xc7, 0xc2) // mov r10, gid
				a.emitU32(gid)
				a.emit(0x45, 0x31, 0xc0)                         // xor r8d, r8d (flags = 0)
				a.emit(0x48, 0xc7, 0xc0, 0x04, 0x01, 0x00, 0x00) // mov rax, 260 (sys_fchownat)
				a.emit(0x0f, 0x05)                               // syscall
			} else {
				ownerOff := a.addRodata(append([]byte(instr.Text), 0))
				a.leaRodata(0x05, ownerOff) // lea rax, [rip + ownerOff]
				if instr.PathIsVar {
					a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + pathBuf]
				} else {
					pOff := a.addRodata(append([]byte(instr.Path), 0))
					a.leaRodata(0x3d, pOff)
				}
				a.call("fn_chown_name")
			}
			a.label(doneLbl)

		case ir.OpReadFile:
			if instr.PathIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + pathBuf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x3d, pOff) // lea rdi, [rip + pOff]
			}
			a.leaBss(0x35, cmdBufOff+instr.Slot*256) // lea rsi, [rip + dstBuf]
			a.call("fn_read_file")

		case ir.OpWriteFile:
			verb := "write "
			if instr.Append {
				verb = "edit "
			}
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, verb)
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.PathIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + pathBuf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x3d, pOff) // lea rdi, [rip + pOff]
			}
			if instr.ContentIsVar {
				a.leaBss(0x35, cmdBufOff+instr.ContentBuf*256) // lea rsi, [rip + contentBuf]
				// Compute strlen(rsi) into rdx
				a.emit(0x48, 0x31, 0xd2) // xor rdx, rdx
				lenLoop := a.newInternalLabel("wflen")
				lenDone := a.newInternalLabel("wfdone")
				a.label(lenLoop)
				a.emit(0x80, 0x3c, 0x16, 0x00) // cmp byte [rsi + rdx], 0
				a.jcc(0x84, lenDone)
				a.emit(0x48, 0xff, 0xc2) // inc rdx
				a.jmp(lenLoop)
				a.label(lenDone)
			} else {
				cBytes := []byte(instr.Text)
				cOff := a.addRodata(cBytes)
				a.leaRodata(0x35, cOff) // lea rsi, [rip + cOff]
				a.emit(0x48, 0xc7, 0xc2)
				a.emitU32(uint32(len(cBytes))) // mov rdx, len
			}
			flags := uint32(0x241) // O_WRONLY | O_CREAT | O_TRUNC
			if instr.Append {
				flags = 0x441 // O_WRONLY | O_CREAT | O_APPEND
			}
			a.emit(0x49, 0xc7, 0xc0) // mov r8, flags
			a.emitU32(flags)
			a.call("fn_write_file")
			a.label(doneLbl)

		case ir.OpDeleteFile:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "delete ")
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.PathIsVar {
				a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + pathBuf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x35, pOff) // lea rsi, [rip + pOff]
			}
			a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
			a.emit(0x48, 0xc7, 0xc2, 0x00, 0x00, 0x00, 0x00) // mov rdx, 0
			a.emit(0x48, 0xc7, 0xc0, 0x07, 0x01, 0x00, 0x00) // mov rax, 263 (sys_unlinkat)
			a.emit(0x0f, 0x05)                               // syscall
			a.label(doneLbl)

		case ir.OpLink:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "link ")
			emitDryPrintTarget(a, instr.ContentIsVar, cmdBufOff+instr.ContentBuf*256, instr.Text, false)
			arrowOff := a.addRodata([]byte(" --> "))
			a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00) // mov rax, 1
			a.emit(0x48, 0xc7, 0xc7, 0x01, 0x00, 0x00, 0x00) // mov rdi, 1
			a.leaRodata(0x35, arrowOff)
			a.emit(0x48, 0xc7, 0xc2, 0x05, 0x00, 0x00, 0x00) // mov rdx, 5
			a.emit(0x0f, 0x05)                               // syscall
			emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, true)
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.ContentIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.ContentBuf*256) // lea rdi, [rip + srcBuf]
			} else {
				sOff := a.addRodata(append([]byte(instr.Text), 0))
				a.leaRodata(0x3d, sOff) // lea rdi, [rip + sOff]
			}
			if instr.PathIsVar {
				a.leaBss(0x15, cmdBufOff+instr.CmdBuf*256) // lea rdx, [rip + destBuf]
			} else {
				dOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x15, dOff) // lea rdx, [rip + dOff]
			}
			a.emit(0x48, 0xc7, 0xc6, 0x9c, 0xff, 0xff, 0xff) // mov rsi, -100 (AT_FDCWD)
			a.emit(0x48, 0xc7, 0xc0, 0x0a, 0x01, 0x00, 0x00) // mov rax, 266 (sys_symlinkat)
			a.emit(0x0f, 0x05)                               // syscall
			okLbl := a.newInternalLabel("link_ok")
			errBytes := []byte("link failed: destination exists or path invalid\n")
			errOff := a.addRodata(errBytes)
			a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
			a.jcc(0x89, okLbl)                               // jns okLbl
			a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00) // mov rax, 1 (sys_write)
			a.emit(0x48, 0xc7, 0xc7, 0x02, 0x00, 0x00, 0x00) // mov rdi, 2 (stderr)
			a.leaRodata(0x35, errOff)                        // lea rsi, [rip + errOff]
			a.emit(0x48, 0xc7, 0xc2)                         // mov rdx, len
			a.emitU32(uint32(len(errBytes)))
			a.emit(0x0f, 0x05)                               // syscall
			a.emit(0x48, 0xc7, 0xc0, 0x3c, 0x00, 0x00, 0x00) // mov rax, 60 (sys_exit)
			a.emit(0x48, 0xc7, 0xc7, 0x01, 0x00, 0x00, 0x00) // mov rdi, 1
			a.emit(0x0f, 0x05)                               // syscall
			a.label(okLbl)
			a.label(doneLbl)

		case ir.OpCopyFile:
			normalLbl, doneLbl := emitDryArrowOp(a, dryFlagOff, "copy ", cmdBufOff, instr)
			a.label(normalLbl)
			emitLoadSrcDest(a, cmdBufOff, instr)
			flags := uint32(0x241) // O_WRONLY | O_CREAT | O_TRUNC
			if instr.Append {
				flags = 0x441 // O_WRONLY | O_CREAT | O_APPEND
			}
			a.emit(0x49, 0xc7, 0xc0) // mov r8, flags
			a.emitU32(flags)
			a.call("fn_copy_file")
			a.label(doneLbl)

		case ir.OpMoveFile:
			normalLbl, doneLbl := emitDryArrowOp(a, dryFlagOff, "move ", cmdBufOff, instr)
			a.label(normalLbl)
			if instr.Append {
				emitLoadSrcDest(a, cmdBufOff, instr)
				a.emit(0x49, 0xc7, 0xc0)
				a.emitU32(0x441) // O_WRONLY | O_CREAT | O_APPEND
				a.call("fn_copy_file")
				emitUnlinkSrc(a, cmdBufOff, instr)
			} else {
				// Try sys_renameat(AT_FDCWD, src, AT_FDCWD, dst) (264 = 0x108)
				if instr.ContentIsVar {
					a.leaBss(0x35, cmdBufOff+instr.ContentBuf*256) // rsi = src
				} else {
					sOff := a.addRodata(append([]byte(instr.Text), 0))
					a.leaRodata(0x35, sOff)
				}
				if instr.PathIsVar {
					a.leaBss(0x05, cmdBufOff+instr.CmdBuf*256) // rax = dst
				} else {
					dOff := a.addRodata(append([]byte(instr.Path), 0))
					a.leaRodata(0x05, dOff)
				}
				a.emit(0x49, 0x89, 0xc2)                         // mov r10, rax (newname)
				a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
				a.emit(0x48, 0xc7, 0xc2, 0x9c, 0xff, 0xff, 0xff) // mov rdx, -100 (AT_FDCWD)
				a.emit(0x48, 0xc7, 0xc0, 0x08, 0x01, 0x00, 0x00) // mov rax, 264 (sys_renameat)
				a.emit(0x0f, 0x05)                               // syscall
				a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
				a.jcc(0x89, doneLbl)                             // jns doneLbl
				// Fallback (e.g. EXDEV across filesystems): copy + unlink
				emitLoadSrcDest(a, cmdBufOff, instr)
				a.emit(0x49, 0xc7, 0xc0)
				a.emitU32(0x241) // O_WRONLY | O_CREAT | O_TRUNC
				a.call("fn_copy_file")
				emitUnlinkSrc(a, cmdBufOff, instr)
			}
			a.label(doneLbl)

		case ir.OpStoreInt:
			// mov rax, imm64
			a.emit(0x48, 0xb8)
			a.emitU64(uint64(instr.IntVal))
			a.movBssFromRax(instr.Slot * 8)

		case ir.OpStoreFloat:
			roOff := a.addRodataU64(math.Float64bits(instr.FloatVal))
			a.movsdXmm0FromRodata(roOff)
			a.movsdBssFromXmm0(instr.Slot * 8)

		case ir.OpStoreString:
			s := instr.Text
			if len(s) > 255 {
				s = s[:255]
			}
			strBytes := append([]byte(s), 0)
			roOff := a.addRodata(strBytes)
			a.leaRodata(0x35, roOff)                   // lea rsi, [rip + roOff]
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + buf]
			a.emit(0x48, 0xc7, 0xc1)                   // mov rcx, len
			a.emitU32(uint32(len(strBytes)))
			a.emit(0xfc, 0xf3, 0xa4) // cld; rep movsb

		case ir.OpPrintString:
			a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + buf]
			if instr.Negated {
				a.call("fn_print_raw")
			} else {
				a.call("fn_print_string")
			}

		case ir.OpBufClear:
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			a.emit(0xc6, 0x07, 0x00)                   // mov byte [rdi], 0

		case ir.OpBufAppendLit:
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			litOff := a.addRodata(append([]byte(instr.Text), 0))
			a.leaRodata(0x35, litOff) // lea rsi, [rip + litOff]
			a.call("fn_buf_append_z")

		case ir.OpBufAppendStr:
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256)     // lea rdi, [rip + dstBuf]
			a.leaBss(0x35, cmdBufOff+instr.ContentBuf*256) // lea rsi, [rip + srcBuf]
			a.call("fn_buf_append_z")

		case ir.OpBufAppendInt:
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			a.movRaxFromBss(instr.Slot * 8)
			a.call("fn_buf_append_int")

		case ir.OpBufAppendFloat:
			a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + dstBuf]
			a.movsdXmm0FromBss(instr.Slot * 8)
			a.call("fn_buf_append_float")

		case ir.OpAssignInt:
			a.loadRax(instr.Left)
			switch instr.BinOp {
			case "+":
				a.loadRcx(instr.Right)
				a.emit(0x48, 0x01, 0xc8) // add rax, rcx
			case "-":
				a.loadRcx(instr.Right)
				a.emit(0x48, 0x29, 0xc8) // sub rax, rcx
			case "*":
				a.loadRcx(instr.Right)
				a.emit(0x48, 0x0f, 0xaf, 0xc1) // imul rax, rcx
			case "/":
				a.loadRcx(instr.Right)
				a.emit(0x48, 0x99)       // cqo
				a.emit(0x48, 0xf7, 0xf9) // idiv rcx
			case "%":
				a.loadRcx(instr.Right)
				a.emit(0x48, 0x99)       // cqo
				a.emit(0x48, 0xf7, 0xf9) // idiv rcx
				a.emit(0x48, 0x89, 0xd0) // mov rax, rdx
			}
			a.movBssFromRax(instr.Slot * 8)

		case ir.OpAssignFloat:
			a.loadXmm0(instr.Left)
			switch instr.BinOp {
			case "+":
				a.loadXmm1(instr.Right)
				a.emit(0xf2, 0x0f, 0x58, 0xc1) // addsd xmm0, xmm1
			case "-":
				a.loadXmm1(instr.Right)
				a.emit(0xf2, 0x0f, 0x5c, 0xc1) // subsd xmm0, xmm1
			case "*":
				a.loadXmm1(instr.Right)
				a.emit(0xf2, 0x0f, 0x59, 0xc1) // mulsd xmm0, xmm1
			case "/":
				a.loadXmm1(instr.Right)
				a.emit(0xf2, 0x0f, 0x5e, 0xc1) // divsd xmm0, xmm1
			}
			a.movsdBssFromXmm0(instr.Slot * 8)

		case ir.OpLabel:
			a.label(instr.Label)

		case ir.OpJump:
			a.jmp(instr.Label)

		case ir.OpJumpIf:
			a.loadRax(instr.Left)
			a.loadRcx(instr.Right)
			a.emit(0x48, 0x39, 0xc8) // cmp rax, rcx
			var cc byte
			switch instr.Cond {
			case "==":
				cc = 0x84
			case "!=":
				cc = 0x85
			case "<":
				cc = 0x8c
			case ">=":
				cc = 0x8d
			case "<=":
				cc = 0x8e
			case ">":
				cc = 0x8f
			default:
				return nil, 0, fmt.Errorf("unsupported condition %q", instr.Cond)
			}
			a.jcc(cc, instr.Label)

		case ir.OpJumpIfFloat:
			a.loadXmm0(instr.Left)
			a.loadXmm1(instr.Right)
			a.emit(0x66, 0x0f, 0x2e, 0xc1) // ucomisd xmm0, xmm1
			var cc byte
			switch instr.Cond {
			case "==":
				cc = 0x84 // je
			case "!=":
				cc = 0x85 // jne
			case "<":
				cc = 0x82 // jb
			case "<=":
				cc = 0x86 // jbe
			case ">":
				cc = 0x87 // ja
			case ">=":
				cc = 0x83 // jae
			default:
				return nil, 0, fmt.Errorf("unsupported float condition %q", instr.Cond)
			}
			a.jcc(cc, instr.Label)

		case ir.OpJumpIfExists:
			if instr.PathIsVar {
				a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + pathBuf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x35, pOff) // lea rsi, [rip + pOff]
			}
			a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
			a.emit(0x31, 0xd2)                               // xor edx, edx (F_OK = 0)
			a.emit(0x45, 0x31, 0xd2)                         // xor r10d, r10d (flags = 0)
			a.emit(0x48, 0xc7, 0xc0, 0x0d, 0x01, 0x00, 0x00) // mov rax, 269 (sys_faccessat)
			a.emit(0x0f, 0x05)                               // syscall
			a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
			if instr.Negated {
				a.jcc(0x85, instr.Label) // jne
			} else {
				a.jcc(0x84, instr.Label) // je
			}

		case ir.OpJumpIfContains:
			if instr.PathIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.CmdBuf*256) // lea rdi, [rip + pathBuf]
			} else {
				pOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x3d, pOff) // lea rdi, [rip + pOff]
			}
			if instr.ContentIsVar {
				a.leaBss(0x35, cmdBufOff+instr.ContentBuf*256) // lea rsi, [rip + needleBuf]
			} else {
				nOff := a.addRodata(append([]byte(instr.Text), 0))
				a.leaRodata(0x35, nOff) // lea rsi, [rip + nOff]
			}
			a.call("fn_file_contains")
			a.emit(0x48, 0x85, 0xc0) // test rax, rax
			if instr.Negated {
				a.jcc(0x84, instr.Label) // jz
			} else {
				a.jcc(0x85, instr.Label) // jnz
			}

		case ir.OpJumpIfCmd:
			if instr.ContentIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.ContentBuf*256) // lea rdi, [rip + cmdBuf]
			} else {
				cOff := a.addRodata(append([]byte(instr.Text), 0))
				a.leaRodata(0x3d, cOff) // lea rdi, [rip + cOff]
			}
			a.call("fn_has_cmd")
			a.emit(0x48, 0x85, 0xc0) // test rax, rax
			if instr.Negated {
				a.jcc(0x84, instr.Label) // jz
			} else {
				a.jcc(0x85, instr.Label) // jnz
			}

		case ir.OpJumpIfRoot:
			a.emit(0x48, 0xc7, 0xc0, 0x6b, 0x00, 0x00, 0x00) // mov rax, 107 (sys_geteuid)
			a.emit(0x0f, 0x05)                               // syscall
			a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
			if instr.Negated {
				a.jcc(0x85, instr.Label) // jne
			} else {
				a.jcc(0x84, instr.Label) // je
			}

		case ir.OpJumpIfStr:
			if instr.ContentIsVar {
				a.leaBss(0x3d, cmdBufOff+instr.ContentBuf*256) // lea rdi, [rip + leftBuf]
			} else {
				lOff := a.addRodata(append([]byte(instr.Text), 0))
				a.leaRodata(0x3d, lOff) // lea rdi, [rip + lOff]
			}
			if instr.PathIsVar {
				a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + rightBuf]
			} else {
				rOff := a.addRodata(append([]byte(instr.Path), 0))
				a.leaRodata(0x35, rOff) // lea rsi, [rip + rOff]
			}
			a.call("fn_str_eq")
			a.emit(0x48, 0x85, 0xc0) // test rax, rax
			if instr.Negated {
				a.jcc(0x84, instr.Label) // jz (not equal)
			} else {
				a.jcc(0x85, instr.Label) // jnz (equal)
			}

		case ir.OpPrintInt:
			a.movRaxFromBss(instr.Slot * 8)
			if instr.Negated {
				a.call("fn_print_int_raw")
			} else {
				a.call("fn_print_int")
			}

		case ir.OpPrintFloat:
			a.movsdXmm0FromBss(instr.Slot * 8)
			if instr.Negated {
				a.call("fn_print_float_raw")
			} else {
				a.call("fn_print_float")
			}

		case ir.OpTakeInt:
			a.call("fn_take_int")
			a.movBssFromRax(instr.Slot * 8)

		case ir.OpTakeFloat:
			a.call("fn_take_float")
			a.movsdBssFromXmm0(instr.Slot * 8)

		case ir.OpSleep:
			normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, "sleep ")
			if instr.Left.IsVar {
				a.movRaxFromBss(instr.Left.Slot * 8)
				a.call("fn_print_int")
			} else {
				secBytes := []byte(fmt.Sprintf("%d\n", instr.Left.Imm))
				secOff := a.addRodata(secBytes)
				a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0) // mov rax, 1
				a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0) // mov rdi, 1
				a.leaRodata(0x35, secOff)
				a.emit(0x48, 0xc7, 0xc2)
				a.emitU32(uint32(len(secBytes)))
				a.emit(0x0f, 0x05)
			}
			a.jmp(doneLbl)
			a.label(normalLbl)
			if instr.Left.IsVar {
				a.movRaxFromBss(instr.Left.Slot * 8)
			} else {
				a.emit(0x48, 0xb8)
				a.emitU32(uint32(uint64(instr.Left.Imm)))
				a.emitU32(uint32(uint64(instr.Left.Imm) >> 32))
			}
			a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
			a.jcc(0x8e, doneLbl)                             // jle doneLbl
			a.emit(0x31, 0xc9)                               // xor ecx, ecx
			a.emit(0x51)                                     // push rcx (tv_nsec = 0)
			a.emit(0x50)                                     // push rax (tv_sec)
			a.emit(0x48, 0x89, 0xe7)                         // mov rdi, rsp
			a.emit(0x31, 0xf6)                               // xor esi, esi
			a.emit(0x48, 0xc7, 0xc0, 0x23, 0x00, 0x00, 0x00) // mov rax, 35 (sys_nanosleep)
			a.emit(0x0f, 0x05)
			a.emit(0x48, 0x83, 0xc4, 0x10) // add rsp, 16
			a.label(doneLbl)

		case ir.OpExit:
			// mov rax, 60 (sys_exit)
			a.emit(0x48, 0xc7, 0xc0, 0x3c, 0x00, 0x00, 0x00)
			// mov rdi, code
			a.emit(0x48, 0xc7, 0xc7)
			a.emitU32(uint32(int32(instr.Code)))
			// syscall
			a.emit(0x0f, 0x05)

		case ir.OpExitVar:
			a.movRaxFromBss(instr.Slot * 8)
			a.emit(0x48, 0x89, 0xc7)                         // mov rdi, rax
			a.emit(0x48, 0xc7, 0xc0, 0x3c, 0x00, 0x00, 0x00) // mov rax, 60 (sys_exit)
			a.emit(0x0f, 0x05)                               // syscall

		default:
			return nil, 0, fmt.Errorf("unsupported IR opcode %d", instr.Op)
		}
	}

	if needPrintInt {
		emitPrintIntHelper(a, outBufOff)
	}
	if needPrintFloat {
		emitPrintFloatHelper(a, outBufOff)
	}
	if needPrintString {
		emitPrintStringHelper(a)
	}
	if needPrintRaw {
		emitPrintRawHelper(a)
	}
	if needStrEq {
		emitStrEqHelper(a)
	}
	if needBufInterp {
		emitBufAppendHelpers(a)
	}
	if needTakeInt || needTakeFloat || needTakeRun {
		emitReadLineHelper(a, inBufOff)
	}
	if needCreateFile {
		emitCreateFileHelper(a, pathBufOff)
	}
	if needMkdir {
		emitMkdirHelper(a, pathBufOff)
	}
	if needRmdirRec {
		emitRmdirRecHelper(a, envpOff, runArgvOff, wstatusOff)
	}
	if needChownName {
		emitChownNameHelper(a, envpOff, runArgvOff, wstatusOff)
	}
	if needWriteFile {
		emitWriteFileHelper(a)
	}
	if needReadFile {
		emitReadFileHelper(a)
	}
	if needFileContains {
		emitFileContainsHelper(a)
	}
	if needCopyFile {
		emitCopyFileHelper(a, pathBufOff)
	}
	if needTakeInt {
		emitTakeIntHelper(a, inBufOff)
	}
	if needTakeFloat {
		emitTakeFloatHelper(a, inBufOff)
	}
	if needRun {
		emitRunCmdHelper(a, envpOff, runArgvOff, wstatusOff)
	}
	if needCapture {
		emitCaptureCmdHelper(a, envpOff, runArgvOff, wstatusOff)
	}
	if needGetArg {
		emitGetArgHelper(a, argvBaseOff)
	}
	if needGetEnv {
		emitGetEnvHelper(a, envpOff)
	}
	if needSetEnv {
		emitSetEnvHelper(a, envpOff)
	}
	if needHasCmd {
		emitHasCmdHelper(a, envpOff)
	}

	codeLen := len(a.code)
	rodataLen := len(a.rodata)

	for _, p := range a.ripPatches {
		target := codeLen + p.offset
		if p.targetKind == 1 {
			target = codeLen + rodataLen + p.offset
		}
		disp := int32(target - p.instrEnd)
		binary.LittleEndian.PutUint32(a.code[p.dispOffset:p.dispOffset+4], uint32(disp))
	}

	for _, p := range a.relPatches {
		target, ok := a.labels[p.label]
		if !ok {
			return nil, 0, fmt.Errorf("undefined internal label %q", p.label)
		}
		disp := int32(target - p.instrEnd)
		binary.LittleEndian.PutUint32(a.code[p.dispOffset:p.dispOffset+4], uint32(disp))
	}

	out := make([]byte, 0, codeLen+rodataLen)
	out = append(out, a.code...)
	out = append(out, a.rodata...)
	return out, bssSize, nil
}

// emitPrintIntHelper emits fn_print_int (prints rax + '\n') and fn_print_int_raw (prints rax without '\n').
func (a *asm) newInternalLabel(prefix string) string {
	return fmt.Sprintf("_%s_%d", prefix, len(a.code)+len(a.labels))
}
