# Includes, Bindings, and Modules (`include`, `let`, `set`)

Rook lets you import external `.rk` files or entire folders of `.rk` files, bind them to short names, and invoke them anywhere (including inside loops).

## `include { ... }`

Imports one or more `.rk` files or directories. Paths can be quoted or unquoted, with or without `path=`:

```rook
include {
    path=/home/cachy/rook/hello.rk
    path=/home/cachy/downloads
}
```

- When a directory is given, all `.rk` files in that directory are loaded in alphabetical order.
- Relative paths are resolved relative to the current `.rk` file's directory.
- Circular includes are detected and rejected at compile time.

## `let(name) { include { ... } }`

Groups included files or folders under a name or number (`let(hello)` or `let(1)`):

```rook
let(hello) {
    include { path=/home/cachy/rook/hello.rk }
}

let(mods) {
    include { path=/home/cachy/rook }
}
```

## `set { ... }` and Calling Bindings

Use `set` to bind a `let` entry to a short name:

- Single-file `let`: `set { a = let.hello }`
- Specific file from a folder `let` (full filename with `.rk`): `set { b = let.mods|hello.rk }`
- All `.rk` files from a folder `let`: `set { all = let.mods|* }`

Invoke a bound name by writing it on its own line:

```rook
let(hello) {
    include { path=/home/cachy/rook/hello.rk }
}

set { a = let.hello }

loop(5) {
    a
}
```

## Variable Isolation

Each included `.rk` file compiles with its own isolated variable scope, so variable names inside an included file will not collide with variables in the caller file.
