# File Operations (`create:`, `write()`, `edit:`, `delete:`)

Rook provides native file handlers backed by direct Linux syscalls (`mkdirat`, `openat`, `write`, `close`, `unlinkat`). They work with `set` bindings (`set { a = let.hello }` or `set { a = let.mods|hello.rk }`) and `string` variables.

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
