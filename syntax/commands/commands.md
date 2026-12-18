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
