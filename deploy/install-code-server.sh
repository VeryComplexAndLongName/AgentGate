#!/usr/bin/env bash
# Run from the verified AgentGate release on the selected Linux host.
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
umask 022
cd -- "$(dirname -- "$0")"
action=${1:---check}
root=${2:-/srv/agentgate/projects}
target=/opt/agentgate/code-server
version=4.151.0
checksum=91df6a8166151ff511b353a9e6b55eb07ac510c72f22d1ec2b6283e97a3bdd1a
units=/etc/systemd/system
prefix=agentgate-editor
case "$action" in
  --check|--install|--remove) ;;
  *) echo 'Usage: install-code-server.sh --check|--install|--remove [workspace root]' >&2; exit 2 ;;
esac
[[ $# -le 2 && $(uname -s) = Linux && $(uname -m) = x86_64 ]]
[[ "$root" =~ ^/srv/[a-zA-Z0-9_-]+(/[a-zA-Z0-9_-]+)*$ && $(realpath -m "$root") = "$root" ]]
[[ -d /opt/agentgate && ! -L /opt/agentgate && $(stat -c %u /opt/agentgate) = 0 ]] ||
  { echo 'Expected a root-owned /opt/agentgate directory.' >&2; exit 1; }
[[ -d /run/systemd/system ]]
if [[ "$action" != --check ]]; then
  [[ $(id -u) = 0 ]] || { echo 'Run as root.' >&2; exit 1; }
  exec 9</opt/agentgate
  flock -n 9
fi
if [[ "$action" = --remove ]]; then
  [[ -d "$target" && ! -L "$target" && -f "$target/.agentgate-managed" && ! -L "$target/.agentgate-managed" && $(stat -c %u "$target") = 0 ]] ||
    { echo 'No managed code-server installation.' >&2; exit 1; }
  systemctl disable --now "$prefix-owner.socket" "$prefix-developer.socket"
  systemctl stop "$prefix-owner@*.service" "$prefix-developer@*.service"
  for role in owner developer; do
    rm -f -- "$units/$prefix-$role.socket" "$units/$prefix-$role@.service"
  done
  systemctl daemon-reload
  rm -rf -- "$target"
  echo 'Removed the managed editor. Projects and AgentGate data are preserved.'
  exit 0
fi
[[ ! -e "$target" && ! -L "$target" ]] || { echo 'Existing editor directory. Preserve it.' >&2; exit 1; }
for role in owner developer; do
  for unit in "$units/$prefix-$role.socket" "$units/$prefix-$role@.service"; do
    [[ ! -e "$unit" && ! -L "$unit" ]] || { echo "Existing unit: $unit" >&2; exit 1; }
  done
done
for tool in /usr/bin/bwrap curl tar sha256sum systemctl; do
  command -v "$tool" >/dev/null
done
available=$(df -Pk /opt/agentgate | awk 'END {print $4}')
(( available >= 1024*1024 )) || { echo 'Allow 1 GiB for download and extraction.' >&2; exit 1; }
echo "code-server $version requires 1 GiB free and outbound HTTPS to GitHub during installation."
if [[ "$action" = --check ]]; then exit 0; fi
[[ -x /opt/agentgate/agentgate && -d "$root" && -d /var/lib/agentgate ]] ||
  { echo 'Check the installed server, data path and workspace root.' >&2; exit 1; }
[[ $(stat -c %u /var/lib/agentgate) = "$(id -u agentgate)" && ! -L /var/lib/agentgate/developers ]]

systemctl is-active --quiet agentgate.service
[[ $(/opt/agentgate/agentgate -version) = "$(./agentgate -version)" ]] ||
  { echo 'Use the release matching the installed AgentGate binary.' >&2; exit 1; }
for user in agentgate agworker; do
  runuser -u "$user" -- /usr/bin/bwrap --unshare-all --unshare-user --cap-drop ALL \
    --ro-bind /usr /usr --symlink usr/lib /lib --symlink usr/lib64 /lib64 --dev /dev --proc /proc /usr/bin/true
done
stage=$(mktemp -d /opt/agentgate/.editor-XXXXXXXX)
installed=0
cleanup() {
  if [[ $installed = 1 ]]; then
    systemctl disable --now "$prefix-owner.socket" "$prefix-developer.socket" || true
    rm -f -- "$units/$prefix-owner.socket" "$units/$prefix-developer.socket" "$units/$prefix-owner@.service" "$units/$prefix-developer@.service"
    systemctl daemon-reload || true
    rm -rf -- "$target"
  fi
  rm -rf -- "$stage"
}
trap cleanup EXIT
curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 --max-time 300 \
  "https://github.com/coder/code-server/releases/download/v$version/code-server-$version-linux-amd64.tar.gz" -o "$stage/archive"
echo "$checksum  $stage/archive" | sha256sum -c
mkdir "$stage/runtime"
tar -xzf "$stage/archive" --no-same-owner --no-same-permissions --strip-components=1 -C "$stage/runtime"
rm -f -- "$stage/archive"
test -x "$stage/runtime/bin/code-server"
HOME="$stage" XDG_CONFIG_HOME="$stage/config" "$stage/runtime/bin/code-server" --version
echo "$version" > "$stage/runtime/.agentgate-managed"
chmod 0755 "$stage/runtime"
for role in owner developer; do
  user=agworker
  folder=$root
  hidden=/var/lib/agentgate
  if [[ $role = developer ]]; then
    user=agentgate
    folder=/var/lib/agentgate/developers
    hidden=/var/lib/agworker
    if [[ ! -d "$folder" ]]; then install -d -o agentgate -g agentgate -m 0700 "$folder"; fi
  fi
  sed "s|@ROLE@|$role|g" editor.socket > "$stage/$prefix-$role.socket"
  sed -e "s|@ROLE@|$role|g" -e "s|@USER@|$user|g" -e "s|@ROOT@|$folder|g" -e "s|@HIDDEN@|$hidden|g" \
    editor@.service > "$stage/$prefix-$role@.service"
done
mv -T -n "$stage/runtime" "$target"
[[ ! -e "$stage/runtime" ]]
installed=1
install -m 0644 "$stage"/agentgate-editor-* "$units/"
systemctl daemon-reload
systemctl enable --now "$prefix-owner.socket" "$prefix-developer.socket"
installed=0
echo 'Editor ready. Forward 127.0.0.2:8787 to 127.0.0.1:8787 over SSH and refresh AgentGate.'
