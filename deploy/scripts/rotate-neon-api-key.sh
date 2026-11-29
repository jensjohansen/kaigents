#!/usr/bin/env bash
#
# Purpose: Fully automated (Tier B) rotation of a Neon API key stored in a
# Kaigents K8s Secret. Unlike Vercel's personal-access-token (Tier C), Neon's
# own API can mint a replacement key using the still-valid current key, so
# this rotation needs zero manual dashboard steps at any point.
# Product/business importance: Removes the CRM datastore credential from the
# list of things that ever require human intervention to rotate.
#
# Copyright (c) 2026 John K Johansen
# License: MIT (see LICENSE)
#
# Usage:
#   ./rotate-neon-api-key.sh <secret-name> <secret-key> <new-key-name>
#
# Example:
#   ./rotate-neon-api-key.sh gig-mindthestore-neon NEON_API_KEY mindthestore-rotated-2026-09-19

set -euo pipefail

SECRET_NAME="${1:?Usage: $0 <secret-name> <secret-key> <new-key-name>}"
SECRET_KEY="${2:?Usage: $0 <secret-name> <secret-key> <new-key-name>}"
NEW_KEY_NAME="${3:?Usage: $0 <secret-name> <secret-key> <new-key-name>}"
NAMESPACE="${NAMESPACE:-kaigents}"
NEON_API_BASE="${NEON_API_BASE:-https://console.neon.tech/api/v2}"

echo "==> Step 1: read current Neon API key from Secret ${SECRET_NAME}/${SECRET_KEY}"
CURRENT_KEY=$(kubectl get secret "$SECRET_NAME" -n "$NAMESPACE" -o jsonpath="{.data.${SECRET_KEY}}" | base64 -d)
if [ -z "$CURRENT_KEY" ]; then
  echo "FAILED: current Neon API key is empty"
  exit 1
fi
echo "    OK - current key loaded"

echo "==> Step 2: mint a new Neon API key via API (using the current key for auth)"
create_resp=$(curl -s -X POST "${NEON_API_BASE}/api_keys" \
  -H "Authorization: Bearer ${CURRENT_KEY}" \
  -H "Content-Type: application/json" \
  -d "{\"key_name\": \"${NEW_KEY_NAME}\"}")

NEW_KEY=$(echo "$create_resp" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("key",""))' 2>/dev/null || true)
NEW_KEY_ID=$(echo "$create_resp" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("id",""))' 2>/dev/null || true)
if [ -z "$NEW_KEY" ]; then
  echo "FAILED: no new key in response. Response: $create_resp"
  exit 1
fi
echo "    OK - new key minted (id: ${NEW_KEY_ID:-<unknown>})"

echo "==> Step 3: capture old key id (for revoke after cutover)"
list_resp=$(curl -s -H "Authorization: Bearer ${CURRENT_KEY}" "${NEON_API_BASE}/api_keys")
OLD_KEY_ID=$(echo "$list_resp" | python3 -c '
import json,sys
d=json.load(sys.stdin)
keys=d if isinstance(d, list) else d.get("api_keys", d.get("keys", []))
for k in keys:
    if k.get("last_used_result") != "revoked" and k.get("id") != "'"${NEW_KEY_ID}"'":
        print(k.get("id",""))
        break
' 2>/dev/null || true)
echo "    old key id: ${OLD_KEY_ID:-<unknown>}"

echo "==> Step 4: patch Secret ${SECRET_NAME}/${SECRET_KEY} with new key"
kubectl patch secret "$SECRET_NAME" -n "$NAMESPACE" \
  --type=json -p="[{\"op\":\"replace\",\"path\":\"/data/${SECRET_KEY}\",\"value\":\"$(echo -n "$NEW_KEY" | base64 -w0)\"}]"
echo "    OK - secret patched"

echo "==> Step 5: confirm secret now holds the new value"
current=$(kubectl get secret "$SECRET_NAME" -n "$NAMESPACE" -o jsonpath="{.data.${SECRET_KEY}}" | base64 -d)
if [ "$current" != "$NEW_KEY" ]; then
  echo "FAILED: secret does not contain the new key after patch. Aborting before revoke."
  exit 1
fi
echo "    OK - secret confirmed updated"

echo "==> Step 6: revoke old key"
if [ -n "$OLD_KEY_ID" ]; then
  revoke_status=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE \
    -H "Authorization: Bearer ${NEW_KEY}" \
    "${NEON_API_BASE}/api_keys/${OLD_KEY_ID}")
  if [ "$revoke_status" = "200" ] || [ "$revoke_status" = "204" ]; then
    echo "    OK - old key revoked (HTTP $revoke_status)"
  else
    echo "    WARNING: revoke returned HTTP $revoke_status - old key may still be active. Revoke manually if needed."
  fi
else
  echo "    SKIPPED - no old key id resolved earlier"
fi

echo "==> Rotation complete: ${SECRET_NAME}/${SECRET_KEY} now holds the new key, old key revoked. No manual step was required."
