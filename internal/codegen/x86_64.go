package codegen

import (
	"encoding/binary"
	"fmt"

	"github.com/TattvaOrg/Rook/internal/ir"
)

type dataPatch struct {
	dispOffset   int
	instrEnd     int
	dataOffset   int
}

// CompileX86_64 lowers an IR module into raw x86_64 Linux machine code
// followed by read-only string data.
func CompileX86_64(mod *ir.Module) ([]byte, error) {
	var code []byte
	var data []byte
	var patches []dataPatch

	for _, instr := range mod.Instrs {
		switch instr.Op {
		case ir.OpPrint:
			textBytes := []byte(instr.Text)
			if len(textBytes) == 0 {
				continue
			}

			dataOffset := len(data)
			data = append(data, textBytes...)

			// mov rax, 1 (sys_write)
			code = append(code, 0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00)
			// mov rdi, 1 (stdout)
			code = append(code, 0x48, 0xc7, 0xc7, 0x01, 0x00, 0x00, 0x00)

			// lea rsi, [rip + disp32]
			code = append(code, 0x48, 0x8d, 0x35)
			dispOffset := len(code)
			code = append(code, 0x00, 0x00, 0x00, 0x00)
			instrEnd := len(code)
			patches = append(patches, dataPatch{
				dispOffset: dispOffset,
				instrEnd:   instrEnd,
				dataOffset: dataOffset,
			})

			// mov rdx, len(textBytes)
			code = append(code, 0x48, 0xc7, 0xc2)
			var lenBuf [4]byte
			binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(textBytes)))
			code = append(code, lenBuf[:]...)

			// syscall
			code = append(code, 0x0f, 0x05)

		case ir.OpExit:
			// mov rax, 60 (sys_exit)
			code = append(code, 0x48, 0xc7, 0xc0, 0x3c, 0x00, 0x00, 0x00)
			// mov rdi, code
			code = append(code, 0x48, 0xc7, 0xc7)
			var codeBuf [4]byte
			binary.LittleEndian.PutUint32(codeBuf[:], uint32(int32(instr.Code)))
			code = append(code, codeBuf[:]...)
			// syscall
			code = append(code, 0x0f, 0x05)

		default:
			return nil, fmt.Errorf("unsupported IR opcode %d", instr.Op)
		}
	}

	codeLen := len(code)
	for _, p := range patches {
		target := codeLen + p.dataOffset
		disp := int32(target - p.instrEnd)
		binary.LittleEndian.PutUint32(code[p.dispOffset:p.dispOffset+4], uint32(disp))
	}

	out := make([]byte, 0, len(code)+len(data))
	out = append(out, code...)
	out = append(out, data...)
	return out, nil
}
