package codegen

import "math"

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
	a.emit(0x41, 0xbc, 0x01, 0, 0, 0) // mov r12d, 1
	a.jmp("pf_common")
	a.label("fn_print_float_raw")
	a.emit(0x45, 0x31, 0xe4) // xor r12d, r12d
	a.label("pf_common")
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
	a.emit(0x45, 0x85, 0xe4) // test r12d, r12d
	a.jcc(0x84, "pf_write_now")
	// Append '\n' at [rsi + rdx] -> c6 04 16 0a
	a.emit(0xc6, 0x04, 0x16, 0x0a)
	// inc rdx -> 48 ff c2
	a.emit(0x48, 0xff, 0xc2)
	a.label("pf_write_now")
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

func emitStrEqHelper(a *asm) {
	// fn_str_eq(rdi = s1, rsi = s2) -> rax = 1 if equal, 0 if not equal
	a.label("fn_str_eq")
	a.emit(0x31, 0xd2) // xor edx, edx
	a.label("se_cmp_loop")
	a.emit(0x8a, 0x0c, 0x17) // mov cl, [rdi + rdx]
	a.emit(0x8a, 0x2c, 0x16) // mov ch, [rsi + rdx]
	a.emit(0x38, 0xe9)       // cmp cl, ch
	a.jcc(0x85, "se_neq")
	a.emit(0x84, 0xc9) // test cl, cl
	a.jcc(0x84, "se_eq_ok")
	a.emit(0x48, 0xff, 0xc2) // inc rdx
	a.jmp("se_cmp_loop")
	a.label("se_eq_ok")
	a.emit(0x48, 0xc7, 0xc0, 0x01, 0, 0, 0)
	a.emit(0xc3)
	a.label("se_neq")
	a.emit(0x31, 0xc0) // xor eax, eax
	a.emit(0xc3)
}

func emitBufAppendHelpers(a *asm) {
	// fn_buf_append_z(rdi = dstBuf, rsi = srcZ)
	a.label("fn_buf_append_z")
	a.emit(0x31, 0xc9) // xor ecx, ecx
	a.label("ba_len")
	a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0)
	a.jcc(0x8d, "ba_copy")
	a.emit(0x80, 0x3c, 0x0f, 0x00) // cmp byte [rdi + rcx], 0
	a.jcc(0x84, "ba_copy")
	a.emit(0x48, 0xff, 0xc1)
	a.jmp("ba_len")
	a.label("ba_copy")
	a.emit(0x31, 0xdb) // xor ebx, ebx
	a.label("ba_copy_loop")
	a.emit(0x48, 0x81, 0xf9, 0xff, 0, 0, 0)
	a.jcc(0x8d, "ba_done")
	a.emit(0x8a, 0x14, 0x1e) // mov dl, [rsi + rbx]
	a.emit(0x84, 0xd2)
	a.jcc(0x84, "ba_done")
	a.emit(0x88, 0x14, 0x0f) // mov [rdi + rcx], dl
	a.emit(0x48, 0xff, 0xc1)
	a.emit(0x48, 0xff, 0xc3)
	a.jmp("ba_copy_loop")
	a.label("ba_done")
	a.emit(0xc6, 0x04, 0x0f, 0x00) // mov byte [rdi + rcx], 0
	a.emit(0xc3)

	// fn_buf_append_int(rdi = dstBuf, rax = val)
	a.label("fn_buf_append_int")
	a.emit(0x57)                         // push rdi
	a.emit(0x48, 0x83, 0xec, 0x40)       // sub rsp, 64
	a.emit(0x48, 0x8d, 0x74, 0x24, 0x3f) // lea rsi, [rsp + 63]
	a.emit(0xc6, 0x06, 0x00)             // mov byte [rsi], 0
	a.emit(0x45, 0x31, 0xc9)             // xor r9d, r9d
	a.emit(0x48, 0x85, 0xc0)             // test rax, rax
	a.jcc(0x8d, "bai_nonneg")
	a.emit(0x41, 0xb9, 0x01, 0, 0, 0) // mov r9d, 1
	a.emit(0x48, 0xf7, 0xd8)          // neg rax
	a.label("bai_nonneg")
	a.emit(0x48, 0xc7, 0xc1, 0x0a, 0, 0, 0) // mov rcx, 10
	a.label("bai_loop")
	a.emit(0x48, 0x31, 0xd2)
	a.emit(0x48, 0xf7, 0xf1) // div rcx
	a.emit(0x80, 0xc2, 0x30) // add dl, '0'
	a.emit(0x48, 0xff, 0xce) // dec rsi
	a.emit(0x88, 0x16)       // mov [rsi], dl
	a.emit(0x48, 0x85, 0xc0)
	a.jcc(0x85, "bai_loop")
	a.emit(0x45, 0x85, 0xc9)
	a.jcc(0x84, "bai_append")
	a.emit(0x48, 0xff, 0xce)
	a.emit(0xc6, 0x06, 0x2d) // '-'
	a.label("bai_append")
	a.emit(0x48, 0x8b, 0x7c, 0x24, 0x40) // mov rdi, [rsp + 64]
	a.call("fn_buf_append_z")
	a.emit(0x48, 0x83, 0xc4, 0x40) // add rsp, 64
	a.emit(0x5f)                   // pop rdi
	a.emit(0xc3)

	// fn_buf_append_float(rdi = dstBuf, xmm0 = val)
	zeroOff := a.addRodataU64(0)
	signMaskOff := a.addRodataU64(0x8000000000000000)
	millionOff := a.addRodataU64(math.Float64bits(1000000.0))
	halfOff := a.addRodataU64(math.Float64bits(0.5))
	minusOff := a.addRodata([]byte("-\x00"))
	dotOff := a.addRodata([]byte(".\x00"))

	a.label("fn_buf_append_float")
	a.emit(0x57) // push rdi
	a.emit(0x66, 0x0f, 0x2e, 0x05)
	d0 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{dispOffset: d0, instrEnd: len(a.code), targetKind: 0, offset: zeroOff})
	a.jcc(0x83, "baf_nonneg")
	a.emit(0x48, 0x83, 0xec, 0x10)
	a.emit(0xf2, 0x0f, 0x11, 0x04, 0x24)
	a.emit(0x48, 0x8b, 0x7c, 0x24, 0x10) // mov rdi, [rsp + 16]
	a.leaRodata(0x35, minusOff)
	a.call("fn_buf_append_z")
	a.emit(0xf2, 0x0f, 0x10, 0x04, 0x24)
	a.emit(0x48, 0x83, 0xc4, 0x10)
	a.emit(0x66, 0x0f, 0x57, 0x05)
	d1 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{dispOffset: d1, instrEnd: len(a.code), targetKind: 0, offset: signMaskOff})

	a.label("baf_nonneg")
	a.emit(0xf2, 0x48, 0x0f, 0x2c, 0xc0) // cvttsd2si rax, xmm0
	a.emit(0xf2, 0x48, 0x0f, 0x2a, 0xc8) // cvtsi2sd xmm1, rax
	a.emit(0xf2, 0x0f, 0x5c, 0xc1)       // subsd xmm0, xmm1
	a.emit(0xf2, 0x0f, 0x59, 0x05)
	d2 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{dispOffset: d2, instrEnd: len(a.code), targetKind: 0, offset: millionOff})
	a.emit(0xf2, 0x0f, 0x58, 0x05)
	d3 := len(a.code)
	a.emitU32(0)
	a.ripPatches = append(a.ripPatches, ripPatch{dispOffset: d3, instrEnd: len(a.code), targetKind: 0, offset: halfOff})
	a.emit(0xf2, 0x48, 0x0f, 0x2c, 0xd8) // cvttsd2si rbx, xmm0
	a.emit(0x48, 0x81, 0xfb, 0x40, 0x42, 0x0f, 0x00)
	a.jcc(0x8c, "baf_no_carry")
	a.emit(0x48, 0x81, 0xeb, 0x40, 0x42, 0x0f, 0x00)
	a.emit(0x48, 0xff, 0xc0)
	a.label("baf_no_carry")
	a.emit(0x53)                         // push rbx (frac)
	a.emit(0x48, 0x8b, 0x7c, 0x24, 0x08) // mov rdi, [rsp + 8]
	a.call("fn_buf_append_int")
	a.emit(0x48, 0x8b, 0x7c, 0x24, 0x08)
	a.leaRodata(0x35, dotOff)
	a.call("fn_buf_append_z")
	a.emit(0x58) // pop rax (frac)

	a.emit(0x48, 0x83, 0xec, 0x10)          // sub rsp, 16
	a.emit(0x48, 0x89, 0xe7)                // mov rdi, rsp
	a.emit(0x48, 0x83, 0xc7, 0x05)          // add rdi, 5
	a.emit(0x48, 0xc7, 0xc1, 0x0a, 0, 0, 0) // mov rcx, 10
	a.emit(0x49, 0xc7, 0xc0, 0x06, 0, 0, 0) // mov r8, 6
	a.label("baf_floop")
	a.emit(0x48, 0x31, 0xd2)
	a.emit(0x48, 0xf7, 0xf1)
	a.emit(0x80, 0xc2, 0x30)
	a.emit(0x88, 0x17)
	a.emit(0x48, 0xff, 0xcf)
	a.emit(0x49, 0xff, 0xc8)
	a.jcc(0x85, "baf_floop")

	a.emit(0x48, 0x89, 0xe6)                // mov rsi, rsp
	a.emit(0x48, 0xc7, 0xc2, 0x06, 0, 0, 0) // mov rdx, 6
	a.label("baf_trim")
	a.emit(0x48, 0x83, 0xfa, 0x01)
	a.jcc(0x8e, "baf_trim_done")
	a.emit(0x80, 0x7c, 0x16, 0xff, 0x30)
	a.jcc(0x85, "baf_trim_done")
	a.emit(0x48, 0xff, 0xca)
	a.jmp("baf_trim")
	a.label("baf_trim_done")
	a.emit(0xc6, 0x04, 0x16, 0x00)       // null terminate
	a.emit(0x48, 0x8b, 0x7c, 0x24, 0x10) // mov rdi, [rsp + 16]
	a.call("fn_buf_append_z")
	a.emit(0x48, 0x83, 0xc4, 0x10) // add rsp, 16
	a.emit(0x5f)                   // pop rdi
	a.emit(0xc3)
}
