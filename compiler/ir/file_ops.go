package ir

import (
	"fmt"

	"github.com/Roost-os/Rook/compiler/parser"
)

func (l *lowerer) resolvePathOperand(name string, maybeVar bool, role string, line, col int) (string, bool, int, error) {
	if maybeVar {
		if sym, ok := l.vars[name]; ok {
			if sym.typ != parser.TypeString {
				return "", false, 0, fmt.Errorf("line %d:%d: %s %q must be string or set binding", line, col, role, name)
			}
			return "", true, sym.slot, nil
		}
		if files, ok := l.aliases[name]; ok && len(files) > 0 {
			return files[0].abs, false, 0, nil
		}
	}
	return name, false, 0, nil
}
