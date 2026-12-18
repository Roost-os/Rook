# Rook Syntax Reference

This document covers the syntax and CLI commands currently implemented in Rook.

## CLI Commands

- `rook fly <file.rk> [-o <output>] [--ir]`
  - Compiles `<file.rk>` into a standalone `x86_64` Linux ELF64 executable (`./<file>` by default, or `<output>` when `-o` is given).
  - `--ir` prints the lowered Intermediate Representation before generating machine code.
- `rook run <file.rk> [--ir]`
  - Compiles `<file.rk>` to a temporary binary, runs it, and removes the temporary binary automatically.
- `rook check <file.rk>`
  - Checks syntax, includes, and variable types without writing a binary.
- `rook --version` (or `rook -v`, `rook version`)
  - Prints the installed Rook compiler version.

## Comments

Single-line comments use `//` and multi-line comments use `/* ... */`:

```rook
// This is a single-line comment

/*
   This is a
   multi-line comment
*/
```

## Variables

Variables must be declared with a type (`int` or `float`) before they are used. An initial value is optional (defaults to `0` for `int` and `0.0` for `float`):

```rook
int a
float b

int count = 10
int neg = -5
float pi = 3.14
```

- `int` stores a 64-bit signed integer.
- `float` stores a 64-bit IEEE-754 floating-point number.

Existing `int` variables can be reassigned with integer values, variables, `+`, `-`, `++`, or `--`:

```rook
a = 20
a = a + 1
a = a - 2
a++
a--
```

## Output (`show:`)

`show:` prints to standard output followed by a newline:

- With quotes, it prints the string literal (`\n`, `\t`, `\\`, and `\"` escapes are supported):

```rook
show: "helloworld"
```

- Without quotes, it prints the current value of a declared `int` or `float` variable:

```rook
int x = 42
show: x
```

## Input (`take:`)

`take:` reads one line from standard input (`stdin`), parses it according to the variable's declared type (`int` or `float`), and stores the value in that variable. Spaces around `:` are optional.

```rook
int a
float b

take: a
take :b

show: a
show: b
```

## Loops

### Repeat Loop (`loop(n)`)

Repeats the block `n` times, where `n` can be an integer literal or an `int` variable. Supports `take:`, `show:`, assignments, and nested loops inside `{ ... }`:

```rook
int n
int val
take: n

loop(n) {
    take: val
    show: val
}
```

### `for`

C/C++ style `for (init; cond; step) { ... }` loop:

```rook
for (int i = 0; i < 5; i++) {
    show: i
}

for (int j = 5; j > 0; j--) {
    show: j
}
```

### `while`

Repeats the block while the integer comparison (`<`, `<=`, `>`, `>=`, `==`, `!=`) is true:

```rook
int w = 3
while (w > 0) {
    show: w
    w--
}
```

### `do ... while`

Executes the block at least once, then repeats while the integer comparison is true:

```rook
int d = 0
do {
    show: d
    d++
} while (d < 3);
```

## Includes and Bindings (`include`, `let`, `set`)

Rook lets you import `.rk` files or folders of `.rk` files and bind them to short names so you can run them anywhere, including inside loops. Each included file keeps its own isolated variable scope.

### `include { ... }`

Imports one or more `.rk` files or directories. Paths can be quoted or unquoted, with or without `path=`:

```rook
include {
    path=/home/cachy/rook/hello.rk
    path=/home/cachy/downloads
}
```

When a directory is given, all `.rk` files inside that directory are loaded in alphabetical order.

### `let(name) { include { ... } }`

Groups included files or folders under a name or number (`let(hello)` or `let(1)`):

```rook
let(hello) {
    include { path=/home/cachy/rook/hello.rk }
}

let(mods) {
    include { path=/home/cachy/rook }
}
```

### `set { ... }` and Running Bindings

Use `set` to bind a `let` entry (or a specific file inside a folder using `|filename.rk`) to a short name, then run it by writing that name as a statement:

```rook
// Bind a single-file let
set { a = let.hello }

// Bind a specific file from a folder let (full filename with .rk)
set { b = let.mods|hello.rk }

// Bind all .rk files from a folder let
set { all = let.mods|* }

// Run `a` 5 times inside a loop
loop(5) {
    a
}
```

## Conditionals (`if`, `else if`, `else`)

Supports integer comparisons (`<`, `<=`, `>`, `>=`, `==`, `!=`) with `if`, optional `else if` chains, and optional `else`:

```rook
int a
take: a

if (a < 0) {
    show: "negative"
} else if (a == 0) {
    show: "zero"
} else {
    show: "positive"
}
```

## Running CLI Commands (`run:` and `run()`)

Commands use single quotes (`'...'`) and execute via `/bin/sh -c` using direct Linux syscalls (`fork`, `execve`, `wait4`):

- Static command: `run: 'uname -a'` or `run('ls -la')`
- Dynamic command from user input: `take: 'run()'` reads a command from `stdin`, and `run()` executes it.

```rook
run: 'uname -a'
run('ls -la')

loop(3) {
    take : 'run()'
    run()
}
```
