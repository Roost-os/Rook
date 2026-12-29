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

## Reassignment and Math (`int` and `float`)

Declared `int` variables can be updated using `=`, `+`, `-`, `*`, `/`, `%`, `++`, and `--`. Declared `float` variables support `=`, `+`, `-`, `*`, and `/`:

```rook
int x = 10
x = x * 2
x = x / 4
x = x % 3
x++
x--
show: x

float f = 1.5
f = f + 2.5
f = f * 2.0
show: f
```

## String Interpolation

Inside double-quoted strings (`"..."`), `{var}` embeds the value of any declared `int`, `float`, or `string` variable.

```rook
string name = "roost"
int count = 3
float ver = 1.5

show: "os={name}, count={count}, ver={ver}"
```

Interpolation works in:
- `show: "hello {name}"`
- `write(target) { "hello {name}" }` and `edit(target) { "hello {name}" }`
- `set_env: KEY = "prefix-{name}"`

Notes:
- Use `\{` or `\}` to print literal braces inside `"..."`.
- Single-quoted strings (`'...'`) do not interpolate `{var}` and keep text literal.
- Referencing an undeclared variable inside `{var}` produces a compile error.

## Scope Rules

- Redeclaring the same variable name in the same file produces a compile error.
- Loop-scoped `for (int i = 0; ...)` variables can reuse the same loop variable name across separate `for` loops.
- Files loaded via `include` / `let` / `set` have their own isolated variable scope.
