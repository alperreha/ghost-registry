// Exercise the public endpoints without sending credentials or printing the
// Firebase web config. Usage: node scripts/check-domain.mjs [fly.dev.json]
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";

const config = JSON.parse(readFileSync(process.argv[2] ?? "fly.json", "utf8"));
const { PUBLIC_URL: origin, APP_ENV: environment } = config.env;
assert.equal(new URL(origin).protocol, "https:");
assert.equal(new URL(origin).origin, origin);
async function check(path, status = 200) {
  const response = await fetch(origin + path, {
    redirect: "error",
    signal: AbortSignal.timeout(15000),
  });
  assert.equal(response.status, status, "Unexpected status at " + path);
  return response;
}
assert.equal((await (await check("/healthz")).text()).trim(), "ok");
const settings = await (await check("/api/config")).json();
assert.equal(settings.origin, origin, "Incorrect PUBLIC_URL");
assert.equal(settings.environment, environment, "Incorrect environment");
assert.equal(settings.demo, false, "Demo mode enabled");
const registry = await check("/v2/", 401);
assert.match(registry.headers.get("www-authenticate") ?? "", /^Basic /i);
assert.equal(registry.headers.get("docker-distribution-api-version"), "registry/2.0");
console.log(origin, "passed HTTPS, environment and Docker authentication checks");
