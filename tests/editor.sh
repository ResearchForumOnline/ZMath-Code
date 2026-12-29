#!/usr/bin/env bash
# Run only in an isolated Linux CI job under Xvfb.
set -eu
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]] || exit 2
root="$(pwd)"
tmp="$(mktemp -d)"
mkdir -p "$tmp/code" "$tmp/probe" "$tmp/demo"
printf '%s\n' '{"name":"probe","version":"1.0.0","publisher":"localtest","engines":{"vscode":"^1.90.0"}}' > "$tmp/probe/package.json"
printf '%s\n' 'fn twice(n: i64) -> i64:' '    return n * 2' 'fn main() -> i64:' '    return twice(21)' > "$tmp/demo/sample.zm"
mkdir -p "$tmp/user/User"
printf '%s\n' '{"telemetry.telemetryLevel":"off","extensions.autoUpdate":false,"update.mode":"none","workbench.startupEditor":"none"}' > "$tmp/user/User/settings.json"
curl -fsSL --retry 3 --max-time 150 https://update.code.visualstudio.com/latest/linux-x64/stable -o "$tmp/code.tgz"
tar -xzf "$tmp/code.tgz" -C "$tmp/code" --strip-components=1
opts=("--user-data-dir=$tmp/user" "--extensions-dir=$tmp/extensions")
"$tmp/code/bin/code" "${opts[@]}" --install-extension "$root/dist/zmath-code-0.1.16.vsix"
mkdir -p "$tmp/bin"
ln -s "$ZMATH" "$tmp/bin/zmath"
export PATH="$tmp/bin:$PATH"
zmath version
timeout 120 "$tmp/code/code" "${opts[@]}" --no-sandbox --disable-gpu --disable-workspace-trust --skip-welcome --skip-release-notes --disable-updates --extensionDevelopmentPath="$tmp/probe" --extensionTestsPath="$root/tests/editor.cjs" "$tmp/demo"
