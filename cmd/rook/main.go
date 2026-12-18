package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TattvaOrg/Rook/internal/codegen"
	"github.com/TattvaOrg/Rook/internal/elf"
	"github.com/TattvaOrg/Rook/internal/ir"
	"github.com/TattvaOrg/Rook/internal/lexer"
	"github.com/TattvaOrg/Rook/internal/parser"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "fly":
		if err := runFly(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "version", "-v", "--version":
		fmt.Printf("rook %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("usage: rook fly <file.rk> [-o <output>] [--ir]")
	fmt.Println("       rook --version")
}

func runFly(args []string) error {
	var inputPath string
	var outputPath string
	showIR := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-o":
			if i+1 >= len(args) {
				return fmt.Errorf("missing output path after -o")
			}
			i++
			outputPath = args[i]
		case "--ir":
			showIR = true
		default:
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown flag %q", arg)
			}
			if inputPath != "" {
				return fmt.Errorf("unexpected argument %q", arg)
			}
			inputPath = arg
		}
	}

	if inputPath == "" {
		return fmt.Errorf("missing .rk source file")
	}

	if outputPath == "" {
		base := filepath.Base(inputPath)
		outputPath = strings.TrimSuffix(base, filepath.Ext(base))
		if outputPath == "" {
			outputPath = "out"
		}
	}

	srcBytes, err := os.ReadFile(inputPath)
	if err != nil {
		return err
	}

	tokens, err := lexer.Lex(string(srcBytes))
	if err != nil {
		return err
	}

	prog, err := parser.Parse(tokens)
	if err != nil {
		return err
	}

	mod, err := ir.LowerWithDir(prog, filepath.Dir(inputPath))
	if err != nil {
		return err
	}

	if showIR {
		fmt.Print(ir.Format(mod))
	}

	payload, bssSize, err := codegen.CompileX86_64(mod)
	if err != nil {
		return err
	}

	return elf.WriteExecutable(outputPath, payload, bssSize)
}
