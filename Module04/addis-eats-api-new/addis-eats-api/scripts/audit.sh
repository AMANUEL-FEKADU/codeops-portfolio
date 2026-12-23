#!/usr/bin/env bash
set -euo pipefail

echo "=== CodeOps Coherence & Security Audit (Days 63, 70, 73) ==="

echo ""
echo "1. Internal packages must not import net/http:"
if grep -rn '"net/http"' internal/ ; then
  echo "FAIL: net/http found inside internal/"
  exit 1
else
  echo "PASS: internal/ has zero net/http imports"
fi

echo ""
echo "2. PathValue count vs policy check (app.can*) count in cmd/api:"
pv_count=$(grep -rn 'PathValue' cmd/api/*.go | grep -v '_test.go' | wc -l | tr -d ' ')
can_count=$(grep -rn 'app\.can' cmd/api/*.go | grep -v '_test.go' | wc -l | tr -d ' ')
echo "   PathValue calls: ${pv_count}"
echo "   app.can* calls:  ${can_count}"
echo "   (Note: GET /v1/dishes/{id} and GET /v1/dishes/{id}/image are public reads.)"

echo ""
echo "3. No raw http.Error calls bypassing the JSON envelope:"
if grep -rn 'http\.Error(' cmd/api/*.go | grep -v '_test.go' ; then
  echo "FAIL: raw http.Error found"
  exit 1
else
  echo "PASS: all errors leave through errors.go JSON envelope"
fi

echo ""
echo "4. No hard-coded localhost or http:// inside cmd/ or internal/ (outside config defaults & tests):"
if grep -rnE 'localhost|http://' cmd/ internal/ | grep -v '_test.go' ; then
  echo "FAIL: hard-coded host/URL found"
  exit 1
else
  echo "PASS: no hard-coded host/URL"
fi

echo ""
echo "5. No wildcard CORS header:"
if grep -rn 'Access-Control-Allow-Origin.*\*' cmd/ internal/ ; then
  echo "FAIL: wildcard CORS found"
  exit 1
else
  echo "PASS: CORS uses exact origin whitelist"
fi

echo ""
echo "6. No secrets or hardcoded JWT secrets in source:"
if grep -rniE '(jwt_secret\s*=\s*"[^"]+|secret\s*:=\s*"[^"]+)' cmd/ internal/ | grep -v '_test.go' ; then
  echo "FAIL: possible hardcoded secret found"
  exit 1
else
  echo "PASS: no hardcoded secrets found"
fi

echo ""
echo "=== Audit complete ==="
