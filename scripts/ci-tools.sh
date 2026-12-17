#!/usr/bin/env bash
# Source this file in a Linux x64 build container with a trusted package volume.
set -euo pipefail

cache=/ci-cache/agentgate
dist="$cache/dist"
mkdir -p "$dist"
tools=$(mktemp -d)
chmod 755 "$tools"
export GOMODCACHE="$cache/go-mod" GOCACHE="$cache/go-build" GOTOOLCHAIN=local
export npm_config_cache="$cache/npm" npm_config_prefer_offline=true

get_archive() {
  local url="$1" digest="$2" file="$dist/${1##*/}" tmp
  if [[ -f "$file" ]] && echo "$digest  $file" | sha256sum --check --status; then
    echo "Cache hit: ${file##*/} (SHA-256 verified)"
    return
  fi
  tmp=$(mktemp "$dist/.download.XXXXXXXX")
  echo "Fetching ${file##*/}"
  if ! curl -fsSL --retry 3 --max-time 300 "$url" -o "$tmp" ||
      ! echo "$digest  $tmp" | sha256sum --check --status; then
    rm -f -- "$tmp"
    echo "Could not verify ${file##*/}" >&2
    exit 1
  fi
  mv -f -- "$tmp" "$file"
}

go_archive=go1.27.5.linux-amd64.tar.gz
node_archive=node-v24.21.0-linux-x64.tar.gz
get_archive "https://dl.google.com/go/$go_archive" 174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
get_archive "https://nodejs.org/dist/v24.21.0/$node_archive" 6e1db87ef58b8819e5d5402eff1536491b18edd8eb7bee5ef7897876e88dc5ff
tar xzf "$dist/$go_archive" -C "$tools"
tar xzf "$dist/$node_archive" -C "$tools"
export PATH="$tools/go/bin:$tools/node-v24.21.0-linux-x64/bin:$PATH"
go version
node --version
npm --version
