package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Roost-os/Rook/compiler/lexer"
	"github.com/Roost-os/Rook/compiler/parser"
)

func (l *lowerer) resolvePath(raw string) string {
	if filepath.IsAbs(raw) {
		return raw
	}
	joined := filepath.Join(l.baseDir, raw)
	if _, err := os.Stat(joined); err == nil {
		return joined
	}
	return raw
}

func (l *lowerer) loadFile(path string, line, col int) (includedFile, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if l.visiting[abs] {
		return includedFile{}, fmt.Errorf("line %d:%d: circular include detected for %q", line, col, path)
	}
	srcBytes, err := os.ReadFile(abs)
	if err != nil {
		return includedFile{}, fmt.Errorf("line %d:%d: failed to read %q: %v", line, col, path, err)
	}
	tokens, err := lexer.Lex(string(srcBytes))
	if err != nil {
		return includedFile{}, fmt.Errorf("%s: %v", abs, err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		return includedFile{}, fmt.Errorf("%s: %v", abs, err)
	}
	return includedFile{
		name: filepath.Base(abs),
		abs:  abs,
		dir:  filepath.Dir(abs),
		prog: prog,
	}, nil
}

func (l *lowerer) loadIncludes(includes []parser.IncludeStmt) ([]includedFile, error) {
	var out []includedFile
	for _, inc := range includes {
		for _, raw := range inc.Paths {
			resolved := l.resolvePath(raw)
			info, err := os.Stat(resolved)
			if err != nil {
				return nil, fmt.Errorf("line %d:%d: cannot access include path %q: %v", inc.Line, inc.Col, raw, err)
			}
			if !info.IsDir() {
				f, err := l.loadFile(resolved, inc.Line, inc.Col)
				if err != nil {
					return nil, err
				}
				out = append(out, f)
				continue
			}

			entries, err := os.ReadDir(resolved)
			if err != nil {
				return nil, fmt.Errorf("line %d:%d: cannot read directory %q: %v", inc.Line, inc.Col, raw, err)
			}
			var names []string
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".rk") {
					names = append(names, e.Name())
				}
			}
			sort.Strings(names)
			for _, name := range names {
				f, err := l.loadFile(filepath.Join(resolved, name), inc.Line, inc.Col)
				if err != nil {
					return nil, err
				}
				out = append(out, f)
			}
		}
	}
	return out, nil
}

func (l *lowerer) callFunc(name string, body []parser.Stmt, cmdBuf int, line, col int) error {
	if l.visitingFuncs[name] {
		return fmt.Errorf("line %d:%d: recursive call to function %q is not supported", line, col, name)
	}
	l.visitingFuncs[name] = true
	defer delete(l.visitingFuncs, name)

	child := &lowerer{
		mod:           l.mod,
		vars:          make(map[string]varSym),
		lets:          l.lets,
		aliases:       l.aliases,
		funcs:         l.funcs,
		funcAliases:   l.funcAliases,
		activeCmdBuf:  cmdBuf,
		baseDir:       l.baseDir,
		labelSeq:      l.labelSeq,
		visiting:      l.visiting,
		visitingFuncs: l.visitingFuncs,
	}
	return child.lowerStmts(body)
}

func (l *lowerer) runIncluded(f includedFile) error {
	l.visiting[f.abs] = true
	defer delete(l.visiting, f.abs)

	// Included files run with their own isolated variable scope.
	child := &lowerer{
		mod:           l.mod,
		vars:          make(map[string]varSym),
		lets:          make(map[string][]includedFile),
		aliases:       make(map[string][]includedFile),
		funcs:         make(map[string][]parser.Stmt),
		funcAliases:   make(map[string]boundFunc),
		activeCmdBuf:  l.activeCmdBuf,
		baseDir:       f.dir,
		labelSeq:      l.labelSeq,
		visiting:      l.visiting,
		visitingFuncs: make(map[string]bool),
	}
	return child.lowerStmts(f.prog.Statements)
}
