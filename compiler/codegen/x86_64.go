package codegen

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/TattvaOrg/Rook/compiler/ir"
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
	cmdBufOff := runArgvOff + 32
	numCmdBufs := mod.NumCmdBufs
	if numCmdBufs < 1 {
		numCmdBufs = 1
	}
	pathBufOff := cmdBufOff + numCmdBufs*256
	wstatusOff := pathBufOff + 256
	dryFlagOff := wstatusOff + 8
	bssSize := uint64(dryFlagOff + 8)

	var needPrintInt, needPrintFloat, needPrintString, needPrintRaw, needTakeInt, needTakeFloat, needRun, needTakeRun, needCapture, needCreateFile, needWriteFile, needCopyFile bool
	for _, instr := range mod.Instrs {
		switch instr.Op {
		case ir.OpPrintInt:
			needPrintInt = true
		case ir.OpPrintFloat:
			needPrintFloat = true
			needPrintInt = true
		case ir.OpPrintString:
			needPrintString = true
		case ir.OpTakeInt:
			needTakeInt = true
		case ir.OpTakeFloat:
			needTakeFloat = true
		case ir.OpRun, ir.OpRunDynamic:
			needRun = true
			needPrintString = true
		case ir.OpTakeRun:
			needTakeRun = true
		case ir.OpCapture:
			needRun = true
			needCapture = true
			needPrintString = true
		case ir.OpCreateFile, ir.OpCreateFileVar:
			needCreateFile = true
			needPrintString = true
		case ir.OpWriteFile:
			needWriteFile = true
			needPrintString = true
		case ir.OpDeleteFile:
			needPrintString = true
		case ir.OpLink:
			needPrintString = true
			needPrintRaw = true
		case ir.OpCopyFile, ir.OpMoveFile:
			needCopyFile = true
			needPrintString = true
			needPrintRaw = true
		}
	}

	if mod.DryRun {
		a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00) // mov rax, 1
		a.movBssFromRax(dryFlagOff)
	} else {
		// Scan argv[1..argc-1] for "--dry"
		a.emit(0x48, 0x8b, 0x0c, 0x24)          // mov rcx, [rsp] (argc)
		a.emit(0x48, 0x83, 0xf9, 0x02)          // cmp rcx, 2
		a.jcc(0x8c, "dry_scan_done")            // jl dry_scan_done
		a.emit(0x48, 0xc7, 0xc3, 0x01, 0, 0, 0) // mov rbx, 1
		a.label("dry_scan_loop")
		a.emit(0x48, 0x39, 0xcb)                   // cmp rbx, rcx
		a.jcc(0x8d, "dry_scan_done")               // jge dry_scan_done
		a.emit(0x48, 0x8b, 0x74, 0xdc, 0x08)       // mov rsi, [rsp + rbx*8 + 8]
		a.emit(0x81, 0x3e, 0x2d, 0x2d, 0x64, 0x72) // cmp dword [rsi], "--dr"
		a.jcc(0x85, "dry_scan_next")               // jne dry_scan_next
		a.emit(0x66, 0x81, 0x7e, 0x04, 0x79, 0x00) // cmp word [rsi + 4], "y\0"
		a.jcc(0x85, "dry_scan_next")               // jne dry_scan_next
		a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)    // mov rax, 1
		a.movBssFromRax(dryFlagOff)
		a.jmp("dry_scan_done")
		a.label("dry_scan_next")
		a.emit(0x48, 0xff, 0xc3) // inc rbx
		a.jmp("dry_scan_loop")
		a.label("dry_scan_done")
	}

	if needRun {
		// Save envp pointer from Linux _start stack: envp = rsp + argc*8 + 16
		// mov rcx, [rsp] -> 48 8b 0c 24
		a.emit(0x48, 0x8b, 0x0c, 0x24)
		// lea rax, [rsp + rcx*8 + 16] -> 48 8d 44 cc 10
		a.emit(0x48, 0x8d, 0x44, 0xcc, 0x10)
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
			a.call("fn_print_string")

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

		case ir.OpJumpIfRoot:
			a.emit(0x48, 0xc7, 0xc0, 0x6b, 0x00, 0x00, 0x00) // mov rax, 107 (sys_geteuid)
			a.emit(0x0f, 0x05)                               // syscall
			a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
			if instr.Negated {
				a.jcc(0x85, instr.Label) // jne
			} else {
				a.jcc(0x84, instr.Label) // je
			}

		case ir.OpPrintInt:
			a.movRaxFromBss(instr.Slot * 8)
			a.call("fn_print_int")

		case ir.OpPrintFloat:
			a.movsdXmm0FromBss(instr.Slot * 8)
			a.call("fn_print_float")

		case ir.OpTakeInt:
			a.call("fn_take_int")
			a.movBssFromRax(instr.Slot * 8)

		case ir.OpTakeFloat:
			a.call("fn_take_float")
			a.movsdBssFromXmm0(instr.Slot * 8)

		case ir.OpExit:
			// mov rax, 60 (sys_exit)
			a.emit(0x48, 0xc7, 0xc0, 0x3c, 0x00, 0x00, 0x00)
			// mov rdi, code
			a.emit(0x48, 0xc7, 0xc7)
			a.emitU32(uint32(int32(instr.Code)))
			// syscall
			a.emit(0x0f, 0x05)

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
	if needTakeInt || needTakeFloat || needTakeRun {
		emitReadLineHelper(a, inBufOff)
	}
	if needCreateFile {
		emitCreateFileHelper(a, pathBufOff)
	}
	if needWriteFile {
		emitWriteFileHelper(a)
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
func emitPrintIntHelper(a *asm, outBufOff int) {
	// fn_print_int: sets r8 = 1 (append '\n'), falls through to print_int_common
	a.label("fn_print_int")
	// mov r8d, 1 -> 41 b8 01 00 00 00
	a.emit(0x41, 0xb8, 0x01, 0x00, 0x00, 0x00)
	a.jmp("print_int_common")

	a.label("fn_print_int_raw")
	// xor r8d, r8d -> 45 31 c0
	a.emit(0x45, 0x31, 0xc0)

	a.label("print_int_common")
	// lea rdi, [rip + outBuf + 63]
	a.leaBss(0x3d, outBufOff+63)
	// mov rsi, rdi (end pointer) -> 48 89 fe
	a.emit(0x48, 0x89, 0xfe)
	// test r8d, r8d -> 45 85 c0
	a.emit(0x45, 0x85, 0xc0)
	a.jcc(0x84, "pi_no_nl")
	// dec rsi -> 48 ff ce
	a.emit(0x48, 0xff, 0xce)
	// mov byte [rsi], '\n' -> c6 06 0a
	a.emit(0xc6, 0x06, 0x0a)
	a.label("pi_no_nl")

	// xor r9d, r9d (neg flag = 0) -> 45 31 c9
	a.emit(0x45, 0x31, 0xc9)
	// test rax, rax -> 48 85 c0
	a.emit(0x48, 0x85, 0xc0)
	a.jcc(0x8d, "pi_nonneg")
	// mov r9d, 1 -> 41 b9 01 00 00 00
	a.emit(0x41, 0xb9, 0x01, 0x00, 0x00, 0x00)
	// neg rax -> 48 f7 d8
	a.emit(0x48, 0xf7, 0xd8)
	a.label("pi_nonneg")

	// mov rcx, 10 -> 48 c7 c1 0a 00 00 00
	a.emit(0x48, 0xc7, 0xc1, 0x0a, 0x00, 0x00, 0x00)
	a.label("pi_digit_loop")
	// xor rdx, rdx -> 48 31 d2
	a.emit(0x48, 0x31, 0xd2)
	// div rcx -> 48 f7 f1
	a.emit(0x48, 0xf7, 0xf1)
	// add dl, '0' -> 80 c2 30
	a.emit(0x80, 0xc2, 0x30)
	// dec rsi -> 48 ff ce
	a.emit(0x48, 0xff, 0xce)
	// mov [rsi], dl -> 88 16
	a.emit(0x88, 0x16)
	// test rax, rax -> 48 85 c0
	a.emit(0x48, 0x85, 0xc0)
	a.jcc(0x85, "pi_digit_loop")

	// test r9d, r9d -> 45 85 c9
	a.emit(0x45, 0x85, 0xc9)
	a.jcc(0x84, "pi_write")
	// dec rsi -> 48 ff ce
	a.emit(0x48, 0xff, 0xce)
	// mov byte [rsi], '-' -> c6 06 2d
	a.emit(0xc6, 0x06, 0x2d)

	a.label("pi_write")
	// rdx = rdi - rsi
	// mov rdx, rdi -> 48 89 fa
	a.emit(0x48, 0x89, 0xfa)
	// sub rdx, rsi -> 48 29 f2
	a.emit(0x48, 0x29, 0xf2)
	// mov rax, 1
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00)
	// mov rdi, 1
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0x00, 0x00, 0x00)
	// syscall
	a.emit(0x0f, 0x05)
	// ret
	a.emit(0xc3)
}

func emitPrintFloatHelper(a *asm, outBufOff int) {
	zeroOff := a.addRodataU64(0)
	signMaskOff := a.addRodataU64(0x8000000000000000)
	millionOff := a.addRodataU64(math.Float64bits(1000000.0))
	halfOff := a.addRodataU64(math.Float64bits(0.5))
	minusCharOff := a.addRodata([]byte{'-'})
	dotCharOff := a.addRodata([]byte{'.'})

	a.label("fn_print_float")
	// Compare xmm0 with 0.0: ucomisd xmm0, [rip + zeroOff] -> 66 0f 2e 05 <disp32>
	a.emit(0x66, 0x0f, 0x2e, 0x05)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     zeroOff,
	})
	a.jcc(0x83, "pf_nonneg") // jae pf_nonneg

	// Negate xmm0: xorpd xmm0, [rip + signMaskOff] -> 66 0f 57 05 <disp32>
	// Save xmm0 on stack around sys_write: sub rsp, 16; movsd [rsp], xmm0
	a.emit(0x48, 0x83, 0xec, 0x10)          // sub rsp, 16
	a.emit(0xf2, 0x0f, 0x11, 0x04, 0x24)    // movsd [rsp], xmm0
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0) // mov rax, 1
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0) // mov rdi, 1
	a.leaRodata(0x35, minusCharOff)         // lea rsi, '-'
	a.emit(0x48, 0xc7, 0xc2, 0x01, 0, 0, 0) // mov rdx, 1
	a.emit(0x0f, 0x05)                      // syscall
	a.emit(0xf2, 0x0f, 0x10, 0x04, 0x24)    // movsd xmm0, [rsp]
	a.emit(0x48, 0x83, 0xc4, 0x10)          // add rsp, 16
	a.emit(0x66, 0x0f, 0x57, 0x05)          // xorpd xmm0, [rip + signMaskOff]
	dispOff2 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff2,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     signMaskOff,
	})

	a.label("pf_nonneg")
	// cvttsd2si rax, xmm0 -> f2 48 0f 2c c0
	a.emit(0xf2, 0x48, 0x0f, 0x2c, 0xc0)
	// cvtsi2sd xmm1, rax -> f2 48 0f 2a c8
	a.emit(0xf2, 0x48, 0x0f, 0x2a, 0xc8)
	// subsd xmm0, xmm1 -> f2 0f 5c c1
	a.emit(0xf2, 0x0f, 0x5c, 0xc1)
	// mulsd xmm0, [millionOff] -> f2 0f 59 05 <disp32>
	a.emit(0xf2, 0x0f, 0x59, 0x05)
	dispOff3 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff3,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     millionOff,
	})
	// addsd xmm0, [halfOff] -> f2 0f 58 05 <disp32>
	a.emit(0xf2, 0x0f, 0x58, 0x05)
	dispOff4 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff4,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     halfOff,
	})
	// cvttsd2si rbx, xmm0 -> f2 48 0f 2c d8
	a.emit(0xf2, 0x48, 0x0f, 0x2c, 0xd8)
	// If rbx >= 1000000, carry into integer part
	// cmp rbx, 1000000 -> 48 81 fb 40 42 0f 00
	a.emit(0x48, 0x81, 0xfb, 0x40, 0x42, 0x0f, 0x00)
	a.jcc(0x8c, "pf_no_carry") // jl
	// sub rbx, 1000000 -> 48 81 eb 40 42 0f 00
	a.emit(0x48, 0x81, 0xeb, 0x40, 0x42, 0x0f, 0x00)
	// inc rax -> 48 ff c0
	a.emit(0x48, 0xff, 0xc0)
	a.label("pf_no_carry")

	// Save rbx (frac) on stack, print integer part rax
	a.emit(0x53) // push rbx
	a.call("fn_print_int_raw")

	// Print '.'
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.leaRodata(0x35, dotCharOff)
	a.emit(0x48, 0xc7, 0xc2, 0x01, 0, 0, 0)
	a.emit(0x0f, 0x05)

	// Pop frac into rax
	a.emit(0x58) // pop rax
	// Format 6 digits into outBuf[0..5]
	// lea rdi, [rip + outBuf + 5]
	a.leaBss(0x3d, outBufOff+5)
	// mov rcx, 10
	a.emit(0x48, 0xc7, 0xc1, 0x0a, 0x00, 0x00, 0x00)
	// mov r8, 6 (counter) -> 49 c7 c0 06 00 00 00
	a.emit(0x49, 0xc7, 0xc0, 0x06, 0x00, 0x00, 0x00)
	a.label("pf_frac_loop")
	a.emit(0x48, 0x31, 0xd2) // xor rdx, rdx
	a.emit(0x48, 0xf7, 0xf1) // div rcx
	a.emit(0x80, 0xc2, 0x30) // add dl, '0'
	a.emit(0x88, 0x17)       // mov [rdi], dl
	a.emit(0x48, 0xff, 0xcf) // dec rdi
	a.emit(0x49, 0xff, 0xc8) // dec r8
	a.jcc(0x85, "pf_frac_loop")

	// Trim trailing '0's from len=6 down to min 1
	// lea rsi, [rip + outBuf]
	a.leaBss(0x35, outBufOff)
	// mov rdx, 6
	a.emit(0x48, 0xc7, 0xc2, 0x06, 0x00, 0x00, 0x00)
	a.label("pf_trim_loop")
	// cmp rdx, 1 -> 48 83 fa 01
	a.emit(0x48, 0x83, 0xfa, 0x01)
	a.jcc(0x8e, "pf_trim_done") // jle
	// cmp byte [rsi + rdx - 1], '0' -> 80 7c 16 ff 30
	a.emit(0x80, 0x7c, 0x16, 0xff, 0x30)
	a.jcc(0x85, "pf_trim_done") // jne
	a.emit(0x48, 0xff, 0xca)    // dec rdx
	a.jmp("pf_trim_loop")

	a.label("pf_trim_done")
	// Append '\n' at [rsi + rdx] -> c6 04 16 0a
	a.emit(0xc6, 0x04, 0x16, 0x0a)
	// inc rdx -> 48 ff c2
	a.emit(0x48, 0xff, 0xc2)
	// sys_write(1, rsi, rdx)
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0xc3)
}

func emitReadLineHelper(a *asm, inBufOff int) {
	a.label("fn_read_line")
	a.leaBss(0x1d, inBufOff)                // lea rbx, [rip + inBuf]
	a.emit(0x49, 0xc7, 0xc3, 0x7f, 0, 0, 0) // mov r11, 127
	a.call("fn_read_line_into")
	a.leaBss(0x35, inBufOff) // lea rsi, [rip + inBuf]
	a.emit(0xc3)

	// fn_read_line_into: reads 1 byte at a time into [rbx] up to r11 bytes until '\n' or EOF.
	a.label("fn_read_line_into")
	a.label("rl_loop")
	a.emit(0x4d, 0x85, 0xdb)                // test r11, r11
	a.jcc(0x84, "rl_done")                  // jz rl_done
	a.emit(0x48, 0xc7, 0xc0, 0x00, 0, 0, 0) // mov rax, 0 (sys_read)
	a.emit(0x48, 0xc7, 0xc7, 0x00, 0, 0, 0) // mov rdi, 0 (stdin)
	a.emit(0x48, 0x89, 0xde)                // mov rsi, rbx
	a.emit(0x48, 0xc7, 0xc2, 0x01, 0, 0, 0) // mov rdx, 1
	a.emit(0x0f, 0x05)                      // syscall
	a.emit(0x48, 0x83, 0xf8, 0x01)          // cmp rax, 1
	a.jcc(0x8c, "rl_done")                  // jl rl_done (EOF or error)
	a.emit(0x80, 0x3b, 0x0a)                // cmp byte [rbx], '\n'
	a.jcc(0x84, "rl_done")                  // je rl_done
	a.emit(0x48, 0xff, 0xc3)                // inc rbx
	a.emit(0x49, 0xff, 0xcb)                // dec r11
	a.jmp("rl_loop")
	a.label("rl_done")
	a.emit(0xc6, 0x03, 0x00) // mov byte [rbx], 0
	a.emit(0xc3)
}

func emitTakeIntHelper(a *asm, inBufOff int) {
	a.label("fn_take_int")
	a.call("fn_read_line")
	// rsi points to inBuf
	// skip spaces/tabs
	a.label("ti_skip_ws")
	a.emit(0x0f, 0xb6, 0x0e) // movzx ecx, byte [rsi]
	a.emit(0x83, 0xf9, 0x20) // cmp ecx, ' '
	a.jcc(0x84, "ti_next_ws")
	a.emit(0x83, 0xf9, 0x09) // cmp ecx, '\t'
	a.jcc(0x85, "ti_sign")
	a.label("ti_next_ws")
	a.emit(0x48, 0xff, 0xc6) // inc rsi
	a.jmp("ti_skip_ws")

	a.label("ti_sign")
	// xor r8d, r8d (neg = 0)
	a.emit(0x45, 0x31, 0xc0)
	a.emit(0x83, 0xf9, 0x2d) // cmp ecx, '-'
	a.jcc(0x85, "ti_check_plus")
	a.emit(0x41, 0xb8, 0x01, 0, 0, 0) // mov r8d, 1
	a.emit(0x48, 0xff, 0xc6)          // inc rsi
	a.jmp("ti_digits_init")
	a.label("ti_check_plus")
	a.emit(0x83, 0xf9, 0x2b) // cmp ecx, '+'
	a.jcc(0x85, "ti_digits_init")
	a.emit(0x48, 0xff, 0xc6) // inc rsi

	a.label("ti_digits_init")
	a.emit(0x48, 0x31, 0xc0) // xor rax, rax
	a.label("ti_digit_loop")
	a.emit(0x0f, 0xb6, 0x0e)       // movzx ecx, byte [rsi]
	a.emit(0x83, 0xe9, 0x30)       // sub ecx, '0'
	a.emit(0x83, 0xf9, 0x09)       // cmp ecx, 9
	a.jcc(0x87, "ti_done")         // ja
	a.emit(0x48, 0x6b, 0xc0, 0x0a) // imul rax, rax, 10
	a.emit(0x48, 0x01, 0xc8)       // add rax, rcx
	a.emit(0x48, 0xff, 0xc6)       // inc rsi
	a.jmp("ti_digit_loop")

	a.label("ti_done")
	a.emit(0x45, 0x85, 0xc0) // test r8d, r8d
	a.jcc(0x84, "ti_ret")
	a.emit(0x48, 0xf7, 0xd8) // neg rax
	a.label("ti_ret")
	a.emit(0xc3)
}

func emitTakeFloatHelper(a *asm, inBufOff int) {
	signMaskOff := a.addRodataU64(0x8000000000000000)

	a.label("fn_take_float")
	a.call("fn_read_line")
	// skip spaces/tabs
	a.label("tf_skip_ws")
	a.emit(0x0f, 0xb6, 0x0e)
	a.emit(0x83, 0xf9, 0x20)
	a.jcc(0x84, "tf_next_ws")
	a.emit(0x83, 0xf9, 0x09)
	a.jcc(0x85, "tf_sign")
	a.label("tf_next_ws")
	a.emit(0x48, 0xff, 0xc6)
	a.jmp("tf_skip_ws")

	a.label("tf_sign")
	a.emit(0x45, 0x31, 0xc0) // xor r8d, r8d (neg = 0)
	a.emit(0x83, 0xf9, 0x2d) // '-'
	a.jcc(0x85, "tf_check_plus")
	a.emit(0x41, 0xb8, 0x01, 0, 0, 0)
	a.emit(0x48, 0xff, 0xc6)
	a.jmp("tf_int_init")
	a.label("tf_check_plus")
	a.emit(0x83, 0xf9, 0x2b) // '+'
	a.jcc(0x85, "tf_int_init")
	a.emit(0x48, 0xff, 0xc6)

	a.label("tf_int_init")
	a.emit(0x48, 0x31, 0xc0) // xor rax, rax (int part)
	a.label("tf_int_loop")
	a.emit(0x0f, 0xb6, 0x0e)
	a.emit(0x83, 0xe9, 0x30)
	a.emit(0x83, 0xf9, 0x09)
	a.jcc(0x87, "tf_check_dot")
	a.emit(0x48, 0x6b, 0xc0, 0x0a)
	a.emit(0x48, 0x01, 0xc8)
	a.emit(0x48, 0xff, 0xc6)
	a.jmp("tf_int_loop")

	a.label("tf_check_dot")
	// r9 = frac (0), r10 = div (1)
	a.emit(0x45, 0x31, 0xc9)                   // xor r9d, r9d
	a.emit(0x41, 0xba, 0x01, 0x00, 0x00, 0x00) // mov r10d, 1
	a.emit(0x80, 0x3e, 0x2e)                   // cmp byte [rsi], '.'
	a.jcc(0x85, "tf_combine")
	a.emit(0x48, 0xff, 0xc6) // inc rsi

	a.label("tf_frac_loop")
	a.emit(0x0f, 0xb6, 0x0e)
	a.emit(0x83, 0xe9, 0x30)
	a.emit(0x83, 0xf9, 0x09)
	a.jcc(0x87, "tf_combine")
	a.emit(0x4d, 0x6b, 0xc9, 0x0a) // imul r9, r9, 10
	a.emit(0x49, 0x01, 0xc9)       // add r9, rcx
	a.emit(0x4d, 0x6b, 0xd2, 0x0a) // imul r10, r10, 10
	a.emit(0x48, 0xff, 0xc6)       // inc rsi
	a.jmp("tf_frac_loop")

	a.label("tf_combine")
	// xmm0 = float64(rax)
	a.emit(0xf2, 0x48, 0x0f, 0x2a, 0xc0) // cvtsi2sd xmm0, rax
	// xmm1 = float64(r9)
	a.emit(0xf2, 0x49, 0x0f, 0x2a, 0xc9) // cvtsi2sd xmm1, r9
	// xmm2 = float64(r10)
	a.emit(0xf2, 0x49, 0x0f, 0x2a, 0xd2) // cvtsi2sd xmm2, r10
	// divsd xmm1, xmm2 -> f2 0f 5e ca
	a.emit(0xf2, 0x0f, 0x5e, 0xca)
	// addsd xmm0, xmm1 -> f2 0f 58 c1
	a.emit(0xf2, 0x0f, 0x58, 0xc1)

	a.emit(0x45, 0x85, 0xc0) // test r8d, r8d
	a.jcc(0x84, "tf_ret")
	a.emit(0x66, 0x0f, 0x57, 0x05) // xorpd xmm0, [rip + signMaskOff]
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 0,
		offset:     signMaskOff,
	})
	a.label("tf_ret")
	a.emit(0xc3)
}

func emitRunCmdHelper(a *asm, envpOff int, runArgvOff int, wstatusOff int) {
	shOff := a.addRodata([]byte("/bin/sh\x00"))
	dashCOff := a.addRodata([]byte("-c\x00"))

	a.label("fn_run_cmd")
	// Build argv = {"/bin/sh", "-c", cmd, NULL} in .bss
	a.leaBss(0x1d, runArgvOff)                 // lea rbx, [rip + runArgvOff]
	a.leaRodata(0x0d, shOff)                   // lea rcx, [rip + shOff]
	a.emit(0x48, 0x89, 0x0b)                   // mov [rbx], rcx
	a.leaRodata(0x0d, dashCOff)                // lea rcx, [rip + dashCOff]
	a.emit(0x48, 0x89, 0x4b, 0x08)             // mov [rbx + 8], rcx
	a.emit(0x48, 0x89, 0x43, 0x10)             // mov [rbx + 16], rax
	a.emit(0x48, 0xc7, 0x43, 0x18, 0, 0, 0, 0) // mov qword [rbx + 24], 0

	// sys_fork (57)
	a.emit(0x48, 0xc7, 0xc0, 0x39, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0x48, 0x85, 0xc0) // test rax, rax
	a.jcc(0x84, "rc_child")  // jz rc_child
	a.jcc(0x8c, "rc_done")   // jl rc_done

	// Parent: sys_wait4(pid, &wstatus, 0, NULL) (61)
	a.emit(0x48, 0x89, 0xc7)                // mov rdi, rax
	a.leaBss(0x35, wstatusOff)              // lea rsi, [rip + wstatusOff]
	a.emit(0x31, 0xd2)                      // xor edx, edx
	a.emit(0x45, 0x31, 0xd2)                // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x3d, 0, 0, 0) // mov rax, 61
	a.emit(0x0f, 0x05)                      // syscall
	// Extract exit code: (wstatus >> 8) & 0xff -> slot[0] (status)
	a.leaBss(0x35, wstatusOff)           // lea rsi, [rip + wstatusOff]
	a.emit(0x8b, 0x06)                   // mov eax, [rsi]
	a.emit(0xc1, 0xe8, 0x08)             // shr eax, 8
	a.emit(0x25, 0xff, 0x00, 0x00, 0x00) // and eax, 0xff
	a.movBssFromRax(0)                   // store into slot[0] (status)
	a.emit(0xc3)                         // ret

	a.label("rc_child")
	a.leaRodata(0x3d, shOff)   // lea rdi, [rip + shOff]
	a.leaBss(0x35, runArgvOff) // lea rsi, [rip + runArgvOff]
	// mov rdx, [rip + envpOff] -> 48 8b 15 <disp32>
	a.emit(0x48, 0x8b, 0x15)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     envpOff,
	})
	a.emit(0x48, 0xc7, 0xc0, 0x3b, 0, 0, 0) // mov rax, 59 (sys_execve)
	a.emit(0x0f, 0x05)                      // syscall
	// If execve fails, exit(127)
	a.emit(0x48, 0xc7, 0xc0, 0x3c, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x7f, 0, 0, 0)
	a.emit(0x0f, 0x05)

	a.label("rc_done")
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00) // mov rax, 1
	a.movBssFromRax(0)
	a.emit(0xc3)
}

func emitPrintStringHelper(a *asm) {
	nlOff := a.addRodata([]byte{'\n'})

	a.label("fn_print_string")
	// rsi = null-terminated string ptr
	a.emit(0x48, 0x31, 0xd2) // xor rdx, rdx
	a.label("ps_len_loop")
	a.emit(0x80, 0x3c, 0x16, 0x00) // cmp byte [rsi + rdx], 0
	a.jcc(0x84, "ps_write")        // je ps_write
	a.emit(0x48, 0xff, 0xc2)       // inc rdx
	a.jmp("ps_len_loop")

	a.label("ps_write")
	a.emit(0x48, 0x85, 0xd2) // test rdx, rdx
	a.jcc(0x84, "ps_nl")     // jz ps_nl
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.emit(0x0f, 0x05)

	a.label("ps_nl")
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.leaRodata(0x35, nlOff)
	a.emit(0x48, 0xc7, 0xc2, 0x01, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0xc3)
}

func emitPrintRawHelper(a *asm) {
	a.label("fn_print_raw")
	// rsi = null-terminated string ptr
	a.emit(0x48, 0x31, 0xd2) // xor rdx, rdx
	a.label("pr_len_loop")
	a.emit(0x80, 0x3c, 0x16, 0x00) // cmp byte [rsi + rdx], 0
	a.jcc(0x84, "pr_write")        // je pr_write
	a.emit(0x48, 0xff, 0xc2)       // inc rdx
	a.jmp("pr_len_loop")

	a.label("pr_write")
	a.emit(0x48, 0x85, 0xd2) // test rdx, rdx
	a.jcc(0x84, "pr_done")   // jz pr_done
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.emit(0x0f, 0x05)

	a.label("pr_done")
	a.emit(0xc3)
}

func emitDryPrefix(a *asm, dryFlagOff int, verb string) (string, string) {
	normalLbl := a.newInternalLabel("norm")
	doneLbl := a.newInternalLabel("opdone")
	a.movRaxFromBss(dryFlagOff)
	a.emit(0x48, 0x85, 0xc0) // test rax, rax
	a.jcc(0x84, normalLbl)   // jz normalLbl

	msg := []byte("[dry-run] " + verb)
	msgOff := a.addRodata(msg)
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0) // mov rax, 1
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0) // mov rdi, 1
	a.leaRodata(0x35, msgOff)
	a.emit(0x48, 0xc7, 0xc2)
	a.emitU32(uint32(len(msg)))
	a.emit(0x0f, 0x05)
	return normalLbl, doneLbl
}

func emitDryPrintTarget(a *asm, isVar bool, bufOff int, lit string, withNewline bool) {
	if isVar {
		a.leaBss(0x35, bufOff) // lea rsi, [rip + bufOff]
	} else {
		pOff := a.addRodata(append([]byte(lit), 0))
		a.leaRodata(0x35, pOff) // lea rsi, [rip + pOff]
	}
	if withNewline {
		a.call("fn_print_string")
	} else {
		a.call("fn_print_raw")
	}
}

func emitDryArrowOp(a *asm, dryFlagOff int, verb string, cmdBufOff int, instr ir.Instr) (string, string) {
	modeStr := " overwrite"
	if instr.Append {
		modeStr = " append"
	}
	normalLbl, doneLbl := emitDryPrefix(a, dryFlagOff, verb)
	emitDryPrintTarget(a, instr.ContentIsVar, cmdBufOff+instr.ContentBuf*256, instr.Text, false)
	arrowOff := a.addRodata([]byte(" --> "))
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.leaRodata(0x35, arrowOff)
	a.emit(0x48, 0xc7, 0xc2, 0x05, 0, 0, 0)
	a.emit(0x0f, 0x05)
	emitDryPrintTarget(a, instr.PathIsVar, cmdBufOff+instr.CmdBuf*256, instr.Path, false)
	modeOff := a.addRodata([]byte(modeStr + "\n"))
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.leaRodata(0x35, modeOff)
	a.emit(0x48, 0xc7, 0xc2)
	a.emitU32(uint32(len(modeStr) + 1))
	a.emit(0x0f, 0x05)
	a.jmp(doneLbl)
	return normalLbl, doneLbl
}

func emitLoadSrcDest(a *asm, cmdBufOff int, instr ir.Instr) {
	if instr.ContentIsVar {
		a.leaBss(0x3d, cmdBufOff+instr.ContentBuf*256) // lea rdi, [rip + srcBuf]
	} else {
		sOff := a.addRodata(append([]byte(instr.Text), 0))
		a.leaRodata(0x3d, sOff)
	}
	if instr.PathIsVar {
		a.leaBss(0x35, cmdBufOff+instr.CmdBuf*256) // lea rsi, [rip + destBuf]
	} else {
		dOff := a.addRodata(append([]byte(instr.Path), 0))
		a.leaRodata(0x35, dOff)
	}
}

func emitUnlinkSrc(a *asm, cmdBufOff int, instr ir.Instr) {
	if instr.ContentIsVar {
		a.leaBss(0x35, cmdBufOff+instr.ContentBuf*256)
	} else {
		sOff := a.addRodata(append([]byte(instr.Text), 0))
		a.leaRodata(0x35, sOff)
	}
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
	a.emit(0x48, 0xc7, 0xc2, 0x00, 0x00, 0x00, 0x00) // mov rdx, 0
	a.emit(0x48, 0xc7, 0xc0, 0x07, 0x01, 0x00, 0x00) // mov rax, 263 (sys_unlinkat)
	a.emit(0x0f, 0x05)
}

// emitCreateFileHelper emits fn_create_file(rax = pathPtr):
// creates any missing parent directories via sys_mkdirat, then creates/opens the file.
func emitCreateFileHelper(a *asm, pathBufOff int) {
	a.label("fn_create_file")
	// Copy up to 255 bytes from [rax] into pathBuf
	a.leaBss(0x1d, pathBufOff) // lea rbx, [rip + pathBuf]
	a.emit(0x48, 0x31, 0xc9)   // xor rcx, rcx
	a.label("cf_copy")
	a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0) // cmp rcx, 255
	a.jcc(0x8d, "cf_copy_end")              // jge cf_copy_end
	a.emit(0x8a, 0x14, 0x08)                // mov dl, [rax + rcx]
	a.emit(0x88, 0x14, 0x0b)                // mov [rbx + rcx], dl
	a.emit(0x84, 0xd2)                      // test dl, dl
	a.jcc(0x84, "cf_mkdir_prep")            // jz cf_mkdir_prep
	a.emit(0x48, 0xff, 0xc1)                // inc rcx
	a.jmp("cf_copy")
	a.label("cf_copy_end")
	a.emit(0xc6, 0x04, 0x0b, 0x00) // mov byte [rbx + rcx], 0

	a.label("cf_mkdir_prep")
	// Walk rcx from 1 (skip leading '/' if any)
	a.emit(0x48, 0xc7, 0xc1, 0x01, 0, 0, 0) // mov rcx, 1
	a.label("cf_mkdir_loop")
	a.emit(0x8a, 0x14, 0x0b) // mov dl, [rbx + rcx]
	a.emit(0x84, 0xd2)       // test dl, dl
	a.jcc(0x84, "cf_open")   // jz cf_open
	a.emit(0x80, 0xfa, 0x2f) // cmp dl, '/'
	a.jcc(0x85, "cf_next")   // jne cf_next

	// Temporarily null-terminate at '/' and call sys_mkdirat(AT_FDCWD, pathBuf, 0755)
	a.emit(0xc6, 0x04, 0x0b, 0x00)                   // mov byte [rbx + rcx], 0
	a.emit(0x51)                                     // push rcx
	a.emit(0x53)                                     // push rbx
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
	a.emit(0x48, 0x89, 0xde)                         // mov rsi, rbx
	a.emit(0x48, 0xc7, 0xc2, 0xed, 0x01, 0, 0)       // mov rdx, 0755
	a.emit(0x48, 0xc7, 0xc0, 0x02, 0x01, 0, 0)       // mov rax, 258 (sys_mkdirat)
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x5b)                                     // pop rbx
	a.emit(0x59)                                     // pop rcx
	a.emit(0xc6, 0x04, 0x0b, 0x2f)                   // mov byte [rbx + rcx], '/'

	a.label("cf_next")
	a.emit(0x48, 0xff, 0xc1) // inc rcx
	a.jmp("cf_mkdir_loop")

	a.label("cf_open")
	// sys_openat(AT_FDCWD, pathBuf, O_WRONLY|O_CREAT, 0644)
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100
	a.emit(0x48, 0x89, 0xde)                         // mov rsi, rbx
	a.emit(0x48, 0xc7, 0xc2, 0x41, 0, 0, 0)          // mov rdx, 0x41 (O_WRONLY|O_CREAT)
	a.emit(0x49, 0xc7, 0xc2, 0xa4, 0x01, 0, 0)       // mov r10, 0644
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x01, 0, 0)       // mov rax, 257 (sys_openat)
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
	a.jcc(0x8c, "cf_ret")                            // jl cf_ret
	a.emit(0x48, 0x89, 0xc7)                         // mov rdi, rax
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0)          // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)                               // syscall
	a.label("cf_ret")
	a.emit(0xc3)
}

func (a *asm) newInternalLabel(prefix string) string {
	return fmt.Sprintf("_%s_%d", prefix, len(a.code)+len(a.labels))
}

func emitWriteFileHelper(a *asm) {
	// fn_write_file(rdi = pathPtr, rsi = contentPtr, rdx = contentLen, r8 = openFlags)
	a.label("fn_write_file")
	a.emit(0x56)                                     // push rsi
	a.emit(0x52)                                     // push rdx
	a.emit(0x48, 0x89, 0xfe)                         // mov rsi, rdi (path)
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
	a.emit(0x4c, 0x89, 0xc2)                         // mov rdx, r8 (flags)
	a.emit(0x49, 0xc7, 0xc2, 0xa4, 0x01, 0, 0)       // mov r10, 0644
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x01, 0, 0)       // mov rax, 257 (sys_openat)
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x5a)                                     // pop rdx
	a.emit(0x5e)                                     // pop rsi
	a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
	a.jcc(0x8c, "wf_ret")                            // jl wf_ret
	a.emit(0x50)                                     // push rax (fd)
	a.emit(0x48, 0x85, 0xd2)                         // test rdx, rdx
	a.jcc(0x84, "wf_close")                          // jz wf_close
	a.emit(0x48, 0x89, 0xc7)                         // mov rdi, rax
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)          // mov rax, 1 (sys_write)
	a.emit(0x0f, 0x05)                               // syscall
	a.label("wf_close")
	a.emit(0x5f)                            // pop rdi (fd)
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)                      // syscall
	a.label("wf_ret")
	a.emit(0xc3)
}

func emitCopyFileHelper(a *asm, bufOff int) {
	// fn_copy_file(rdi = srcPtr, rsi = dstPtr, r8 = dstFlags)
	a.label("fn_copy_file")
	a.emit(0x49, 0x89, 0xf4)                         // mov r12, rsi (dstPtr)
	a.emit(0x4d, 0x89, 0xc5)                         // mov r13, r8 (dstFlags)
	a.emit(0x48, 0x89, 0xfe)                         // mov rsi, rdi (srcPtr)
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100 (AT_FDCWD)
	a.emit(0x31, 0xd2)                               // xor edx, edx (O_RDONLY)
	a.emit(0x45, 0x31, 0xd2)                         // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x01, 0, 0)       // mov rax, 257 (sys_openat)
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
	a.jcc(0x88, "cp_fail")                           // js cp_fail
	a.emit(0x49, 0x89, 0xc6)                         // mov r14, rax (srcFd)

	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100
	a.emit(0x4c, 0x89, 0xe6)                         // mov rsi, r12 (dstPtr)
	a.emit(0x4c, 0x89, 0xea)                         // mov rdx, r13 (dstFlags)
	a.emit(0x49, 0xc7, 0xc2, 0xa4, 0x01, 0, 0)       // mov r10, 0644
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x01, 0, 0)       // mov rax, 257 (sys_openat)
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
	a.jcc(0x88, "cp_close_src_fail")                 // js cp_close_src_fail
	a.emit(0x49, 0x89, 0xc7)                         // mov r15, rax (dstFd)

	a.label("cp_loop")
	a.emit(0x4c, 0x89, 0xf7)                   // mov rdi, r14 (srcFd)
	a.leaBss(0x35, bufOff)                     // lea rsi, [rip + bufOff]
	a.emit(0x48, 0xc7, 0xc2, 0x00, 0x01, 0, 0) // mov rdx, 256
	a.emit(0x31, 0xc0)                         // xor eax, eax (sys_read = 0)
	a.emit(0x0f, 0x05)                         // syscall
	a.emit(0x48, 0x85, 0xc0)                   // test rax, rax
	a.jcc(0x8e, "cp_done")                     // jle cp_done
	a.emit(0x48, 0x89, 0xc2)                   // mov rdx, rax
	a.emit(0x4c, 0x89, 0xff)                   // mov rdi, r15 (dstFd)
	a.leaBss(0x35, bufOff)                     // lea rsi, [rip + bufOff]
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)    // mov rax, 1 (sys_write)
	a.emit(0x0f, 0x05)                         // syscall
	a.jmp("cp_loop")

	a.label("cp_done")
	a.emit(0x4c, 0x89, 0xff)                // mov rdi, r15
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)
	a.emit(0x4c, 0x89, 0xf7)                // mov rdi, r14
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)
	a.emit(0xc3)

	a.label("cp_close_src_fail")
	a.emit(0x4c, 0x89, 0xf7)                // mov rdi, r14
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)
	a.label("cp_fail")
	errBytes := []byte("copy failed\n")
	errOff := a.addRodata(errBytes)
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0) // sys_write
	a.emit(0x48, 0xc7, 0xc7, 0x02, 0, 0, 0) // stderr
	a.leaRodata(0x35, errOff)
	a.emit(0x48, 0xc7, 0xc2)
	a.emitU32(uint32(len(errBytes)))
	a.emit(0x0f, 0x05)
	a.emit(0x48, 0xc7, 0xc0, 0x3c, 0, 0, 0) // sys_exit
	a.emit(0x48, 0xc7, 0xc7, 0x01, 0, 0, 0)
	a.emit(0x0f, 0x05)
}

func emitCaptureCmdHelper(a *asm, envpOff int, runArgvOff int, wstatusOff int) {
	shOff := a.addRodata([]byte("/bin/sh\x00"))
	dashCOff := a.addRodata([]byte("-c\x00"))

	// fn_capture_cmd(rax = cmdPtr, rdi = dstBufPtr)
	a.label("fn_capture_cmd")
	a.emit(0x49, 0x89, 0xfc) // mov r12, rdi (dstBufPtr)

	// Build argv = {"/bin/sh", "-c", cmd, NULL} in .bss
	a.leaBss(0x1d, runArgvOff)                 // lea rbx, [rip + runArgvOff]
	a.leaRodata(0x0d, shOff)                   // lea rcx, [rip + shOff]
	a.emit(0x48, 0x89, 0x0b)                   // mov [rbx], rcx
	a.leaRodata(0x0d, dashCOff)                // lea rcx, [rip + dashCOff]
	a.emit(0x48, 0x89, 0x4b, 0x08)             // mov [rbx + 8], rcx
	a.emit(0x48, 0x89, 0x43, 0x10)             // mov [rbx + 16], rax
	a.emit(0x48, 0xc7, 0x43, 0x18, 0, 0, 0, 0) // mov qword [rbx + 24], 0

	// sys_pipe2(pipefd, 0) (293 = 0x125)
	a.emit(0x48, 0x83, 0xec, 0x10)             // sub rsp, 16
	a.emit(0x48, 0x89, 0xe7)                   // mov rdi, rsp
	a.emit(0x31, 0xf6)                         // xor esi, esi
	a.emit(0x48, 0xc7, 0xc0, 0x25, 0x01, 0, 0) // mov rax, 293
	a.emit(0x0f, 0x05)                         // syscall
	a.emit(0x48, 0x85, 0xc0)                   // test rax, rax
	a.jcc(0x88, "cap_pipe_fail")               // js cap_pipe_fail
	a.emit(0x44, 0x8b, 0x2c, 0x24)             // mov r13d, [rsp] (read end)
	a.emit(0x44, 0x8b, 0x74, 0x24, 0x04)       // mov r14d, [rsp + 4] (write end)
	a.emit(0x48, 0x83, 0xc4, 0x10)             // add rsp, 16

	// sys_fork (57)
	a.emit(0x48, 0xc7, 0xc0, 0x39, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0x48, 0x85, 0xc0)     // test rax, rax
	a.jcc(0x84, "cap_child")     // jz cap_child
	a.jcc(0x8c, "cap_fork_fail") // jl cap_fork_fail
	a.emit(0x49, 0x89, 0xc7)     // mov r15, rax (pid)

	// Parent: close write end (r14d)
	a.emit(0x44, 0x89, 0xf7)                // mov edi, r14d
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)

	// Read up to 255 bytes from r13d into r12
	a.emit(0x31, 0xdb) // xor ebx, ebx (total read)
	a.label("cap_read_loop")
	a.emit(0x48, 0xc7, 0xc2, 0xff, 0, 0, 0) // mov rdx, 255
	a.emit(0x48, 0x29, 0xda)                // sub rdx, rbx
	a.jcc(0x8e, "cap_read_done")            // jle cap_read_done
	a.emit(0x44, 0x89, 0xef)                // mov edi, r13d
	a.emit(0x49, 0x8d, 0x34, 0x1c)          // lea rsi, [r12 + rbx]
	a.emit(0x31, 0xc0)                      // xor eax, eax (sys_read = 0)
	a.emit(0x0f, 0x05)                      // syscall
	a.emit(0x48, 0x85, 0xc0)                // test rax, rax
	a.jcc(0x8e, "cap_read_done")            // jle cap_read_done
	a.emit(0x48, 0x01, 0xc3)                // add rbx, rax
	a.jmp("cap_read_loop")

	a.label("cap_read_done")
	// Strip trailing \n (10) and \r (13)
	a.label("cap_strip")
	a.emit(0x48, 0x85, 0xdb)                   // test rbx, rbx
	a.jcc(0x84, "cap_null")                    // jz cap_null
	a.emit(0x41, 0x80, 0x7c, 0x1c, 0xff, 0x0a) // cmp byte [r12 + rbx - 1], 10
	a.jcc(0x84, "cap_strip_dec")               // je cap_strip_dec
	a.emit(0x41, 0x80, 0x7c, 0x1c, 0xff, 0x0d) // cmp byte [r12 + rbx - 1], 13
	a.jcc(0x85, "cap_null")                    // jne cap_null
	a.label("cap_strip_dec")
	a.emit(0x48, 0xff, 0xcb) // dec rbx
	a.jmp("cap_strip")

	a.label("cap_null")
	a.emit(0x41, 0xc6, 0x04, 0x1c, 0x00) // mov byte [r12 + rbx], 0

	// Close read end (r13d)
	a.emit(0x44, 0x89, 0xef)                // mov edi, r13d
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3
	a.emit(0x0f, 0x05)

	// sys_wait4(r15, &wstatusOff, 0, NULL)
	a.emit(0x4c, 0x89, 0xff)                // mov rdi, r15
	a.leaBss(0x35, wstatusOff)              // lea rsi, [rip + wstatusOff]
	a.emit(0x31, 0xd2)                      // xor edx, edx
	a.emit(0x45, 0x31, 0xd2)                // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x3d, 0, 0, 0) // mov rax, 61
	a.emit(0x0f, 0x05)
	a.leaBss(0x35, wstatusOff)
	a.emit(0x8b, 0x06)                   // mov eax, [rsi]
	a.emit(0xc1, 0xe8, 0x08)             // shr eax, 8
	a.emit(0x25, 0xff, 0x00, 0x00, 0x00) // and eax, 0xff
	a.movBssFromRax(0)                   // store into slot[0] (status)
	a.emit(0xc3)

	a.label("cap_child")
	// Close read end (r13d)
	a.emit(0x44, 0x89, 0xef)                // mov edi, r13d
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3
	a.emit(0x0f, 0x05)
	// sys_dup2(r14d, 1) (33 = 0x21)
	a.emit(0x44, 0x89, 0xf7)                // mov edi, r14d
	a.emit(0xbe, 0x01, 0, 0, 0)             // mov esi, 1
	a.emit(0x48, 0xc7, 0xc0, 0x21, 0, 0, 0) // mov rax, 33
	a.emit(0x0f, 0x05)
	// Close write end (r14d)
	a.emit(0x44, 0x89, 0xf7)                // mov edi, r14d
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0) // mov rax, 3
	a.emit(0x0f, 0x05)

	a.leaRodata(0x3d, shOff)   // lea rdi, [rip + shOff]
	a.leaBss(0x35, runArgvOff) // lea rsi, [rip + runArgvOff]
	a.emit(0x48, 0x8b, 0x15)
	dispOff := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{
		dispOffset: dispOff,
		instrEnd:   len(a.code),
		targetKind: 1,
		offset:     envpOff,
	})
	a.emit(0x48, 0xc7, 0xc0, 0x3b, 0, 0, 0) // sys_execve
	a.emit(0x0f, 0x05)
	a.emit(0x48, 0xc7, 0xc0, 0x3c, 0, 0, 0) // exit(127)
	a.emit(0x48, 0xc7, 0xc7, 0x7f, 0, 0, 0)
	a.emit(0x0f, 0x05)

	a.label("cap_fork_fail")
	a.emit(0x44, 0x89, 0xef)
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0x44, 0x89, 0xf7)
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.jmp("cap_fail_ret")

	a.label("cap_pipe_fail")
	a.emit(0x48, 0x83, 0xc4, 0x10) // add rsp, 16

	a.label("cap_fail_ret")
	a.emit(0x41, 0xc6, 0x04, 0x24, 0x00)    // mov byte [r12], 0
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0) // mov rax, 1
	a.movBssFromRax(0)
	a.emit(0xc3)
}
