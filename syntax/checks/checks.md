# OS State Checks

Rook provides built-in OS state checks so scripts can verify file presence, command exit codes, and root privileges before changing the system.

## `exists(a)` and `!exists(a)`

Checks whether a file or directory exists on disk.

- `a` can be a `set` binding from `let`/`include` or a `string` variable.
- `exists(a)` is true when the path exists.
- `!exists(a)` is true when the path does not exist.
- Supported in `if`, `else if`, `while`, and `do ... while` conditions.

Example:

```rook
let(cfg) {
    include { path=/tmp/app.rk }
}
set { a = let.cfg }

if (!exists(a)) {
    create: /tmp/app.rk
    write(a) {show: "initialized"}
}

string p = "/tmp/app.rk"
if (exists(p)) {
    show: "config ready"
}
```

## `status`

`status` is a built-in `int` variable that holds the exit code of the last `run:` or `run()` command.

- Starts at `0` when the program begins.
- Updated automatically after every `run:` or `run()` call (`0` means success, non-zero means failure).
- Can be printed with `show: status` or compared in conditions like `if (status != 0)`.

Example:

```rook
run: 'ls /tmp'
if (status == 0) {
    show: "command succeeded"
} else {
    show: status
}
```

## `is_root()` and `!is_root()`

Checks whether the program is running as the `root` user (effective UID `0`).

- `is_root()` is true when running as root.
- `!is_root()` is true when running as a non-root user.
- Supported in `if`, `else if`, `while`, and `do ... while` conditions.

Example:

```rook
if (!is_root()) {
    show: "run as root to apply system changes"
} else {
    show: "running as root"
}
```

## `contains(target, text)` and `!contains(target, text)`

Checks whether a file contains a given substring (reads up to 4096 bytes).

- `target` can be a file path, `string` variable, or `set` binding.
- `text` can be a string literal (`"..."` / `'...'`) or a `string` variable.
- Returns false if the file does not exist.
- Supported in `if`, `else if`, `while`, `do ... while`, and `when (...)`.

Example:

```rook
if (contains(/etc/os-release, "Linux")) {
    show: "linux detected"
}

string cfg = "/tmp/app.conf"
string want = "enabled=true"
when (!contains(cfg, want)) --> show: "not enabled"
```

## `has_cmd(cmd)` and `!has_cmd(cmd)`

Checks whether a command is executable on `PATH` (or at an explicit path containing `/`).

- `cmd` can be a string literal (`"git"`, `'curl'`) or a `string` variable.
- Supported in `if`, `else if`, `while`, `do ... while`, and `when (...)`.

Example:

```rook
if (has_cmd("git")) {
    show: "git available"
}

string tool = "docker"
when (!has_cmd(tool)) --> show: "missing docker"
```
