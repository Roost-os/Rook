# Rook CLI Commands

This document lists all available `rook` commands, flags, and what they do.

### `rook fly <file.rk> [-o <output>] [--ir] [--dry]`

Compiles a `.rk` source file into a standalone `x86_64` Linux ELF64 executable binary.

- **Default output:** Creates an executable named after the input file in the current directory (for example, `rook fly hello.rk` creates `./hello`).
- `-o <output>`: Sets a custom output binary path or name (for example, `rook fly hello.rk -o app`).
- `--ir`: Prints the lowered Intermediate Representation (IR) instructions before generating machine code.
- `--dry`: Compiles a dry-run binary that previews file operations and `run:` commands without modifying the system. Any compiled binary can also be run in dry-run mode at runtime by passing `--dry` (for example, `./hello --dry`).

Examples:

```sh
rook fly hello.rk
./hello

rook fly hello.rk -o mybin
./mybin

rook fly hello.rk --ir
```

### `rook run <file.rk> [--ir]`

Compiles a `.rk` source file into a temporary binary, executes it immediately, forwards its exit code, and deletes the temporary binary when finished.

- `--ir`: Prints the lowered IR before running.

Examples:

```sh
rook run hello.rk
rook run hello.rk --ir
```

### `rook dry <file.rk> [--ir]`

Compiles a `.rk` source file and executes it in dry-run mode, printing `[dry-run]` previews for `create:`, `write()`, `edit:`, `delete:`, `link:`, and `run:` / `run()` without modifying the system.

- `--ir`: Prints the lowered IR before running.

Examples:

```sh
rook dry setup.rk
./setup --dry
rook fly --dry setup.rk
```

### `rook check <file.rk>`

Validates syntax, `include` paths, and variable declarations/types without generating or writing a binary.

Example:

```sh
rook check hello.rk
```

### `rook --version`

Prints the installed Rook compiler version. Aliases: `rook -v`, `rook version`.

Example:

```sh
rook --version
```

### `rook help`

Prints CLI usage information. Aliases: `rook -h`, `rook --help`.
