#!/usr/bin/env sh
set -eu

REPO="TattvaOrg/Rook"
BIN_NAME="rook-linux-amd64"
SUM_NAME="rook-linux-amd64.sha256"

arch=$(uname -m)
os=$(uname -s)
if [ "$os" != "Linux" ] || [ "$arch" != "x86_64" ]; then
    printf "Unsupported platform: %s %s (requires Linux x86_64)\n" "$os" "$arch" >&2
    exit 1
fi

for cmd in curl sha256sum mktemp install; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        printf "Missing required tool: %s\n" "$cmd" >&2
        exit 1
    fi
done

channel="${ROOK_CHANNEL:-}"
if [ -z "$channel" ]; then
    printf "Select release channel:\n"
    printf "1) rolling (main branch)\n"
    printf "2) latest (latest release)\n"
    printf "Choice [1]: "
    if [ -r /dev/tty ]; then
        read -r choice </dev/tty || choice="1"
    else
        choice="1"
    fi
    case "${choice:-1}" in
        1|rolling|main) channel="rolling" ;;
        2|latest|release) channel="latest" ;;
        *)
            printf "Invalid choice: %s\n" "$choice" >&2
            exit 1
            ;;
    esac
fi

if [ "$channel" = "rolling" ]; then
    printf "You chose main branch to install.\n"
    base_url="https://github.com/${REPO}/releases/download/rolling"
elif [ "$channel" = "latest" ]; then
    printf "You chose latest release to install.\n"
    base_url="https://github.com/${REPO}/releases/latest/download"
else
    printf "Invalid channel: %s\n" "$channel" >&2
    exit 1
fi

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT

printf "Downloading rook (%s)...\n" "$channel"
curl -fsSL "${base_url}/${BIN_NAME}" -o "${tmpdir}/${BIN_NAME}"
curl -fsSL "${base_url}/${SUM_NAME}" -o "${tmpdir}/${SUM_NAME}"

printf "Verifying checksum...\n"
(cd "$tmpdir" && sha256sum -c "$SUM_NAME" >/dev/null)

if [ "$(id -u)" -eq 0 ]; then
    dest="/usr/local/bin/rook"
elif [ -w "/usr/local/bin" ]; then
    dest="/usr/local/bin/rook"
else
    mkdir -p "${HOME}/.local/bin"
    dest="${HOME}/.local/bin/rook"
fi

existing=$(command -v rook 2>/dev/null || true)
if [ -n "$existing" ] && [ -e "$existing" ]; then
    printf "Found existing rook at %s, removing older version...\n" "$existing"
    if [ -w "$(dirname "$existing")" ]; then
        rm -f "$existing"
    else
        printf "Cannot remove %s without elevated permissions; installing to %s instead.\n" "$existing" "$dest"
    fi
fi

if [ -e "$dest" ]; then
    rm -f "$dest"
fi

install -m 0755 "${tmpdir}/${BIN_NAME}" "$dest"
printf "Installed rook to %s\n" "$dest"
"$dest" --version || true

case ":${PATH}:" in
    *:"$(dirname "$dest")":*) ;;
    *) printf "Add %s to PATH to run rook from anywhere.\n" "$(dirname "$dest")" ;;
esac
