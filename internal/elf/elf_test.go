package elf

import (
	"encoding/binary"
	"testing"
)

func TestBuildExecutableHeader(t *testing.T) {
	payload := []byte{0x90}
	bin := BuildExecutable(payload, 16)

	if len(bin) != int(headerSize)+1 {
		t.Fatalf("got binary length %d, want %d", len(bin), int(headerSize)+1)
	}
	if string(bin[0:4]) != "\x7fELF" {
		t.Fatalf("invalid ELF magic: %q", bin[0:4])
	}
	if bin[4] != 2 || bin[5] != 1 {
		t.Fatalf("expected 64-bit little-endian ELF, got class=%d data=%d", bin[4], bin[5])
	}
	if machine := binary.LittleEndian.Uint16(bin[18:20]); machine != 62 {
		t.Fatalf("got e_machine=%d, want 62 (x86_64)", machine)
	}
	if entry := binary.LittleEndian.Uint64(bin[24:32]); entry != entryAddr {
		t.Fatalf("got e_entry=0x%x, want 0x%x", entry, entryAddr)
	}
}
