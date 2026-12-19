# Conditionals (`if`, `else if`, `else`)

Rook supports conditional branching with `if`, optional `else if` chains, and an optional `else` block.

## Syntax

```rook
int a
take: a

if (a < 0) {
    show: "negative"
} else if (a == 0) {
    show: "zero"
} else {
    show: "positive"
}
```

## Supported Comparison Operators

- `<` (less than)
- `<=` (less than or equal)
- `>` (greater than)
- `>=` (greater than or equal)
- `==` (equal)
- `!=` (not equal)

## Notes

- Comparisons operate on `int` or `float` variables and numeric literals.
- You can chain as many `else if` branches as needed.
- `if` blocks can be nested and used inside any loop (`loop(n)`, `for`, `while`, `do ... while`).
