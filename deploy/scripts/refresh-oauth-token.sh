#!/usr/bin/env bash
#
# Purpose: Refreshes an OAuth2 access token (Tier A credential: connect-once,
# refresh-forever) stored in a Kaigents K8s Secret, using the standard
# refresh_token grant (Google/YouTube, X) or Meta's fb_exchange_token grant.
# Product/business importance: Lets YouTube/X/Meta/Stripe-style integrations
# renew access without any customer- or ops-visible action after the
# one-time OAuth consent click at gig onboarding.
#
# Copyright (c) 2026 John K Johansen
# License: MIT (see LICENSE)
#
# Usage:
#   ./refresh-oauth-token.sh <secret-name> <token-endpoint> [grant-type]
#
# Reads from the named K8s Secret (namespace via $NAMESPACE, default "kaigents"):
#   REFRESH_TOKEN   - required. The long-lived refresh token from the initial consent.
#   CLIENT_ID       - required. OAuth client id for the provider app.
#   CLIENT_SECRET   - required. OAuth client secret for the provider app.
#   ACCESS_TOKEN    - overwritten with the new access token.
#   REFRESH_TOKEN   - overwritten too, if the provider's response includes a
#                     rotated refresh token (some providers rotate it on every use).
#
# grant-type:
#   refresh_token     (default) - standard OAuth2 refresh grant (Google, X).
#   fb_exchange_token           - Meta's long-lived-token exchange variant.
#
# Example:
#   ./refresh-oauth-token.sh gig-mts-youtube https://oauth2.googleapis.com/token
#   ./refresh-oauth-token.sh gig-mts-facebook https://graph.facebook.com/v19.0/oauth/access_token fb_exchange_token

set -euo pipefail

SECRET_NAME="${1:?Usage: $0 <secret-name> <token-endpoint> [grant-type]}"
TOKEN_ENDPOINT="${2:?Usage: $0 <secret-name> <token-endpoint> [grant-type]}"
GRANT_TYPE="${3:-refresh_token}"
NAMESPACE="${NAMESPACE:-kaigents}"

get_secret_key() {
  kubectl get secret "$SECRET_NAME" -n "$NAMESPACE" -o jsonpath="{.data.$1}" 2>/dev/null | base64 -d
}

echo "==> Step 1: read current REFRESH_TOKEN/CLIENT_ID/CLIENT_SECRET from Secret ${SECRET_NAME}"
REFRESH_TOKEN=$(get_secret_key REFRESH_TOKEN)
CLIENT_ID=$(get_secret_key CLIENT_ID)
CLIENT_SECRET=$(get_secret_key CLIENT_SECRET)

if [ -z "$REFRESH_TOKEN" ] || [ -z "$CLIENT_ID" ] || [ -z "$CLIENT_SECRET" ]; then
  echo "FAILED: Secret ${SECRET_NAME} is missing REFRESH_TOKEN, CLIENT_ID, or CLIENT_SECRET"
  exit 1
fi
echo "    OK - loaded refresh credentials"

echo "==> Step 2: request new access token from ${TOKEN_ENDPOINT} (grant_type=${GRANT_TYPE})"
if [ "$GRANT_TYPE" = "fb_exchange_token" ]; then
  resp=$(curl -s -G "$TOKEN_ENDPOINT" \
    --data-urlencode "grant_type=fb_exchange_token" \
    --data-urlencode "client_id=${CLIENT_ID}" \
    --data-urlencode "client_secret=${CLIENT_SECRET}" \
    --data-urlencode "fb_exchange_token=${REFRESH_TOKEN}")
else
  resp=$(curl -s -X POST "$TOKEN_ENDPOINT" \
    --data-urlencode "grant_type=refresh_token" \
    --data-urlencode "refresh_token=${REFRESH_TOKEN}" \
    --data-urlencode "client_id=${CLIENT_ID}" \
    --data-urlencode "client_secret=${CLIENT_SECRET}")
fi

NEW_ACCESS_TOKEN=$(echo "$resp" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("access_token",""))' 2>/dev/null || true)
if [ -z "$NEW_ACCESS_TOKEN" ]; then
  echo "FAILED: no access_token in response. Response: $resp"
  exit 1
fi
echo "    OK - received new access token"

NEW_REFRESH_TOKEN=$(echo "$resp" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("refresh_token",""))' 2>/dev/null || true)

echo "==> Step 3: patch Secret ${SECRET_NAME} with new ACCESS_TOKEN"
kubectl patch secret "$SECRET_NAME" -n "$NAMESPACE" \
  --type=json -p="[{\"op\":\"replace\",\"path\":\"/data/ACCESS_TOKEN\",\"value\":\"$(echo -n "$NEW_ACCESS_TOKEN" | base64 -w0)\"}]"
echo "    OK - ACCESS_TOKEN patched"

if [ -n "$NEW_REFRESH_TOKEN" ]; then
  echo "==> Step 3b: provider rotated the refresh token too - patching REFRESH_TOKEN"
  kubectl patch secret "$SECRET_NAME" -n "$NAMESPACE" \
    --type=json -p="[{\"op\":\"replace\",\"path\":\"/data/REFRESH_TOKEN\",\"value\":\"$(echo -n "$NEW_REFRESH_TOKEN" | base64 -w0)\"}]"
  echo "    OK - REFRESH_TOKEN patched"
fi

echo "==> Step 4: confirm ACCESS_TOKEN now holds the new value"
current=$(get_secret_key ACCESS_TOKEN)
if [ "$current" != "$NEW_ACCESS_TOKEN" ]; then
  echo "FAILED: secret does not contain the new access token after patch."
  exit 1
fi
echo "    OK - secret confirmed updated"

echo "==> Refresh complete: ${SECRET_NAME}/ACCESS_TOKEN renewed. No customer or ops action was required."
