#!/usr/bin/env bash
# Validate one project's settings, then stage them on the matching Fly app.
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
  dev) config=fly.dev.json ;;
  prod) config=fly.json ;;
  *) echo 'Usage: scripts/fly-config.sh dev|prod [--check]' >&2; exit 2 ;;
esac
if [[ $# -gt 2 || ( $# -eq 2 && $2 != --check ) ]]; then exit 2; fi
if [[ ! -f .env.$1 ]]; then echo "Create .env.$1 first" >&2; exit 1; fi
# Read only this environment's values, even if the shell had an older project loaded.
unset APP_ENV FIREBASE_PROJECT_ID FIREBASE_API_KEY FIREBASE_APP_ID FIREBASE_AUTH_DOMAIN FIREBASE_MEASUREMENT_ID ADMIN_UIDS GOOGLE_APPLICATION_CREDENTIALS
set -a
. ".env.$1"
set +a
app=$(node - "$config" "$1" <<'NODE'
const fs = require("node:fs")
const {parseEnv} = require("node:util")
const [file, target] = process.argv.slice(2)
const env = process.env
function check(ok, message) {
  if (!ok) { console.error(message); process.exit(1) }
}
const config = JSON.parse(fs.readFileSync(file,"utf8"))
check(config.app && config.env.APP_ENV === target && env.APP_ENV === target, "Environment mismatch")
for (const key of ["FIREBASE_PROJECT_ID","FIREBASE_API_KEY","FIREBASE_AUTH_DOMAIN","FIREBASE_APP_ID"]) {
  check(env[key] && !env[key].startsWith("your-"), "Set "+key)
}
const measurement = env.FIREBASE_MEASUREMENT_ID
check(!measurement || (/^G-[A-Z0-9]+$/.test(measurement) && measurement!=="G-XXXXXXXXXX"),"Set a valid GA4 measurement ID or leave it empty")
const other = target==="prod"?".env.dev":".env.prod"
if(fs.existsSync(other)){
  const second=parseEnv(fs.readFileSync(other,"utf8"))
  check(env.FIREBASE_PROJECT_ID!==second.FIREBASE_PROJECT_ID,"Dev and prod need separate Firebase projects")
  check(!measurement || measurement!==second.FIREBASE_MEASUREMENT_ID,"Dev and prod need separate GA4 streams")
}
let account
try { account = JSON.parse(fs.readFileSync(env.GOOGLE_APPLICATION_CREDENTIALS,"utf8")) }
catch { check(false, "Cannot read service account JSON at GOOGLE_APPLICATION_CREDENTIALS") }
check(account?.type==="service_account" && account.project_id===env.FIREBASE_PROJECT_ID && account.private_key && account.client_email,"Service account does not match FIREBASE_PROJECT_ID")
console.log(config.app)
NODE
)
echo "Firebase project $FIREBASE_PROJECT_ID -> Fly app $app ($1)"
if [[ ${2:-} == --check ]]; then exit 0; fi
flyctl secrets set --stage -c "$config" -a "$app" \
  FIREBASE_PROJECT_ID="$FIREBASE_PROJECT_ID" \
  FIREBASE_API_KEY="$FIREBASE_API_KEY" \
  FIREBASE_AUTH_DOMAIN="$FIREBASE_AUTH_DOMAIN" \
  FIREBASE_APP_ID="$FIREBASE_APP_ID" \
  FIREBASE_MEASUREMENT_ID="${FIREBASE_MEASUREMENT_ID:-}" \
  ADMIN_UIDS="${ADMIN_UIDS:-}" \
  FIREBASE_SERVICE_ACCOUNT_JSON=- < "$GOOGLE_APPLICATION_CREDENTIALS"
