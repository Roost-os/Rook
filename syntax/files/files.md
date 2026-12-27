# File Operations (`create:`, `write()`, `edit:`, `delete:`, `link:`, `copy:`, `move:`, `mkdir:`, `rmdir:`)

Rook provides native file handlers backed by direct Linux syscalls (`mkdirat`, `openat`, `read`, `write`, `close`, `unlinkat`, `symlinkat`, `renameat`). They work with `set` bindings (`set { a = let.hello }` or `set { a = let.mods|hello.rk }`) and `string` variables.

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

## `link: source --> destination`

Creates a symbolic link at `destination` pointing to `source` using `symlinkat`. Both `source` and `destination` accept literal paths, `string` variables, or `set` bindings. If `destination` already exists, `link:` prints an error and exits with code `1` without overwriting it:

```rook
link: /etc/rook/config.rk --> /home/cachy/rook-test/config.rk

string src = "/home/cachy/rook-test/target.rk"
string dst = "/home/cachy/rook-test/my_link.rk"
link: src --> dst
link: a --> /home/cachy/rook-test/alias.rk
```

## `copy: source --> destination overwrite|append`

Copies `source` to `destination`. You must specify `overwrite` (replaces `destination`) or `append` (adds `source` contents to the end of `destination`):

```rook
copy: /tmp/a.rk --> /tmp/b.rk overwrite
copy: src --> dst append
```

## `move: source --> destination overwrite|append`

Moves `source` to `destination`. With `overwrite`, replaces `destination` and removes `source`. With `append`, adds `source` contents to the end of `destination` and removes `source`:

```rook
move: /tmp/a.rk --> /tmp/b.rk overwrite
move: src --> dst append
```

## `mkdir:`

Creates a directory and any missing parent directories automatically (like `mkdir -p`). Supports literal paths, `string` variables, `set` bindings, and `--dry`:

```rook
mkdir: /tmp/rook/app/config
string d = "/tmp/rook/logs"
mkdir: d
```

## `rmdir:`

Removes an empty directory, or use `rmdir: -r` to remove a directory and all its contents recursively. Supports literal paths, `string` variables, `set` bindings, and `--dry`:

```rook
rmdir: /tmp/rook/empty_dir
rmdir: -r /tmp/rook/app
```
