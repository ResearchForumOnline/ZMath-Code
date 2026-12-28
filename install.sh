#!/bin/sh
# Per-user ZMath Code installation, no sudo and no changes to shell startup files.
set -eu
version=0.1.11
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
prior=$(readlink "$dest/bin/zmath" 2>/dev/null || true)
if [ -e "$dest/bin/zmath" ] || [ -L "$dest/bin/zmath" ]; then
 case "$prior" in
   "$target/zmath") ;;
   "$dest/share/zmath-code/"0.1.*/zmath)
       # Only redirect the canonical numeric path of an older 0.1.x install.
       # Reject nested paths, leading zeros and later versions.
       old=${prior#"$dest/share/zmath-code/0.1."}
       old=${old%/zmath}
       case "$old" in
         ''|*[!0-9]*|0?*) echo "Unrecognised ZMath link. Choose ZMATH_PREFIX." >&2; exit 1 ;;
       esac
       [ "$old" -lt "${version##*.}" ] || { echo "Existing zmath is newer. Choose ZMATH_PREFIX." >&2; exit 1; }
       ;;
   *) echo "Existing zmath found. Choose ZMATH_PREFIX." >&2; exit 1 ;;
 esac
fi
if [ ! -x "$tmp/$label/zmath-run" ]; then echo "Missing offline runner" >&2; exit 1; fi
if [ -e "$target" ]; then
 cmp "$target/zmath" "$tmp/$label/zmath" || exit 1
 cmp "$target/zmath-run" "$tmp/$label/zmath-run" || exit 1
else mv "$tmp/$label" "$target"; fi
if [ "$prior" != "$target/zmath" ]; then
 if [ -n "$prior" ]; then
  linkdir=$(mktemp -d "$dest/bin/.zmath-upgrade.XXXXXX")
  ln -s "$target/zmath" "$linkdir/zmath"
  mv -f "$linkdir/zmath" "$dest/bin/zmath"
  rmdir "$linkdir"
 else ln -s "$target/zmath" "$dest/bin/zmath"; fi
fi
# Never replace a third-party runner or redirect another version.
runner="$dest/bin/zmath-run"
if [ ! -e "$runner" ] && [ ! -L "$runner" ]; then
 ln -s "$target/zmath-run" "$runner"
elif [ "$(readlink "$runner" 2>/dev/null || true)" != "$target/zmath-run" ]; then
 printf 'Existing zmath-run left alone. Use %s/zmath-run for this version.\n' "$target"
fi
"$target/zmath-run" --version
"$dest/bin/zmath" version
printf 'Ready. Run %s/bin/zmath studio\n' "$dest"
case ":$PATH:" in *":$dest/bin:"*) ;; *) printf 'To use zmath by name run\nexport PATH="%s/bin:$PATH"\n' "$dest" ;; esac
