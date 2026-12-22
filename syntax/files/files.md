# File Operations (`create:`, `write()`, `edit:`, `delete:`, `link:`)

Rook provides native file handlers backed by direct Linux syscalls (`mkdirat`, `openat`, `write`, `close`, `unlinkat`, `symlinkat`). They work with `set` bindings (`set { a = let.hello }` or `set { a = let.mods|hello.rk }`) and `string` variables.

## `create:`

Creates an empty file at the given path and automatically creates any missing parent directories:

```rook
create: /home/cachy/rook-test/features.txt
create: "/home/cachy/rook-test/notes.txt"

string p = "/home/cachy/rook-test/from_var.txt"
create: p
```

## `write(target) { ... }`

Replaces the entire contents of `target` (overwrites existing text). You can write raw text, quoted text, or a `string` variable:

```rook
let(hello) {
    include { path=/home/cachy/rook/hello.rk }
}
set { a = let.hello }

write(a) {hello world}

string p = "/home/cachy/rook-test/notes.txt"
string msg = "hello from string"
write(p) {msg}
```

## `edit: target --> write(target) { ... }`

Appends content to the end of `target` without overwriting existing content:

```rook
edit: a --> write(a) {added at end}

edit: p --> write(p) {
    "appended line"
}
```

## `delete:`

Deletes the file referenced by a `set` binding, `string` variable, or path:

```rook
delete: a
delete: p
delete: /home/cachy/rook-test/features.txt
```

## `link: source -> destination`

Creates a symbolic link at `destination` pointing to `source` using `symlinkat`. Both `source` and `destination` accept literal paths, `string` variables, or `set` bindings. If `destination` already exists, `link:` prints an error and exits with code `1` without overwriting it:

```rook
link: /etc/rook/config.rk -> /home/cachy/rook-test/config.rk

string src = "/home/cachy/rook-test/target.rk"
string dst = "/home/cachy/rook-test/my_link.rk"
link: src -> dst
link: a -> /home/cachy/rook-test/alias.rk
```
