#!/usr/bin/env bash
# Run from a verified package on a fresh, dedicated systemd VM.
set -euo pipefail
cd -- "$(dirname -- "$0")"
case "${1:---check}" in
  --check|--install) ;;
  *) echo 'Usage: bash install-linux.sh [--check|--install]' >&2; exit 2 ;;
esac
test "$(uname -s)" = Linux && test "$(uname -m)" = x86_64 || { echo 'Requires Linux amd64.' >&2; exit 1; }
sha256sum --check --quiet SHA256SUMS
if [[ -f /opt/agentgate/agentgate ]]; then
  echo 'AgentGate is already installed. Use the upgrade procedure in linux.md.'
  exit 1
fi
for tool in systemctl useradd getent git bwrap install curl ss; do
  command -v "$tool" >/dev/null || { echo "Missing dependency: $tool" >&2; exit 1; }
done
test -d /run/systemd/system || { echo 'Requires active systemd.' >&2; exit 1; }
test -x /opt/agentgate/codex/bin-root/bin/codex || { echo 'Install the official Codex CLI first. See linux.md.' >&2; exit 1; }
for path in /srv/agentgate/projects /var/lib/agentgate /var/lib/agworker /etc/systemd/system/agentgate*; do
  if [[ -e "$path" || -L "$path" ]]; then
    echo "Existing installation or data at $path. See linux.md for upgrades." >&2
    exit 1
  fi
done
for account in agentgate agworker; do
  if getent passwd "$account" >/dev/null || getent group "$account" >/dev/null; then
    echo "Existing account or group: $account" >&2
    exit 1
  fi
done
if [[ -n "$(ss -H -ltn 'sport = :8787')" ]]; then echo 'Port 8787 is already in use.' >&2; exit 1; fi
available_ram=$(awk '/^MemAvailable:/ {print $2}' /proc/meminfo)
if (( available_ram < 2560*1024 )); then echo 'Allow at least 2560 MiB of available RAM for Codex.' >&2; exit 1; fi
for mount in /opt /var/lib /srv; do
  available=$(df -Pk "$mount" | awk 'END {print $4}')
  if (( available < 1024*1024 )); then echo "Allow at least 1 GiB free under $mount." >&2; exit 1; fi
done
echo 'Preflight passed. Allow extra space for repositories, build tools and agent packages.'
if [[ "${1:---check}" == --check ]]; then exit 0; fi
test "$(id -u)" = 0 || { echo 'Installation requires root privileges.' >&2; exit 1; }
echo 'Creating service accounts and workspace root'
useradd -r -U -m -d /var/lib/agentgate -s /usr/sbin/nologin agentgate
useradd -r -U -m -d /var/lib/agworker -s /usr/sbin/nologin agworker
chmod 700 /var/lib/agentgate /var/lib/agworker
install -d -o agworker -g agentgate -m 2750 /srv/agentgate/projects
echo 'Installing AgentGate and systemd units'
install -m 0755 agentgate /opt/agentgate/agentgate
install -m 0644 deepseek-worker.sh /opt/agentgate/
install -m 0644 agentgate*.service agentgate*.socket /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now agentgate-git.socket agentgate-codex.socket agentgate.service
echo 'Checking server health'
curl --retry 5 --retry-connrefused --max-time 5 -fsS http://127.0.0.1:8787/api/v1/health
echo 'Open a private SSH tunnel and enroll the owner. See linux.md.'
