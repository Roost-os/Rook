package codegen

func emitGetEnvHelper(a *asm, envpOff int) {
	// fn_get_env(rax = keyPtr, rdi = dstBufPtr)
	a.label("fn_get_env")
	a.emit(0x49, 0x89, 0xc5) // mov r13, rax (keyPtr)
	a.emit(0x49, 0x89, 0xfc) // mov r12, rdi (dstBufPtr)
	a.movRaxFromBss(envpOff) // rax = envp
	a.emit(0x48, 0x85, 0xc0) // test rax, rax
	a.jcc(0x84, "ge_empty")
	a.emit(0x48, 0x89, 0xc3) // mov rbx, rax (envp cursor)

	a.label("ge_loop")
	a.emit(0x48, 0x8b, 0x33) // mov rsi, [rbx]
	a.emit(0x48, 0x85, 0xf6) // test rsi, rsi
	a.jcc(0x84, "ge_empty")
	a.emit(0x31, 0xc9) // xor ecx, ecx

	a.label("ge_cmp")
	a.emit(0x41, 0x8a, 0x54, 0x0d, 0x00) // mov dl, [r13 + rcx]
	a.emit(0x84, 0xd2)                   // test dl, dl
	a.jcc(0x84, "ge_check_eq")
	a.emit(0x3a, 0x14, 0x0e) // cmp dl, [rsi + rcx]
	a.jcc(0x85, "ge_next")
	a.emit(0x48, 0xff, 0xc1) // inc rcx
	a.jmp("ge_cmp")

	a.label("ge_check_eq")
	a.emit(0x80, 0x3c, 0x0e, 0x3d) // cmp byte [rsi + rcx], '='
	a.jcc(0x85, "ge_next")
	// Match! Copy from rsi + rcx + 1 into r12 (up to 255 bytes)
	a.emit(0x48, 0x8d, 0x74, 0x0e, 0x01) // lea rsi, [rsi + rcx + 1]
	a.emit(0x31, 0xc9)                   // xor ecx, ecx
	a.label("ge_copy")
	a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0)
	a.jcc(0x8d, "ge_copy_end")
	a.emit(0x8a, 0x14, 0x0e)
	a.emit(0x41, 0x88, 0x14, 0x0c)
	a.emit(0x84, 0xd2)
	a.jcc(0x84, "ge_ret")
	a.emit(0x48, 0xff, 0xc1)
	a.jmp("ge_copy")
	a.label("ge_copy_end")
	a.emit(0x41, 0xc6, 0x04, 0x0c, 0x00)
	a.label("ge_ret")
	a.emit(0xc3)

	a.label("ge_next")
	a.emit(0x48, 0x83, 0xc3, 0x08) // add rbx, 8
	a.jmp("ge_loop")

	a.label("ge_empty")
	a.emit(0x41, 0xc6, 0x04, 0x24, 0x00) // mov byte [r12], 0
	a.emit(0xc3)
}
