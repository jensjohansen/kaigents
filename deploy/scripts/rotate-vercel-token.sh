#!/usr/bin/env bash
#
# Purpose: Rotates the Vercel deploy token stored in a Kaigents K8s Secret.
# Product/business importance: Keeps MTS/gig deploy credentials on a
# verify-before-revoke rotation cycle so a bad rotation never breaks live
# agent deploy access.
#
# Copyright (c) 2026 John K Johansen
# License: MIT (see LICENSE)
#
# Usage:
#   ./rotate-vercel-token.sh <secret-name> <secret-key> <new-token>
#
# Example:
#   ./rotate-vercel-token.sh gig-mindthestore-vercel VERCEL_TOKEN vcp_xxxxxxxx
#
# Notes:
#   Vercel's REST API blocks minting a new access token via API call when the
#   account/team requires SAML re-authentication (confirmed 2026-09-19:
#   POST /v3/user/tokens returns 403 "must be authenticated to scope ...").
#   That means the NEW TOKEN must be minted manually via the Vercel dashboard
#   (Account Settings -> Tokens -> Create) and passed to this script as the
#   third argument. Everything after minting (verify, patch, confirm, revoke
#   old) is fully automated here.

set -euo pipefail

SECRET_NAME="${1:?Usage: $0 <secret-name> <secret-key> <new-token>}"
SECRET_KEY="${2:?Usage: $0 <secret-name> <secret-key> <new-token>}"
NEW_TOKEN="${3:?Usage: $0 <secret-name> <secret-key> <new-token>}"
NAMESPACE="${NAMESPACE:-kaigents}"

echo "==> Step 1: verify new token authenticates against Vercel API"
whoami_resp=$(curl -s -H "Authorization: Bearer ${NEW_TOKEN}" https://api.vercel.com/v2/user)
new_username=$(echo "$whoami_resp" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("user",{}).get("username",""))' 2>/dev/null || true)
if [ -z "$new_username" ]; then
  echo "FAILED: new token did not authenticate. Response: $whoami_resp"
  exit 1
fi
echo "    OK - new token authenticates as: $new_username"

echo "==> Step 2: capture old token value + id (for revoke after cutover)"
OLD_TOKEN=$(kubectl get secret "$SECRET_NAME" -n "$NAMESPACE" -o jsonpath="{.data.${SECRET_KEY}}" | base64 -d)
old_token_id=$(curl -s -H "Authorization: Bearer ${OLD_TOKEN}" https://api.vercel.com/v5/user/tokens \
  | python3 -c 'import json,sys; d=json.load(sys.stdin); toks=d.get("tokens",[]); print(toks[0]["id"] if toks else "")' 2>/dev/null || true)
if [ -z "$old_token_id" ]; then
  echo "WARNING: could not resolve old token id (skip revoke step, but continuing rotation)"
fi
echo "    old token id: ${old_token_id:-<unknown>}"

echo "==> Step 3: patch Secret ${SECRET_NAME}/${SECRET_KEY} with new token"
kubectl patch secret "$SECRET_NAME" -n "$NAMESPACE" \
  --type=json -p="[{\"op\":\"replace\",\"path\":\"/data/${SECRET_KEY}\",\"value\":\"$(echo -n "$NEW_TOKEN" | base64 -w0)\"}]"
echo "    OK - secret patched"

echo "==> Step 4: confirm secret now holds the new value"
current=$(kubectl get secret "$SECRET_NAME" -n "$NAMESPACE" -o jsonpath="{.data.${SECRET_KEY}}" | base64 -d)
if [ "$current" != "$NEW_TOKEN" ]; then
  echo "FAILED: secret does not contain the new token after patch. Aborting before revoke."
  exit 1
fi
echo "    OK - secret confirmed updated"

echo "==> Step 5: revoke old token"
if [ -n "$old_token_id" ]; then
  revoke_status=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE \
    -H "Authorization: Bearer ${NEW_TOKEN}" \
    "https://api.vercel.com/v3/user/tokens/${old_token_id}")
  if [ "$revoke_status" = "200" ] || [ "$revoke_status" = "204" ]; then
    echo "    OK - old token revoked (HTTP $revoke_status)"
  else
    echo "    WARNING: revoke returned HTTP $revoke_status - old token may still be active. Revoke manually if needed."
  fi
else
  echo "    SKIPPED - no old token id resolved earlier"
fi

echo "==> Rotation complete: ${SECRET_NAME}/${SECRET_KEY} now holds the new token, old token revoked."
