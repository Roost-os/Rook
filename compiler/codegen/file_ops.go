package codegen

import "github.com/Roost-os/Rook/compiler/ir"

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

func emitMkdirHelper(a *asm, pathBufOff int) {
	// fn_mkdir(rax = pathPtr): creates parent directories and the target directory via sys_mkdirat.
	a.label("fn_mkdir")
	a.leaBss(0x1d, pathBufOff) // lea rbx, [rip + pathBuf]
	a.emit(0x48, 0x31, 0xc9)   // xor rcx, rcx
	a.label("mk_copy")
	a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0)
	a.jcc(0x8d, "mk_copy_end")
	a.emit(0x8a, 0x14, 0x08)
	a.emit(0x88, 0x14, 0x0b)
	a.emit(0x84, 0xd2)
	a.jcc(0x84, "mk_prep")
	a.emit(0x48, 0xff, 0xc1)
	a.jmp("mk_copy")
	a.label("mk_copy_end")
	a.emit(0xc6, 0x04, 0x0b, 0x00)

	a.label("mk_prep")
	a.emit(0x48, 0xc7, 0xc1, 0x01, 0, 0, 0) // mov rcx, 1
	a.label("mk_loop")
	a.emit(0x8a, 0x14, 0x0b)
	a.emit(0x84, 0xd2)
	a.jcc(0x84, "mk_final")
	a.emit(0x80, 0xfa, 0x2f) // cmp dl, '/'
	a.jcc(0x85, "mk_next")
	a.emit(0xc6, 0x04, 0x0b, 0x00)
	a.emit(0x51)
	a.emit(0x53)
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // AT_FDCWD
	a.emit(0x48, 0x89, 0xde)
	a.emit(0x48, 0xc7, 0xc2, 0xed, 0x01, 0, 0) // 0755
	a.emit(0x48, 0xc7, 0xc0, 0x02, 0x01, 0, 0) // sys_mkdirat
	a.emit(0x0f, 0x05)
	a.emit(0x5b)
	a.emit(0x59)
	a.emit(0xc6, 0x04, 0x0b, 0x2f)
	a.label("mk_next")
	a.emit(0x48, 0xff, 0xc1)
	a.jmp("mk_loop")

	a.label("mk_final")
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // AT_FDCWD
	a.emit(0x48, 0x89, 0xde)                         // rsi = pathBuf
	a.emit(0x48, 0xc7, 0xc2, 0xed, 0x01, 0, 0)       // 0755
	a.emit(0x48, 0xc7, 0xc0, 0x02, 0x01, 0, 0)       // sys_mkdirat
	a.emit(0x0f, 0x05)
	a.emit(0xc3)
}

func emitRmdirRecHelper(a *asm, envpOff int, runArgvOff int, wstatusOff int) {
	rmOff := a.addRodata([]byte("/bin/rm\x00"))
	rfOff := a.addRodata([]byte("-rf\x00"))
	dashOff := a.addRodata([]byte("--\x00"))

	// fn_rmdir_rec(rax = pathPtr)
	a.label("fn_rmdir_rec")
	a.leaBss(0x1d, runArgvOff)                 // lea rbx, [rip + runArgvOff]
	a.leaRodata(0x0d, rmOff)                   // lea rcx, [rip + rmOff]
	a.emit(0x48, 0x89, 0x0b)                   // mov [rbx], rcx
	a.leaRodata(0x0d, rfOff)                   // lea rcx, [rip + rfOff]
	a.emit(0x48, 0x89, 0x4b, 0x08)             // mov [rbx + 8], rcx
	a.leaRodata(0x0d, dashOff)                 // lea rcx, [rip + dashOff]
	a.emit(0x48, 0x89, 0x4b, 0x10)             // mov [rbx + 16], rcx
	a.emit(0x48, 0x89, 0x43, 0x18)             // mov [rbx + 24], rax
	a.emit(0x48, 0xc7, 0x43, 0x20, 0, 0, 0, 0) // mov qword [rbx + 32], 0

	// sys_fork (57)
	a.emit(0x48, 0xc7, 0xc0, 0x39, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0x48, 0x85, 0xc0) // test rax, rax
	a.jcc(0x84, "rm_child")
	a.jcc(0x8c, "rm_done")

	// Parent: sys_wait4(pid, &wstatus, 0, NULL)
	a.emit(0x48, 0x89, 0xc7)                // mov rdi, rax
	a.leaBss(0x35, wstatusOff)              // lea rsi, [rip + wstatusOff]
	a.emit(0x31, 0xd2)                      // xor edx, edx
	a.emit(0x45, 0x31, 0xd2)                // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x3d, 0, 0, 0) // mov rax, 61
	a.emit(0x0f, 0x05)
	a.emit(0xc3)

	a.label("rm_child")
	a.leaRodata(0x3d, rmOff)
	a.leaBss(0x35, runArgvOff)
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

	a.label("rm_done")
	a.emit(0xc3)
}

func emitChownNameHelper(a *asm, envpOff int, runArgvOff int, wstatusOff int) {
	chownOff := a.addRodata([]byte("/bin/chown\x00"))

	// fn_chown_name(rax = ownerSpecPtr, rdi = pathPtr)
	a.label("fn_chown_name")
	a.leaBss(0x1d, runArgvOff)                 // lea rbx, [rip + runArgvOff]
	a.leaRodata(0x0d, chownOff)                // lea rcx, [rip + chownOff]
	a.emit(0x48, 0x89, 0x0b)                   // mov [rbx], rcx
	a.emit(0x48, 0x89, 0x43, 0x08)             // mov [rbx + 8], rax
	a.emit(0x48, 0x89, 0x7b, 0x10)             // mov [rbx + 16], rdi
	a.emit(0x48, 0xc7, 0x43, 0x18, 0, 0, 0, 0) // mov qword [rbx + 24], 0

	// sys_fork (57)
	a.emit(0x48, 0xc7, 0xc0, 0x39, 0, 0, 0)
	a.emit(0x0f, 0x05)
	a.emit(0x48, 0x85, 0xc0) // test rax, rax
	a.jcc(0x84, "cn_child")
	a.jcc(0x8c, "cn_done")

	// Parent: sys_wait4(pid, &wstatus, 0, NULL)
	a.emit(0x48, 0x89, 0xc7)                // mov rdi, rax
	a.leaBss(0x35, wstatusOff)              // lea rsi, [rip + wstatusOff]
	a.emit(0x31, 0xd2)                      // xor edx, edx
	a.emit(0x45, 0x31, 0xd2)                // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x3d, 0, 0, 0) // mov rax, 61
	a.emit(0x0f, 0x05)
	a.emit(0xc3)

	a.label("cn_child")
	a.leaRodata(0x3d, chownOff)
	a.leaBss(0x35, runArgvOff)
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

	a.label("cn_done")
	a.emit(0xc3)
}

// emitReadFileHelper emits fn_read_file(rdi = pathPtr, rsi = dstBufPtr):
// reads up to 255 bytes into dstBufPtr and null-terminates it ("" on open failure).
func emitReadFileHelper(a *asm) {
	a.label("fn_read_file")
	a.emit(0x53)             // push rbx
	a.emit(0x41, 0x55)       // push r13
	a.emit(0x41, 0x56)       // push r14
	a.emit(0x48, 0x89, 0xf3) // mov rbx, rsi
	a.emit(0xc6, 0x03, 0x00) // mov byte [rbx], 0

	// sys_openat(AT_FDCWD=-100, pathPtr, O_RDONLY=0, 0)
	a.emit(0x48, 0x89, 0xfe)                         // mov rsi, rdi
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100
	a.emit(0x31, 0xd2)                               // xor edx, edx
	a.emit(0x45, 0x31, 0xd2)                         // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x01, 0x00, 0x00) // mov rax, 257
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
	a.jcc(0x88, "rf_done")                           // js rf_done

	a.emit(0x49, 0x89, 0xc5)                         // mov r13, rax (fd)
	a.emit(0x49, 0xc7, 0xc6, 0xff, 0x00, 0x00, 0x00) // mov r14, 255

	a.label("rf_loop")
	a.emit(0x4d, 0x85, 0xf6) // test r14, r14
	a.jcc(0x84, "rf_close")  // jz rf_close
	a.emit(0x4c, 0x89, 0xef) // mov rdi, r13
	a.emit(0x48, 0x89, 0xde) // mov rsi, rbx
	a.emit(0x4c, 0x89, 0xf2) // mov rdx, r14
	a.emit(0x31, 0xc0)       // xor eax, eax (sys_read = 0)
	a.emit(0x0f, 0x05)       // syscall
	a.emit(0x48, 0x83, 0xf8, 0x00)
	a.jcc(0x8e, "rf_close")  // jle rf_close
	a.emit(0x48, 0x01, 0xc3) // add rbx, rax
	a.emit(0x49, 0x29, 0xc6) // sub r14, rax
	a.jmp("rf_loop")

	a.label("rf_close")
	a.emit(0xc6, 0x03, 0x00)                         // mov byte [rbx], 0
	a.emit(0x4c, 0x89, 0xef)                         // mov rdi, r13
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0x00, 0x00, 0x00) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)

	a.label("rf_done")
	a.emit(0x41, 0x5e) // pop r14
	a.emit(0x41, 0x5d) // pop r13
	a.emit(0x5b)       // pop rbx
	a.emit(0xc3)       // ret
}

// emitFileContainsHelper emits fn_file_contains(rdi = pathPtr, rsi = needlePtr) -> rax (1/0).
func emitFileContainsHelper(a *asm) {
	a.label("fn_file_contains")
	a.emit(0x53)             // push rbx
	a.emit(0x41, 0x54)       // push r12
	a.emit(0x41, 0x55)       // push r13
	a.emit(0x41, 0x56)       // push r14
	a.emit(0x41, 0x57)       // push r15
	a.emit(0x49, 0x89, 0xf4) // mov r12, rsi (needlePtr)

	// sys_openat(AT_FDCWD=-100, pathPtr, O_RDONLY=0, 0)
	a.emit(0x48, 0x89, 0xfe)                         // mov rsi, rdi
	a.emit(0x48, 0xc7, 0xc7, 0x9c, 0xff, 0xff, 0xff) // mov rdi, -100
	a.emit(0x31, 0xd2)                               // xor edx, edx
	a.emit(0x45, 0x31, 0xd2)                         // xor r10d, r10d
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0x01, 0x00, 0x00) // mov rax, 257
	a.emit(0x0f, 0x05)                               // syscall
	a.emit(0x48, 0x85, 0xc0)                         // test rax, rax
	a.jcc(0x88, "fc_open_fail")                      // js fc_open_fail

	a.emit(0x49, 0x89, 0xc5)                               // mov r13, rax (fd)
	a.emit(0x48, 0x81, 0xec, 0x00, 0x10, 0x00, 0x00)       // sub rsp, 4096
	a.emit(0x48, 0x89, 0xe3)                               // mov rbx, rsp
	a.emit(0x49, 0xc7, 0xc6, 0x00, 0x10, 0x00, 0x00)       // mov r14, 4096 (remaining)
	a.emit(0x4d, 0x31, 0xff)                               // xor r15, r15 (hayLen)

	a.label("fc_read_loop")
	a.emit(0x4d, 0x85, 0xf6)       // test r14, r14
	a.jcc(0x84, "fc_read_done")    // jz fc_read_done
	a.emit(0x4c, 0x89, 0xef)       // mov rdi, r13
	a.emit(0x4a, 0x8d, 0x34, 0x3b) // lea rsi, [rbx + r15]
	a.emit(0x4c, 0x89, 0xf2)       // mov rdx, r14
	a.emit(0x31, 0xc0)             // xor eax, eax (sys_read = 0)
	a.emit(0x0f, 0x05)             // syscall
	a.emit(0x48, 0x83, 0xf8, 0x00)
	a.jcc(0x8e, "fc_read_done") // jle fc_read_done
	a.emit(0x49, 0x01, 0xc7)    // add r15, rax
	a.emit(0x49, 0x29, 0xc6)    // sub r14, rax
	a.jmp("fc_read_loop")

	a.label("fc_read_done")
	a.emit(0x4c, 0x89, 0xef)                         // mov rdi, r13
	a.emit(0x48, 0xc7, 0xc0, 0x03, 0x00, 0x00, 0x00) // mov rax, 3 (sys_close)
	a.emit(0x0f, 0x05)

	// needleLen -> r14
	a.emit(0x4d, 0x31, 0xf6) // xor r14, r14
	a.label("fc_nlen")
	a.emit(0x43, 0x80, 0x3c, 0x34, 0x00) // cmp byte [r12 + r14], 0
	a.jcc(0x84, "fc_nlen_done")
	a.emit(0x49, 0xff, 0xc6) // inc r14
	a.jmp("fc_nlen")
	a.label("fc_nlen_done")
	a.emit(0x4d, 0x85, 0xf6) // test r14, r14
	a.jcc(0x84, "fc_found")
	a.emit(0x4d, 0x39, 0xf7) // cmp r15, r14
	a.jcc(0x82, "fc_not_found")
	a.emit(0x4d, 0x29, 0xf7) // sub r15, r14 (max start index)
	a.emit(0x48, 0x31, 0xc9) // xor rcx, rcx (i = 0)

	a.label("fc_outer")
	a.emit(0x4c, 0x39, 0xf9) // cmp rcx, r15
	a.jcc(0x87, "fc_not_found")
	a.emit(0x48, 0x31, 0xd2) // xor rdx, rdx (j = 0)

	a.label("fc_inner")
	a.emit(0x4c, 0x39, 0xf2)       // cmp rdx, r14
	a.jcc(0x84, "fc_found")        // je fc_found
	a.emit(0x48, 0x8d, 0x04, 0x11) // lea rax, [rcx + rdx]
	a.emit(0x44, 0x8a, 0x04, 0x03) // mov r8b, [rbx + rax]
	a.emit(0x45, 0x3a, 0x04, 0x14) // cmp r8b, [r12 + rdx]
	a.jcc(0x85, "fc_next_i")       // jne fc_next_i
	a.emit(0x48, 0xff, 0xc2)       // inc rdx
	a.jmp("fc_inner")

	a.label("fc_next_i")
	a.emit(0x48, 0xff, 0xc1) // inc rcx
	a.jmp("fc_outer")

	a.label("fc_found")
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0) // mov rax, 1
	a.jmp("fc_cleanup")

	a.label("fc_not_found")
	a.emit(0x31, 0xc0) // xor eax, eax

	a.label("fc_cleanup")
	a.emit(0x48, 0x81, 0xc4, 0x00, 0x10, 0x00, 0x00) // add rsp, 4096
	a.jmp("fc_ret")

	a.label("fc_open_fail")
	a.emit(0x31, 0xc0) // xor eax, eax

	a.label("fc_ret")
	a.emit(0x41, 0x5f) // pop r15
	a.emit(0x41, 0x5e) // pop r14
	a.emit(0x41, 0x5d) // pop r13
	a.emit(0x41, 0x5c) // pop r12
	a.emit(0x5b)       // pop rbx
	a.emit(0xc3)       // ret
}
