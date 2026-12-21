#!/bin/sh
# Per-user ZMath Code installation, no sudo and no changes to shell startup files.
set -eu
version=0.1.0
case "$(uname -s)" in
 Linux) system=linux ;;
 Darwin) system=darwin ;;
 *) echo "Use install.ps1 on Windows" >&2; exit 1 ;;
esac
case "$(uname -m)" in
 x86_64|amd64) arch=amd64 ;;
 aarch64|arm64) arch=arm64 ;;
 *) echo 'Requires an x64 or ARM64 processor' >&2; exit 1 ;;
esac
label="zmath-$version-$system-$arch"
name="$label.tar.gz"
url="https://github.com/ResearchForumOnline/ZMath-Code/releases/download/v$version"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
dest=${ZMATH_PREFIX:-"$HOME/.local"}
for item in "$name" SHA256SUMS.txt; do
 if [ -n "${ZMATH_ARCHIVE_DIR:-}" ]; then cp "$ZMATH_ARCHIVE_DIR/$item" "$tmp/$item"
 else curl -fLsS --proto '=https' --proto-redir '=https' "$url/$item" -o "$tmp/$item"; fi
done
if command -v sha256sum >/dev/null; then digest=$(sha256sum "$tmp/$name" | cut -d ' ' -f 1)
else digest=$(shasum -a 256 "$tmp/$name" | cut -d ' ' -f 1); fi
grep -Fqx "$digest  $name" "$tmp/SHA256SUMS.txt" || { echo 'Checksum failed' >&2; exit 1; }
tar -xzf "$tmp/$name" -C "$tmp"
target="$dest/share/zmath-code/$version"
mkdir -p "$dest/bin" "$dest/share/zmath-code"
if [ -e "$dest/bin/zmath" ] || [ -L "$dest/bin/zmath" ]; then
 test "$(readlink "$dest/bin/zmath" || true)" = "$target/zmath" || { echo "Existing zmath found. Choose ZMATH_PREFIX." >&2; exit 1; }
fi
if [ -e "$target" ]; then cmp "$target/zmath" "$tmp/$label/zmath" || exit 1
else mv "$tmp/$label" "$target"; fi
if [ ! -L "$dest/bin/zmath" ]; then ln -s "$target/zmath" "$dest/bin/zmath"; fi
"$dest/bin/zmath" version
printf 'Ready. Run %s/bin/zmath studio\n' "$dest"
case ":$PATH:" in *":$dest/bin:"*) ;; *) printf 'To use zmath by name run\nexport PATH="%s/bin:$PATH"\n' "$dest" ;; esac
