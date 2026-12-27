package codegen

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
