#!/bin/bash
set -eu
# First line comes from the socket owner. Only a temporary credential crosses.
IFS=' ' read -r address ticket
[[ $address =~ ^127\.0\.0\.1:[0-9]{1,5}$ && $ticket =~ ^[0-9a-f]{48}$ ]] || exit 1
export DEEPSEEK_BASE_URL="http://$address/anthropic"
export DEEPSEEK_API_KEY="$ticket"
exec /opt/agentgate/deepseek/node_modules/.bin/dsh --profile acp
