# Environment Variables (`get_env:` and `set_env:`)

Rook programs can read and update Linux environment variables at runtime.

## `get_env: KEY --> var`

Reads the value of `KEY` from the process environment into a declared `string` variable (empty string `""` if not set):

```rook
string home
get_env: HOME --> home
show: home
```

## `set_env: KEY = "value"`

Sets or updates `KEY` in the process environment so subsequent `get_env:`, `run:`, `run()`, and `capture:` calls see the new value. Supports string literals, `string` variables, and `--dry`:

```rook
set_env: ROOK_MODE = "fast"

string profile = "prod"
set_env: ROOK_PROFILE = profile

run: 'echo "$ROOK_MODE $ROOK_PROFILE"'
```
