package codegen

func emitGetArgHelper(a *asm, argvBaseOff int) {
	// fn_get_arg(rax = index, rdi = dstBufPtr)
	a.label("fn_get_arg")
	a.emit(0x48, 0x85, 0xc0) // test rax, rax
	a.jcc(0x88, "ga_empty")  // js ga_empty

	a.movRcxFromBss(argvBaseOff) // rcx = stack base (&raw_argc)
	a.emit(0x48, 0x85, 0xc0)     // test rax, rax
	a.jcc(0x85, "ga_user")       // jnz ga_user

	// index == 0: argv[0] is at [rcx + 8]
	a.emit(0x48, 0x8b, 0x71, 0x08) // mov rsi, [rcx + 8]
	a.jmp("ga_copy")

	a.label("ga_user")
	a.emit(0x4c, 0x8b, 0x01)                // mov r8, [rcx] (raw_argc)
	a.emit(0x49, 0x83, 0xf8, 0x02)          // cmp r8, 2
	a.jcc(0x8c, "ga_empty")                 // jl ga_empty
	a.emit(0x48, 0xc7, 0xc3, 0x01, 0, 0, 0) // mov rbx, 1

	a.label("ga_loop")
	a.emit(0x4c, 0x39, 0xc3)             // cmp rbx, r8
	a.jcc(0x8d, "ga_empty")              // jge ga_empty
	a.emit(0x48, 0x8b, 0x74, 0xd9, 0x08) // mov rsi, [rcx + rbx*8 + 8]
	// Skip "--dry"
	a.emit(0x81, 0x3e, 0x2d, 0x2d, 0x64, 0x72) // cmp dword [rsi], "--dr"
	a.jcc(0x85, "ga_match")                    // jne ga_match
	a.emit(0x66, 0x81, 0x7e, 0x04, 0x79, 0x00) // cmp word [rsi + 4], "y\0"
	a.jcc(0x84, "ga_next")                     // je ga_next

	a.label("ga_match")
	a.emit(0x48, 0xff, 0xc8) // dec rax
	a.jcc(0x84, "ga_copy")   // jz ga_copy

	a.label("ga_next")
	a.emit(0x48, 0xff, 0xc3) // inc rbx
	a.jmp("ga_loop")

	a.label("ga_copy")
	// Copy up to 255 bytes from [rsi] into [rdi]
	a.emit(0x31, 0xc9) // xor ecx, ecx
	a.label("ga_copy_loop")
	a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0) // cmp rcx, 255
	a.jcc(0x8d, "ga_copy_end")              // jge ga_copy_end
	a.emit(0x8a, 0x14, 0x0e)                // mov dl, [rsi + rcx]
	a.emit(0x88, 0x14, 0x0f)                // mov [rdi + rcx], dl
	a.emit(0x84, 0xd2)                      // test dl, dl
	a.jcc(0x84, "ga_ret")                   // jz ga_ret
	a.emit(0x48, 0xff, 0xc1)                // inc rcx
	a.jmp("ga_copy_loop")
	a.label("ga_copy_end")
	a.emit(0xc6, 0x04, 0x0f, 0x00) // mov byte [rdi + rcx], 0
	a.label("ga_ret")
	a.emit(0xc3)

	a.label("ga_empty")
	a.emit(0xc6, 0x07, 0x00) // mov byte [rdi], 0
	a.emit(0xc3)
}
