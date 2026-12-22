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

[Quick start](#quick-start) · [Formats](#formats-and-options) · [Worker setup](docs/worker.md) · [Manifest](schema/manifest-tectonic-convert.json)

## Formats and options

| Input | How to upload |
|---|---|
| One document | Send the main `.tex` file first |
| A project | Append supporting files as additional `file` fields |

The manifest accepts up to **32 files** in total. The worker compiles
the file at ordinal 0 and places the other inputs beside it. Use distinct
filenames and relative references. The only output is PDF. The worker
rejects nonempty assignment parameters. See the
[typesetting guide](docs/TYPESETTING.md) for bundle and execution limits.

## Quick start

In an [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, add `tectonic` to
`COMPOSE_PROFILES` in `deploy/standalone/.env`. Keep any existing profiles.
Run `docker compose up -d --build` from `deploy/standalone`. The stack configures
the worker certificate and manifest. Use a Linux host or VM with Landlock.

Save the following LaTeX source as `paper.tex`.

```tex
\documentclass{article}
\begin{document}
$E=mc^2$
\end{document}
```

From the input directory, submit the job with Bash and curl. Use a client
key from [Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access).

```bash
API=http://127.0.0.1:8090
read -rs -p 'OctoConv API key ' OCTOCONV_API_KEY
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -fsS "$API/v1/jobs" -H @- \
  -F operation=convert -F target=pdf -F source=latex \
  -F file=@paper.tex
```

Use the returned `job_id` to [check the job](https://github.com/tileforge/octoconv/blob/main/docs/API.md) with the same key.

**Expected result** — A typeset PDF. Once the job is `done`, follow the signed
download link using your installation's trusted CA.

## PNG previews

Use a checkout that includes the
[Standalone preview profiles](https://github.com/tileforge/octoconv/blob/e73325bf99b91a1299435069bf6a5ced7a6eb4cb/deploy/standalone/README.md#enable-png-previews)
from [Core #164](https://github.com/tileforge/octoconv/pull/164).
Add `tectonic-render` to `COMPOSE_PROFILES`.
It uses the separate [render manifest](schema/manifest-tectonic-render.json)
for `octoconv.render.tectonic`. Check `operations.render.tectonic` in
`GET /v1/formats` and submit `operation=render` with `target=png`.
Omit conversion options.
For this `latex` to `png` path, Tectonic typesets the source and `pdftoppm`
rasterizes a page. The manifest's empty `parameter_schema` leaves the
preview at 1280 × 1280 pixels. Direct converter calls can set `size`
from 256 to 2048 pixels.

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
