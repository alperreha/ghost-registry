# Bind ghost-registry.yazgan.xyz to Fly.io

The website, Docker registry and CLI tunnel share **one HTTPS origin**. The CLI uses WSS on the same host. Keep the development app on its own hostname and Firebase project.

| Environment | Fly app | Origin | Config |
| --- | --- | --- | --- |
| Development | `ghost-registry-dev` | `https://ghost-registry-dev.yazgan.xyz` | [fly.dev.json](../fly.dev.json) |
| Production | `ghost-registry` | `https://ghost-registry.yazgan.xyz` | [fly.json](../fly.json) |

1. Deploy the production app using [the Firebase and Fly guide](../FIREBASE.md). If the Fly app name is unavailable, change `app` in `fly.json` and use the selected name in the commands below. Keep the custom `PUBLIC_URL`. Use one machine per environment because the live tunnel is process-local.
2. Add the certificate once, then inspect the records assigned to the app.

   ```sh
   fly certs add ghost-registry.yazgan.xyz -a ghost-registry
   fly certs setup ghost-registry.yazgan.xyz -a ghost-registry
   ```

3. In the `yazgan.xyz` DNS zone, set the `ghost-registry` CNAME to the **exact target printed by Fly**. Use DNS-only mode for initial validation. Follow any additional ownership TXT or ACME validation instructions from Fly. Remove conflicting records only if they belong to this deployment. See [Fly custom domains](https://fly.io/docs/networking/custom-domain/).
4. Add `ghost-registry.yazgan.xyz` without protocol or path to Firebase Authentication → Settings → Authorized domains in the production project. Keep the Firebase-provided GitHub callback URL and Firebase auth domain.
5. Once DNS has propagated, verify the certificate, configured origin and registry challenge.

   ```sh
   fly certs check ghost-registry.yazgan.xyz -a ghost-registry
   node scripts/check-domain.mjs
   ```

   The registry should return HTTP 401 before login. For development run `node scripts/check-domain.mjs fly.dev.json`.

6. Sign in on the new domain and create a fresh connection. Run `ghost connect --server https://ghost-registry.yazgan.xyz --user YOUR_USERNAME` (v0.1.0 requires the explicit server flag), then tag the image with the new hostname. Docker stores logins per hostname. Log in on the destination with the new hostname and password. Test a pull to verify the WebSocket path end to end.

If you use a different hostname, update `PUBLIC_URL`, Firebase authorized domains, the canonical URLs in `web/index.html`, `web/public/robots.txt` and `web/public/sitemap.xml`. Pass the new HTTPS origin to `ghost connect --server`. A reverse proxy must support WebSocket upgrades at `/api/tunnel` and streaming at `/v2/`.
