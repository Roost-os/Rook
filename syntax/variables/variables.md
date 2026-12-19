# Variables

Variables in Rook must be declared with a type before they are used.

## Types

- `int`: 64-bit signed integer.
- `float`: 64-bit IEEE-754 floating-point number.
- `string`: text string (up to 255 bytes).

## Declaration

You can declare a variable with an initial value, or without one (defaults to `0` for `int`, `0.0` for `float`, and `""` for `string`):

```rook
// With initial values
int count = 10
int neg = -5
float pi = 3.14
string osname = "roost"

// Without initial values (defaults to 0, 0.0, and "")
int a
float b
string cmd
```

## Reassignment and Updates (`int`)

Declared `int` variables can be updated using `=`, `+`, `-`, `++`, and `--`:

```rook
int x = 10
x = 25
x = x + 5
x = x - 2
x++
x--
show: x
```

## Scope Rules

- Redeclaring the same variable name in the same file produces a compile error.
- Loop-scoped `for (int i = 0; ...)` variables can reuse the same loop variable name across separate `for` loops.
- Files loaded via `include` / `let` / `set` have their own isolated variable scope.
