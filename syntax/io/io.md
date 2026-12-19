# Input and Output (`show:` and `take:`)

Rook provides `show:` for writing to standard output (`stdout`) and `take:` for reading from standard input (`stdin`).

## Output (`show:`)

### Printing Text

Wrap text in double quotes (`"..."`) to print a literal string followed by a newline:

```rook
show: "helloworld"
```

Supported escape sequences inside `"..."`:
- `\n` (newline)
- `\t` (tab)
- `\\` (backslash)
- `\"` (double quote)

### Printing Variables

Pass a declared variable name without quotes to print its current value followed by a newline:

```rook
int a = 42
float b = 10.10

show: a
show: b
```

## Input (`take:`)

### Reading into Variables

`take:` reads one line from `stdin`, parses it according to the variable's declared type (`int`, `float`, or `string`), and stores the result in that variable. Spaces around `:` are optional.

```rook
int a
float b
string name

take: a
take :b
take: name

show: a
show: b
show: name
```

- The variable must be declared before calling `take:`.
- Works for both interactive terminal input and piped/redirected input.

### Reading a Dynamic Command

Use `take: 'run()'` to read a shell command line from `stdin`, then run it with `run()`:

```rook
take : 'run()'
run()
```
