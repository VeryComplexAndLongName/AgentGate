#!/usr/bin/env bash
# Install the pinned tools separately from project dependencies.
set -euo pipefail
umask 022
target=/opt/agentgate/workbench
export PATH=/opt/agentgate/node/bin:/usr/bin:/bin
case "${1:---check}" in
  --check|--install) ;;
  *) echo 'Usage: bash install-workbench.sh [--check|--install]' >&2; exit 2 ;;
esac
test "$(uname -s)" = Linux && test "$(uname -m)" = x86_64 || { echo 'Requires Linux amd64.' >&2; exit 1; }
test -d /opt/agentgate && test ! -L /opt/agentgate && test ! -e "$target" && test ! -L "$target" || { echo 'Check the installation directory. Preserve the existing runtime.' >&2; exit 1; }
for tool in /usr/bin/bwrap /opt/agentgate/node/bin/node /opt/agentgate/node/bin/npm; do
  test -x "$tool" || { echo "Missing dependency: $tool" >&2; exit 1; }
done
available=$(df -Pk /opt/agentgate | awk 'END {print $4}')
(( available >= 1024*1024 )) || { echo 'Allow at least 1 GiB for tools, cache and extraction.' >&2; exit 1; }
echo 'Preflight passed. Dependencies and temporary files may require additional storage.'
if [[ "${1:---check}" == --check ]]; then exit 0; fi
test "$(id -u)" = 0 || { echo 'Installation requires root privileges.' >&2; exit 1; }
stage=$(mktemp -d /opt/agentgate/.workbench-XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
cd "$stage"
echo 'Installing OpenSpec and Workbench CLI'
npm install --ignore-scripts --no-audit --no-fund --save-exact --cache "$stage/cache" --prefix "$stage/runtime" @fission-ai/openspec@2.4.1 @openspec-ui/cli@0.36.0
for tool in openspec openspec-ui-cli; do
  test -x "runtime/node_modules/.bin/$tool"
  "runtime/node_modules/.bin/$tool" --help >/dev/null
done
chmod 0755 runtime
mv -T -n runtime "$target"
test ! -e runtime || { echo 'Installation target changed.' >&2; exit 1; }
echo 'Workbench ready. Check Resources in AgentGate.'
