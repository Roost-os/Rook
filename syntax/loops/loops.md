# Loops

Rook supports four loop constructs: `loop(n)`, `for`, `while`, and `do ... while`.

## 1. Repeat Loop (`loop(n)`)

Repeats a block `n` times, where `n` can be an integer literal or an `int` variable.

```rook
// Fixed count
loop(3) {
    show: "hello"
}

// Dynamic count from user input
int n
take: n
loop(n) {
    show: "step"
}
```

- If `n` is `0` or negative, the loop body runs `0` times.
- Works with `show:`, `take:`, `run:`, `if`, nested loops, and bound `set` modules inside `{ ... }`.

## 2. `for` Loop

Uses standard C/C++ style `for (init; cond; step) { ... }`:

```rook
for (int i = 0; i < 5; i++) {
    show: i
}

for (int j = 5; j > 0; j--) {
    show: j
}
```

- `init`: declares a loop variable (such as `int i = 0`) or assigns an existing `int` variable.
- `cond`: checked before each iteration using `<`, `<=`, `>`, `>=`, `==`, or `!=`.
- `step`: runs after each iteration (such as `i++`, `i--`, or `i = i + 2`).
- Two separate `for` loops can both declare `int i` without conflict.

## 3. `while` Loop

Checks the condition before each iteration and repeats while it is true:

```rook
int w = 3
while (w > 0) {
    show: w
    w--
}
```

- Parentheses around the condition are optional (`while w > 0 { ... }` also works).
- If the condition is false at the start, the body does not run.

## 4. `do ... while` Loop

Runs the body at least once, then checks the condition after each iteration:

```rook
int d = 0
do {
    show: d
    d++
} while (d < 3);
```

- The trailing `;` after `while (cond)` is optional.
- Even if the condition is initially false, the body runs once.

## `break` and `continue`

Use `break` to exit a loop early, and `continue` to skip to the next iteration (works in `loop(n)`, `for`, `while`, and `do ... while`):

```rook
for (int i = 0; i < 6; i++) {
    if (i == 1) {
        continue
    }
    if (i == 4) {
        break
    }
    show: i
}
```
