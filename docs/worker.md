# Run the Tectonic worker

[Overview](../README.md) · [Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) · [Remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md)

## Installation

In an [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, add `tectonic` to
`COMPOSE_PROFILES` in `deploy/standalone/.env`. Keep any existing profiles.
Run `docker compose up -d` from `deploy/standalone`. The stack configures
the worker certificate and manifest. Use a Linux host or VM with Landlock.

For a remote instance, select `tectonic` in `REMOTE_WORKERS` and use
`octoconv worker token create --type tectonic` on the issuer. Follow the linked
enrollment guide for fingerprint verification, key renewal and revocation.

Build the container with `docker build -t octoconv-tectonic-worker .`.
The [manifest](../schema/manifest-tectonic-convert.json) declares `octoconv.convert.tectonic`
version 1. Core must approve it before the worker can receive jobs.

## Runtime requirements

`tectonic` must be on `PATH`. The default engine budget is 271s
(`TECTONIC_ENGINE_TIMEOUT`). The default CPU budget is 271s
(`TECTONIC_ENGINE_CPU_SECONDS`). The input ceiling is 2 MiB. The default output
ceiling is 32 MiB (`TECTONIC_MAX_OUTPUT_BYTES`). The bundle path is
`TECTONIC_BUNDLE_PATH`, default `/opt/tectonic/octoconv-bundle.ttb`. Landlock uses
the tectonic ruleset from the core worker. `TECTONIC_SANDBOX_DISABLED=true` turns
filesystem confinement off and still applies the CPU budget. A sandbox setup
failure exits 78.

## Preview support

The separate [render manifest](../schema/manifest-tectonic-render.json) describes
`octoconv.render.tectonic` for LATEX to PNG.
Tectonic compiles the source before `pdftoppm` fits a page to the square.
The Standalone `tectonic` profile provisions conversion only. Check Core support
before registering a renderer. The protocol renderer uses a 1280-pixel square.
Direct converter tests can set `size` from 256 to 2048.

## Manual configuration

Build the binary from this repository with Go 1.27.3 or later.
Use one approved worker UUID and one matching manifest per process.
Mount credentials read-only. The certificate's worker UUID must match
the approved identity, and the manifest must match the approved bytes.

```bash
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
