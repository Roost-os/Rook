# Rook

A lightweight, binary-first OS-handler language for Linux.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/TattvaOrg/Rook/main/install.sh | sh
```

The installer lets you choose between:
1. `rolling` (latest build from `main`)
2. `latest` (latest stable release)

## Quick Start

Create `hello.rk`:

```rook
show: "helloworld"
```

Compile to a standalone Linux binary and run it:

```sh
rook fly hello.rk
./hello
```
