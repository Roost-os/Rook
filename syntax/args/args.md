# CLI Arguments (`argc` and `arg(n)`)

Compiled Rook binaries can read command-line arguments passed at runtime.

## `argc`

`argc` is a built-in `int` variable containing the number of user arguments passed to the binary (excluding the program name and `--dry`):

```rook
show: argc
when (argc == 0) --> exit: 1
```

## `arg(n) --> var` and `string var = arg(n)`

Use `arg(n)` to read an argument into a `string` variable:

- `arg(0)` is the program name (`argv[0]`).
- `arg(1)` through `arg(argc)` are the user arguments (skipping `--dry`).
- If `n` is out of range, the result is an empty string `""`.
- `n` can be an integer literal or an `int` variable.

```rook
string prog = arg(0)
string cmd = arg(1)

string second
arg(2) --> second

show: prog
show: cmd
show: second
```
