<div align="center">

<img src="web/public/ghost.svg" alt="" width="54">

# Ghost Registry

**Pull a local Docker image on a remote machine without pushing it to a hosted registry.**

[![CI](https://github.com/alperreha/ghost-registry/actions/workflows/ci.yml/badge.svg)](https://github.com/alperreha/ghost-registry/actions/workflows/ci.yml)
[![Ghost CLI](https://img.shields.io/github/v/release/alperreha/ghost-registry?label=Ghost%20CLI&color=10996f)](https://github.com/alperreha/ghost-registry/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![Docker](https://img.shields.io/badge/Docker-Registry%20v2-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/reference/cli/docker/image/pull/)

[Download CLI](https://github.com/alperreha/ghost-registry/releases/latest) · [Quickstart](#quickstart) · [Self-host](#self-host) · [Türkçe](README.tr.md)

</div>

![Ghost Registry homepage with a terminal example and the three steps to share an image](docs/homepage.jpg)

Ghost runs on the machine that already has your image. It opens an outbound WebSocket tunnel to a relay. The destination uses ordinary `docker login` and `docker pull`. You can keep your laptop behind NAT and leave the Docker socket private.

## Install Ghost CLI

Download the archive for the **source machine**. The destination only needs Docker.

| Platform | Intel / AMD (x86-64) | ARM64 |
| --- | --- | --- |
| macOS | [Intel](https://github.com/alperreha/ghost-registry/releases/latest/download/ghost_darwin_amd64.tar.gz) | [Apple Silicon](https://github.com/alperreha/ghost-registry/releases/latest/download/ghost_darwin_arm64.tar.gz) |
| Linux | [AMD64](https://github.com/alperreha/ghost-registry/releases/latest/download/ghost_linux_amd64.tar.gz) | [ARM64](https://github.com/alperreha/ghost-registry/releases/latest/download/ghost_linux_arm64.tar.gz) |
| Windows | [AMD64](https://github.com/alperreha/ghost-registry/releases/latest/download/ghost_windows_amd64.zip) | [ARM64](https://github.com/alperreha/ghost-registry/releases/latest/download/ghost_windows_arm64.zip) |

### How to run

On an **Apple Silicon Mac**, open Terminal in an empty folder. For Intel Macs use `ghost_darwin_amd64.tar.gz`. For Linux use `ghost_linux_amd64.tar.gz` or `ghost_linux_arm64.tar.gz`. Choose the CPU of the computer **sharing** the image, regardless of the VM's CPU.

```sh
base=https://github.com/alperreha/ghost-registry/releases/latest/download
asset=ghost_darwin_arm64.tar.gz
wget "$base/$asset" "$base/SHA256SUMS" &&
  grep -F "  $asset" SHA256SUMS | shasum -a 256 -c - &&
  tar -xzf "$asset" ghost &&
  ./ghost --version
```

If `wget` is missing, replace its line with `curl -fSLO "$base/$asset" -fSLO "$base/SHA256SUMS" &&`. On Linux, `sha256sum -c -` also works in place of `shasum -a 256 -c -`.

**Already extracted the file?** In the folder containing `ghost`, run `./ghost --version`. The `./` tells the shell to use this folder. A bare `ghost` requires installation on your PATH. On Windows, verify the ZIP against `SHA256SUMS`, extract it and run `.\ghost.exe --version` in PowerShell.

Start Docker on the source computer. Choose **Create connection** at [Ghost Registry](https://ghost-registry.yazgan.xyz), replace `alper` with your username and paste the one-time CLI key at the prompt. Keep the terminal open.

```sh
./ghost connect --server https://ghost-registry.yazgan.xyz --user alper
```

Use the explicit server address with v0.1.0. Follow the [quickstart](https://github.com/alperreha/ghost-registry#quickstart) to tag the image and pull it on any VM running Docker.

### Other installation options

<details>
<summary>Install on macOS or Linux from a public release</summary>

Run from an empty directory. The script verifies the selected archive before extracting it.

```sh
(
  set -eu
  case "$(uname -s)" in Darwin) os=darwin ;; Linux) os=linux ;; *) exit 1 ;; esac
  case "$(uname -m)" in arm64|aarch64) arch=arm64 ;; x86_64) arch=amd64 ;; *) exit 1 ;; esac
  asset="ghost_${os}_${arch}.tar.gz"
  base=https://github.com/alperreha/ghost-registry/releases/latest/download
  curl -fSLO "$base/$asset"
  curl -fSLO "$base/SHA256SUMS"
  grep -F "  $asset" SHA256SUMS | shasum -a 256 -c -
  tar -xzf "$asset" ghost
  mkdir -p "$HOME/.local/bin"
  install -m 755 ghost "$HOME/.local/bin/ghost"
)
export PATH="$HOME/.local/bin:$PATH"
ghost --version
```

</details>

<details>
<summary>Install on Windows or build from source</summary>

Use PowerShell to check the downloaded file, for example `Get-FileHash .\ghost_windows_amd64.zip -Algorithm SHA256`. Compare with the release checksum, extract the ZIP and run `.\ghost.exe --version`.

From a clone with Go 1.26.7 or later, run `go install ./cmd/ghost`. Add your Go bin directory to PATH. You can also use `make binaries` and run `./bin/ghost`.

</details>

## Quickstart

Open your Ghost Registry deployment, sign in with Google or GitHub and choose a username. Select **Create connection**. Save the temporary Docker password before leaving the page.

The example uses `alper` and the production hostname configured in [fly.json](fly.json). Use the username and host shown in **your dashboard**. For a new deployment, [configure the hostname](docs/domain.md) first.

**1. Connect the source machine.** Skip this step if already connected. Start Docker and run the CLI. Use `./ghost` from the extracted folder or `ghost` if installed on PATH. Paste the one-time CLI key when prompted. Leave this terminal open.

```sh
./ghost connect --server https://ghost-registry.yazgan.xyz --user alper
```

**2. Tag an existing image** in a second terminal on the same machine. Replace `myapp:v1` with a local tag. Check **Available images** in the dashboard.

```sh
docker tag myapp:v1 ghost-registry.yazgan.xyz/alper/myapp:v1
```

**3. Pull on the destination.** Enter the separate Docker password at the login prompt.

```sh
docker login ghost-registry.yazgan.xyz -u alper
docker pull ghost-registry.yazgan.xyz/alper/myapp:v1
docker logout ghost-registry.yazgan.xyz
```

Press **Ctrl+C** on the source or select **Revoke** in the dashboard to close the tunnel. Images already downloaded remain on the destination.

## What gets shared?

- **Tags** · Only tags under `<host>/<username>/` are shared. `--list-all` also sends other local tag names to your dashboard without enabling pulls for those tags.
- **Access** · One pending or connected session per account. The default lifetime is 30 minutes. The CLI key is single-use. The server stores only credential hashes.
- **Transport** · Docker uses HTTPS and the CLI uses WSS. The relay handles the image bytes in transit, so choose a relay you trust. The CLI prepares a temporary local registry on first pull. Large images need local disk space and upload bandwidth.
- **Push** · Off by default. `--allow-push` lets the password holder upload into the temporary registry. Uploaded tags can override a tag for that session. Nothing is loaded into Docker or executed automatically. Each layer is limited to 4 GiB. There is no total upload quota.
- **Architecture** · Use a single-platform image that matches the destination. For an x86-64 server, a Mac with Apple Silicon can build with `docker buildx build --platform linux/amd64 --load -t myapp:v1 .`.

## Self-host

The Go relay serves a React 19 dashboard and the Docker Registry v2 endpoints. Firebase Authentication handles sign-in, Firestore holds usernames and sessions, and optional Analytics runs after consent. Use a single Fly machine per environment to keep each tunnel reachable. Compute, egress and Firestore operations may incur charges.

[Firebase and Fly setup (Turkish)](FIREBASE.md) · [DNS and TLS](docs/domain.md) · [Development config](fly.dev.json) · [Production config](fly.json)

For a local UI demo, install Go 1.26.7+, Node.js 24.12+, npm and Make. Run `make demo` and visit [localhost:8080](http://localhost:8080). Choose **Use local demo**. This loopback-only mode uses an ephemeral account and in-memory data. Keep it off public networks.

| Command | Purpose |
| --- | --- |
| `make dev` | Run with Firebase settings from a local `.env.dev` based on [.env.example](.env.example) |
| `make test` | Run Go race tests and vet |
| `make smoke` | Test login, pull, layer integrity, push and revocation with Docker |
| `make web` | Install locked dependencies and build the dashboard |
| `node scripts/check-domain.mjs` | Check production HTTPS, origin and the Docker auth challenge |

Never commit environment files or service account credentials. Keep private keys outside the repository. The browser receives only the Firebase web configuration. See [security and reporting](SECURITY.md).

## Publish a CLI release

Push a new version tag such as `v0.2.0` on a tested commit. The [release workflow](.github/workflows/release.yml) tests the code, cross-compiles six binaries and publishes the archives with SHA-256 checksums. [Verify published Ghost CLI](.github/workflows/verify-release.yml) then downloads each package on its target platform and checks the digest, extraction, help and version output. You can also run this workflow manually for an existing tag. No Firebase or Fly credentials are needed. Run `./scripts/release.sh v0.2.0` to prepare the same files locally under `dist/v0.2.0/`.
