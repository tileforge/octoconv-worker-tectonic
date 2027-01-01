# 🐙 OctoConv Tectonic Worker

Compile a LaTeX document or a multi-file project into a PDF with Tectonic and a
local bundle of TeX resources.

<p align="center">
  <picture>
    <source media="(max-width: 600px)" srcset="assets/readme/hero-mobile.svg">
    <img src="assets/readme/hero.svg" width="100%"
         alt="A LaTeX source file becomes a typeset PDF.">
  </picture>
</p>

[Quick start](#quick-start) · [Formats](#formats-and-options) · [PNG previews](#png-previews) ·
[Worker setup](docs/worker.md) · [Manifest](schema/manifest-tectonic-convert.json)

## Quick start

**Run the worker** on a Linux host or VM with Landlock.
From the root of a fresh [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, run

```sh
./octoconv install --profiles tectonic
```

**Existing installation.** Changing profiles can restart Core. During a
maintenance window, stop new submissions, [pause active roles](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#pause-for-maintenance)
and wait for running jobs to finish. Add `tectonic` to `COMPOSE_PROFILES`
in `deploy/standalone/.env`, keeping the profiles already enabled.
From `deploy/standalone`, run `(unset COMPOSE_PROFILES && docker compose up -d --build)`
so the shell does not override the saved list. Check worker sessions
and resume only the roles you paused.

**Typeset an equation.** Save this as `paper.tex`.

```tex
\documentclass{article}
\begin{document}
$E=mc^2$
\end{document}
```

From the input directory, use Bash, curl and a
[client key](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access).

```bash
# Use curl 7.76 or later for --fail-with-body.
# Use a trusted host. Before entering a key, check that Core owns the
# loopback port with docker compose ps core in deploy/standalone.
# Set API_PORT to the published port if it differs from 8090.
API="http://127.0.0.1:${API_PORT:-8090}"
read -rs -p 'OctoConv API key ' OCTOCONV_API_KEY
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs" -H @- \
  -F operation=convert -F target=pdf \
  -F file=@paper.tex
```

Enter the `job_id` from the response to [check the job](https://github.com/tileforge/octoconv/blob/main/docs/API.md).

```bash
read -r -p 'Job ID ' JOB_ID
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs/$JOB_ID" -H @-
```

Repeat the status request while the job is `queued` or `active`. If it
fails, check `error_code`. When the status is `done`, open `download_url`
to get a PDF with the equation *E = mc²* on the first page.
Verify signed downloads with the [installation CA](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access). Send the API key only to Core.

## Formats and options

| Input | How to upload |
|---|---|
| One document | Send the main `.tex` file first |
| A project | Append supporting files as additional `file` fields |

For `operation=convert`, choose `target=pdf` and omit `opts`. Core reads
the format from the first filename. Reserve the `source` field for ZIP
input. The worker compiles the first file and places the others beside
it. Use distinct, plain filenames and relative references.

Upload up to **32 files** totaling **2 MiB**. The default PDF limit is
32 MiB. Tectonic works offline, so a package missing from the local bundle
can cause a job to fail. Check the [supported packages and limits](docs/TYPESETTING.md).

## PNG previews

Enable [`tectonic-render`](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#enable-png-previews)
for a page preview. Check `operations.render.tectonic` in `GET /v1/formats`.
Send the same file or project with `operation=render` and `target=png`,
omitting `opts`. Tectonic typesets the `latex` source and `pdftoppm`
rasterizes a page.

The [render manifest](schema/manifest-tectonic-render.json) for
`octoconv.render.tectonic` has an empty `parameter_schema`, so previews
are 1280 × 1280 pixels. Direct converter calls can set `size` from
256 to 2048 pixels.

## Run a worker

[Setup and runtime limits](docs/worker.md) cover local builds, manual mTLS
configuration and the engine dependencies. For a worker on another machine,
follow [remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md) with role `tectonic`.

## Optional resource metrics

Set `OCTOCONV_WORKER_METRICS=1` inside a dedicated container with a private
cgroup v2 namespace to report CPU usage, memory and process uptime to Core.
100% CPU represents one logical CPU. Set `OCTOCONV_WORKER_VERSION` to an
optional build identifier. Unsupported counters are omitted. By default
the worker sends the original protocol v2 heartbeat.

## Development

From the repository root with [mise](https://mise.jdx.dev/), run

```sh
mise install
mise run build
mise run lint
mise run test
```

The worker binary goes into `bin/`. The tasks use Go's existing build,
vet and test commands.

With or without mise, install Poppler (`poppler-utils` on Debian).
The render tests require `pdftoppm` on `PATH`. From the repository root run

```bash
go build ./...
go vet ./...
go test ./...
```

## License

This repository does not specify a project license.
