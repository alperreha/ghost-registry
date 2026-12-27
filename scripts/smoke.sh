#!/usr/bin/env bash
# Start a loopback-only stack and exercise the Docker CLI against a disposable fixture.
set -euo pipefail
work=$(mktemp -d)
host=127.0.0.1:${GHOST_TEST_PORT:-18081}
base=http://$host
repo=$host/smoke/test-$$
port=${host#*:}
trap_cleanup(){
  if [[ -n "${cli:-}" ]]; then kill "$cli" 2>/dev/null || true; fi
  if [[ -n "${srv:-}" ]]; then kill "$srv" 2>/dev/null || true; fi
  if [[ -n "${proxy:-}" ]]; then docker stop -t 1 "$proxy" >/dev/null || true; fi
  if [[ -n "${image:-}" ]]; then docker image rm "$image" >/dev/null || true; fi
  docker image rm "$repo:v1" "$repo:pushed" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap trap_cleanup EXIT
mkdir "$work/fixture" "$work/client"
echo "Ghost test $$" > "$work/fixture/message"
COPYFILE_DISABLE=1 tar --no-xattrs -C "$work/fixture" -cf - message | docker import - "$repo:v1"
if [[ "$(docker info --format '{{.OperatingSystem}}')" == "Docker Desktop" ]]; then
  port=$((port+1))
  base=http://127.0.0.1:$port
  mkdir "$work/desktop"
  arch=$(docker version --format '{{.Server.Arch}}')
  GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -o "$work/desktop/forward" ./scripts/desktop
  image=$(COPYFILE_DISABLE=1 tar --no-xattrs -C "$work/desktop" -cf - forward | docker import -)
  proxy=$(docker run --rm -d -p "$host:18081" "$image" /forward "$port")
fi
GHOST_DEMO=1 PUBLIC_URL=http://$host LISTEN_ADDR=127.0.0.1:$port "${BIN_DIR:-bin}/ghost-server" &
srv=$!
api(){ curl -fsS --oauth2-bearer local-demo -H 'Content-Type: application/json' "$@"; }
curl --retry 5 --retry-connrefused -fsS "$base/healthz"
api -d '{"username":"smoke"}' "$base/api/account"
api -X POST "$base/api/connections" > "$work/session"
field(){ node -pe "JSON.parse(require('fs').readFileSync('$work/session')).$1"; }
field key | "${BIN_DIR:-bin}/ghost" connect --server "http://$host" --user smoke --allow-push &
cli=$!
for i in {1..30}; do
  if api "$base/api/me" | grep -q '"online":true'; then break; fi
  sleep .25
done
api "$base/api/images" | grep -F "$repo:v1"
# Use a temporary config and a helper that only saves inside the test directory.
export PATH="$work:$PATH" GHOST_CREDENTIAL_FILE=$work/login
cat > "$work/docker-credential-ghosttest" <<'HELPER'
#!/bin/sh
case "$1" in
 store) cat > "$GHOST_CREDENTIAL_FILE";;
 get) cat "$GHOST_CREDENTIAL_FILE";;
 erase) : > "$GHOST_CREDENTIAL_FILE";;
esac
HELPER
chmod +x "$work/docker-credential-ghosttest"
echo '{"credsStore":"ghosttest"}' > "$work/client/config.json"
export DOCKER_HOST=$(docker context inspect --format '{{.Endpoints.docker.Host}}')
client(){ docker --config "$work/client" "$@"; }
field password | client login "$host" -u smoke --password-stdin
client pull "$repo:v1"
# Fetch a full layer independently of the daemon's local cache.
node - "$work/session" "$repo" <<'NODE'
const {password}=JSON.parse(require('fs').readFileSync(process.argv[2]))
const [host,...parts]=process.argv[3].split("/")
const headers={Authorization:'Basic '+Buffer.from('smoke:'+password).toString('base64')}
const get=async path=>{
 const r=await fetch("http://"+host+"/v2/"+parts.join("/")+"/"+path,{headers})
 if(!r.ok)throw Error(path+" failed "+r.status)
 return r
}
;(async()=>{
 const manifest=await (await get('manifests/v1')).json()
 for (const {digest,size} of [manifest.config,...manifest.layers]){
  const bytes=await (await get('blobs/'+digest)).arrayBuffer()
  const hash=require("crypto").createHash("sha256").update(Buffer.from(bytes)).digest("hex")
  if(bytes.byteLength!==size||'sha256:'+hash!==digest)throw Error("Inconsistent blob")
 }
})()
NODE
docker tag "$repo:v1" "$repo:pushed"
client push "$repo:pushed"
docker image rm "$repo:pushed"
client pull "$repo:pushed"
api -X DELETE "$base/api/connections/$(field connection.id)"
wait "$cli"
if client pull "$repo:v1"; then echo 'Revoke failed' >&2; exit 1; fi
echo 'Smoke test passed'
