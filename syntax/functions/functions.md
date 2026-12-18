# Functions (`func`)

Functions let you define a reusable block of Rook statements once and invoke it multiple times.

## Defining a Function

Define a function using `func <name> { ... }` (or `func <name>() { ... }`):

```rook
func cli {
    take: 'run()'
    run()
}
```

## Direct Call (`cli()` and `take: cli()`)

Call the function directly by name (`cli()` or `cli`), or invoke it with `take: cli()`:

```rook
show: "enter a command"
cli()

show: "enter another command"
take: cli()
```

## Binding with `take: a.cli()` and Loops

When you bind a function with `take: <alias>.<func>()`, Rook runs the `take:` input step **once**, stores the input in a dedicated buffer for `<alias>`, and lets you run `<alias>` repeatedly (for example inside `loop(2) { a }`):

```rook
func cli {
    take: 'run()'
    run()
}

show: "enter a command"
take: a.cli()

loop(2) {
    a
}
```

If the user enters `ls`, `ls` runs 2 times.
