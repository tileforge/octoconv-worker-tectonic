# Run the Tectonic worker

[Overview](../README.md) · [Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) · [Remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md)

## Installation

In an [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, add `tectonic` to
`COMPOSE_PROFILES` in `deploy/standalone/.env`. Keep any existing profiles.
Run `docker compose up -d --build` from `deploy/standalone`. The stack configures
the worker certificate and manifest. Use a Linux host or VM with Landlock.

For a remote instance, select `tectonic` in `REMOTE_WORKERS` and use
`octoconv worker token create --type tectonic` on the issuer. Follow the linked
enrollment guide for fingerprint verification, key renewal and revocation.

## Prepare the bundle

Standalone fetches and verifies the bundle during its image build. For a
local checkout, the [Dockerfile](../Dockerfile) expects the release asset in
the build context. From the worker repository root, run this in Bash on Linux
before either a local image build or a manual setup.

```bash
set -euo pipefail
bundle=deploy/tectonic-bundle/octoconv-bundle.ttb
mkdir -p "$(dirname "$bundle")"
if [ ! -f "$bundle" ]; then
  gh release download tectonic-bundle-2023.1 -R tileforge/octoconv \
    -p octoconv-tectonic-bundle-2023.1.ttb -O "$bundle"
fi
expected=$(sed -n 's/^ARG TECTONIC_BUNDLE_SHA256=//p' Dockerfile)
printf '%s  %s\n' "$expected" "$bundle" | sha256sum -c -
```

Check for `OK` before continuing. See [bundle provenance](../deploy/tectonic-bundle/PROVENANCE.md)
for the source and build procedure. To build the container, run
`docker build -t octoconv-tectonic-worker .`. The image warms its own cache.

The [manifest](../schema/manifest-tectonic-convert.json) declares `octoconv.convert.tectonic`
version 1. Core must approve it before the worker can receive jobs.

## Runtime requirements

If sandbox initialization or the startup check fails, the worker exits
with status 1. Status 78 belongs to the per-job helper when sandbox setup
fails before it launches the engine.

`tectonic` must be on `PATH`. The default engine budget is 271s
(`TECTONIC_ENGINE_TIMEOUT`). The default CPU budget is 271s
(`TECTONIC_ENGINE_CPU_SECONDS`). The input ceiling is 2 MiB. The default output
ceiling is 32 MiB (`TECTONIC_MAX_OUTPUT_BYTES`). The bundle path is
`TECTONIC_BUNDLE_PATH`, default `/opt/tectonic/octoconv-bundle.ttb`. Landlock uses
the tectonic ruleset from the core worker. `TECTONIC_SANDBOX_DISABLED=true` turns
filesystem confinement off and still applies the CPU budget.

## Preview support

The separate [render manifest](../schema/manifest-tectonic-render.json) describes
`octoconv.render.tectonic` for LATEX to PNG.
Tectonic compiles the source before `pdftoppm` fits a page to the square.
The Standalone `tectonic` profile provisions PDF conversion only. For PNG,
use the [separate profile in Core #164](https://github.com/tileforge/octoconv/blob/e73325bf99b91a1299435069bf6a5ced7a6eb4cb/deploy/standalone/README.md#enable-png-previews).
Set `COMPOSE_PROFILES=tectonic-render` for a local worker. For a remote
worker, [enroll a separate identity](https://github.com/tileforge/octoconv/blob/e73325bf99b91a1299435069bf6a5ced7a6eb4cb/deploy/standalone/REMOTE.md)
with `REMOTE_WORKERS=tectonic-render` and `--type tectonic-render`. The protocol renderer uses a 1280-pixel square.
Direct converter tests can set `size` from 256 to 2048.

## Manual configuration

Use direct file access (`WORKER_FILE_ACCESS=direct` on Core). Provide
signed HTTPS links that work without redirects. File downloads and uploads
carry no session or attempt token, so a gateway that requires those tokens
cannot serve this worker.

The worker needs a writable job directory under `TMPDIR` or, by default,
`/tmp`.

Only sandboxed startup requires the worker account to create a test
directory in `/var/tmp`. This check runs before the connection to Core.

Build the binary from this repository with Go 1.27.3 or later.
Use one approved worker UUID and one matching manifest per process.
Mount credentials read-only. The certificate's worker UUID must match
the approved identity, and the manifest must match the approved bytes.

Prepare the verified bundle above. Install Tectonic 0.17.0 and run the
following commands as the worker account, from the repository root.
Landlock requires a dedicated cache with a compiled format at startup.
Repeat the warm-up when changing the engine or bundle. Keep `biber` and
`tectonic-biber` off the worker's `PATH`, just as the container build does.
The check below stops setup if either external bibliography helper is present.
Use the same restricted `PATH` when restarting the worker.

```bash
set -euo pipefail
if command -v biber >/dev/null || command -v tectonic-biber >/dev/null; then
  echo 'Remove external bibliography helpers from the worker PATH.' >&2
  exit 1
fi
export TECTONIC_BUNDLE_PATH="$PWD/deploy/tectonic-bundle/octoconv-bundle.ttb"
export TECTONIC_CACHE_DIR="$HOME/.cache/octoconv/tectonic"
mkdir -p "$TECTONIC_CACHE_DIR"
warm=$(mktemp -d)
printf '%s\n' '\documentclass{article}\begin{document}warm\end{document}' > "$warm/warm.tex"
(
  cd "$warm"
  tectonic -X compile warm.tex --untrusted -b "$TECTONIC_BUNDLE_PATH" -o "$warm"
)
test -s "$warm/warm.pdf"
test -n "$(find "$TECTONIC_CACHE_DIR" -name '*.fmt*' -print -quit)"

go build -o ./bin/tectonic-worker ./cmd/tectonic-worker
export TECTONIC_PROTOCOL_CORE_URL='https://workers.example.org:8443'
export TECTONIC_PROTOCOL_CLIENT_CERT=/identity/public.crt
export TECTONIC_PROTOCOL_CLIENT_KEY=/identity/private.key
export TECTONIC_PROTOCOL_CLIENT_CA=/identity/ca.crt
export TECTONIC_PROTOCOL_WORKER_ID="$(cat /identity/worker.id)"
export TECTONIC_PROTOCOL_MANIFEST_PATH=schema/manifest-tectonic-convert.json
./bin/tectonic-worker
```

Replace the example Core hostname with your installation's DNS name.
Leave `TECTONIC_WORKER_CONCURRENCY` unset or set it to `1`.
The worker refuses to start with `DATABASE_URL` or `REDIS_ADDR` set.
It pulls one job at a time over [Worker Protocol v2](https://github.com/tileforge/octoconv/blob/main/docs/WORKER-PROTOCOL.md).
The route prefix remains `/worker/v1/`.

## Automatic previews

With a compatible Core, include a multipart field named `preview` when
submitting a conversion. For example, `{"enabled":true,"sizes":[128,512,1280],"format":"webp"}`
requests three square stills from the original input. The feature is off
by default. The conversion worker uses its local renderer and the same
job directory. No separate render profile is required for these files.
Read `outputs` by role. Missing previews do not replace the primary result.

Automatic previews look for content on at most the first eight pages.
Explicit render requests keep their existing page selection.
