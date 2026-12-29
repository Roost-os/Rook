# Running CLI Commands (`run:` and `run()`)

Rook can run Linux shell commands directly from compiled binaries using raw Linux syscalls (`fork`, `execve` via `/bin/sh -c`, and `wait4`), inheriting the user's environment (`PATH`, `HOME`, etc.).

## Static Commands

Use single quotes (`'...'`) for command strings:

```rook
run: 'uname -a'
run('ls -la')
```

- Both `run: '...'` and `run('...')` execute the command and wait for it to finish before continuing.

## Dynamic Commands (`take: 'run()'` and `run()`)

To read a command from user input (`stdin`) at runtime and execute it:

```rook
take : 'run()'
run()
```

### Example in a Loop

```rook
int n
take: n

loop(n) {
    take : 'run()'
    run()
}
```

- If the entered command line is empty, `run()` skips execution safely.

## Capturing Command Output (`capture:`)

Use `capture: '<cmd>' --> <var>` (or a `string` variable for `<cmd>`) to run a command and store its stdout (up to 255 bytes, with trailing newlines stripped) into a declared `string` variable:

```rook
string kernel
capture: 'uname -r' --> kernel
show: kernel

string cmd = "whoami"
string user
capture: cmd --> user
show: user
```

- Also updates `status` with the command's exit code.
- Supports `--dry` (prints `[dry-run] capture <cmd>` and skips execution).

## Exiting Early (`exit:`)

Use `exit: <code>` (a literal integer or `int` variable such as `status`) to stop the program immediately with that exit code:

```rook
when (!is_root()) --> exit: 1

run: 'false'
when (status != 0) --> exit: status
```

## Sleeping (`sleep:`)

Use `sleep: <seconds>` (a literal integer or `int` variable) to pause execution for that many seconds using `nanosleep`. Non-positive values return immediately, and `--dry` prints `[dry-run] sleep <seconds>` without pausing:

```rook
sleep: 2

int delay = 5
sleep: delay
```
