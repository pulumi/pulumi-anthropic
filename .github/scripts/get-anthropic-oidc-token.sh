#!/usr/bin/env bash
set -euo pipefail

: "${ACTIONS_ID_TOKEN_REQUEST_URL:?GitHub Actions OIDC requires id-token: write}"
: "${ACTIONS_ID_TOKEN_REQUEST_TOKEN:?GitHub Actions OIDC requires id-token: write}"

# Print a fresh GitHub OIDC token for Anthropic workload identity federation.
# The provider runs this through ANTHROPIC_IDENTITY_TOKEN_COMMAND for every
# token exchange. Never run it as a workflow step: that would print the token
# to the job log.
curl --fail --silent --show-error --connect-timeout 5 --max-time 20 \
  --header "Authorization: Bearer ${ACTIONS_ID_TOKEN_REQUEST_TOKEN}" \
  "${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=https%3A%2F%2Fapi.anthropic.com" \
  | jq --exit-status --raw-output '.value | select(type == "string" and length > 0)'
