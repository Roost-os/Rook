# Comments

Rook supports single-line and multi-line comments. Comments are ignored by the compiler and do not appear in the compiled binary.

## Single-line Comments (`//`)

Everything after `//` on the same line is ignored:

```rook
// Print a greeting
show: "helloworld" // inline comment
```

## Multi-line Comments (`/* ... */`)

Everything between `/*` and `*/` is ignored, across one or more lines:

```rook
/*
   This block comment can span
   multiple lines.
*/
show: "done"
```

## Notes

- `#` is not a comment character in Rook.
- Every `/*` must be closed with `*/`, otherwise the compiler reports an unterminated block comment error with line and column numbers.
