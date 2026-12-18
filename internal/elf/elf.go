package elf

import (
	"encoding/binary"
	"os"
)

const (
	baseAddr   uint64 = 0x400000
	ehdrSize   uint64 = 64
	phdrSize   uint64 = 56
	headerSize uint64 = ehdrSize + phdrSize
	entryAddr  uint64 = baseAddr + headerSize
)

// BuildExecutable wraps x86_64 machine code and data in a minimal ELF64 binary.
// bssSize reserves zero-initialized writable memory immediately after payload.
func BuildExecutable(payload []byte, bssSize uint64) []byte {
	fileSize := headerSize + uint64(len(payload))
	memSize := fileSize + bssSize
	buf := make([]byte, fileSize)

	// ELF64 Header (64 bytes)
	buf[0] = 0x7f
	buf[1] = 'E'
	buf[2] = 'L'
	buf[3] = 'F'
	buf[4] = 2 // EI_CLASS: ELFCLASS64
	buf[5] = 1 // EI_DATA: ELFDATA2LSB (little endian)
	buf[6] = 1 // EI_VERSION: EV_CURRENT
	buf[7] = 0 // EI_OSABI: System V

	binary.LittleEndian.PutUint16(buf[16:18], 2)         // e_type: ET_EXEC
	binary.LittleEndian.PutUint16(buf[18:20], 62)        // e_machine: EM_X86_64
	binary.LittleEndian.PutUint32(buf[20:24], 1)         // e_version: EV_CURRENT
	binary.LittleEndian.PutUint64(buf[24:32], entryAddr) // e_entry
	binary.LittleEndian.PutUint64(buf[32:40], ehdrSize)  // e_phoff
	binary.LittleEndian.PutUint64(buf[40:48], 0)         // e_shoff
	binary.LittleEndian.PutUint32(buf[48:52], 0)         // e_flags
	binary.LittleEndian.PutUint16(buf[52:54], 64)        // e_ehsize
	binary.LittleEndian.PutUint16(buf[54:56], 56)        // e_phentsize
	binary.LittleEndian.PutUint16(buf[56:58], 1)         // e_phnum

	// Program Header (56 bytes at offset 64)
	ph := buf[ehdrSize : ehdrSize+phdrSize]
	binary.LittleEndian.PutUint32(ph[0:4], 1)          // p_type: PT_LOAD
	binary.LittleEndian.PutUint32(ph[4:8], 7)          // p_flags: PF_R | PF_W | PF_X
	binary.LittleEndian.PutUint64(ph[8:16], 0)         // p_offset
	binary.LittleEndian.PutUint64(ph[16:24], baseAddr) // p_vaddr
	binary.LittleEndian.PutUint64(ph[24:32], baseAddr) // p_paddr
	binary.LittleEndian.PutUint64(ph[32:40], fileSize) // p_filesz
	binary.LittleEndian.PutUint64(ph[40:48], memSize)  // p_memsz
	binary.LittleEndian.PutUint64(ph[48:56], 0x1000)   // p_align

	copy(buf[headerSize:], payload)
	return buf
}

// WriteExecutable builds and writes an executable ELF64 binary to disk.
func WriteExecutable(path string, payload []byte, bssSize uint64) error {
	data := BuildExecutable(payload, bssSize)
	return os.WriteFile(path, data, 0755)
}
