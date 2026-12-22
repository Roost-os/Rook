package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/TattvaOrg/Rook/compiler/codegen"
	"github.com/TattvaOrg/Rook/compiler/elf"
	"github.com/TattvaOrg/Rook/compiler/ir"
	"github.com/TattvaOrg/Rook/compiler/lexer"
	"github.com/TattvaOrg/Rook/compiler/parser"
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
	case "run":
		code, err := runExecute(os.Args[2:], false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if code != 0 {
			os.Exit(code)
		}
	case "dry":
		code, err := runExecute(os.Args[2:], true)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if code != 0 {
			os.Exit(code)
		}
	case "check":
		if err := runCheck(os.Args[2:]); err != nil {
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
	fmt.Println("usage: rook fly <file.rk> [-o <output>] [--ir] [--dry]")
	fmt.Println("       rook run <file.rk> [--ir]")
	fmt.Println("       rook dry <file.rk> [--ir]")
	fmt.Println("       rook check <file.rk>")
	fmt.Println("       rook --version")
}

func compileToIR(inputPath string) (*ir.Module, error) {
	srcBytes, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}

	tokens, err := lexer.Lex(string(srcBytes))
	if err != nil {
		return nil, err
	}

	prog, err := parser.Parse(tokens)
	if err != nil {
		return nil, err
	}

	return ir.LowerWithDir(prog, filepath.Dir(inputPath))
}

func emitBinary(mod *ir.Module, outputPath string) error {
	payload, bssSize, err := codegen.CompileX86_64(mod)
	if err != nil {
		return err
	}
	return elf.WriteExecutable(outputPath, payload, bssSize)
}

func parseSingleFileArgs(args []string, allowIR bool) (inputPath string, showIR bool, err error) {
	for _, arg := range args {
		if allowIR && arg == "--ir" {
			showIR = true
			continue
		}
		if strings.HasPrefix(arg, "-") {
			return "", false, fmt.Errorf("unknown flag %q", arg)
		}
		if inputPath != "" {
			return "", false, fmt.Errorf("unexpected argument %q", arg)
		}
		inputPath = arg
	}
	if inputPath == "" {
		return "", false, fmt.Errorf("missing .rk source file")
	}
	return inputPath, showIR, nil
}

func runFly(args []string) error {
	var inputPath string
	var outputPath string
	showIR := false
	dryRun := false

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
		case "--dry":
			dryRun = true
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

	mod, err := compileToIR(inputPath)
	if err != nil {
		return err
	}
	mod.DryRun = dryRun

	if showIR {
		fmt.Print(ir.Format(mod))
	}

	return emitBinary(mod, outputPath)
}

func runCheck(args []string) error {
	inputPath, _, err := parseSingleFileArgs(args, false)
	if err != nil {
		return err
	}
	if _, err := compileToIR(inputPath); err != nil {
		return err
	}
	fmt.Printf("%s: ok\n", inputPath)
	return nil
}

func runExecute(args []string, dryRun bool) (int, error) {
	inputPath, showIR, err := parseSingleFileArgs(args, true)
	if err != nil {
		return 1, err
	}

	mod, err := compileToIR(inputPath)
	if err != nil {
		return 1, err
	}
	mod.DryRun = dryRun

	if showIR {
		fmt.Print(ir.Format(mod))
	}

	tmpDir, err := os.MkdirTemp("", "rook-run-*")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(tmpDir)

	binPath := filepath.Join(tmpDir, "app")
	if err := emitBinary(mod, binPath); err != nil {
		return 1, err
	}

	cmd := exec.Command(binPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}
