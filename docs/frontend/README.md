# Public system-status frontend

`internal/frontend` and `cmd/iwa-frontend` provide an independent, server-rendered
status page. It reports public backend availability, source publication state,
declared coverage and updating information separately. It supports public API
cursor pagination and works without JavaScript.

This MVP describes current observations. It is not an uptime history or a browser
for alerts and municipal measures. Empty coverage is not an all-clear result;
pending, suspended, delayed and unavailable information remains visible. API
response time and each source's last complete check have separate labels.

## Run locally

From the repository root, with a public backend on port 8080:

```sh
go run ./cmd/iwa-frontend
```

Open `http://127.0.0.1:8082/`. The page remains usable when that backend is offline.

| Variable | Default | Purpose |
| --- | --- | --- |
| `IWA_PUBLIC_BACKEND_URL` | `http://127.0.0.1:8080` | Public backend HTTP(S) origin, without credentials, path, query or fragment |
| `IWA_FRONTEND_LISTEN` | `127.0.0.1:8082` | Frontend listener |
| `IWA_FRONTEND_CACHE_SECONDS` | `15` | How long one backend read is reused for all visitors (1–300) |
| `IWA_FRONTEND_PAGE_READS_PER_MINUTE` | `40` | Backend reads allowed per minute for later coverage pages (1–600) |

The frontend requires no IWA database, storage, crawler or provider secrets. It
only reads fixed public endpoints, does not follow redirects and does not proxy
visitor-selected URLs. The frontend allows four seconds for readiness and twelve
seconds for each coverage read, including later pages. The two sequential
reads have a seventeen-second page deadline. Each successful response
remains limited to 2 MiB.

## Bounded backend reads

All coverage reads share the frontend server's upstream IP budget, so the
frontend keeps the number of backend reads independent of the number of
visitors:

- Backend availability and the first coverage page are each read at most once
  per `IWA_FRONTEND_CACHE_SECONDS`. Visitors arriving together share one read.
  A failed read is kept for the same interval, as a failure, and then retried;
  it is never replaced by an earlier success.
- A later page is read only for a cursor this frontend issued in a page it
  rendered. It is read once and then served from memory, because a later page
  is a snapshot of a saved view. The frontend remembers up to 256 cursors for
  30 minutes; any other cursor shows "Pagina scaduta. Riparti dalla prima
  pagina." without a backend read.
- Later-page reads are limited to `IWA_FRONTEND_PAGE_READS_PER_MINUTE`. Beyond
  it, later pages report temporary limitation while the first page stays
  available.

The page shows when the displayed read was made, not when the page was
rendered. The worst case is `2 × 60 / interval + page rate` backend reads per
minute: 48 with the defaults, of which only the coverage reads count against
the public listener's default allowance of 120. Keep the sum below that
allowance when changing either setting. The cache lives in one process and is
empty after a restart. Responses to visitors stay `Cache-Control: no-store`.

The frontend does not identify or throttle individual visitors; it sees its
reverse proxy, not the visitor. Per-visitor throttling belongs to that proxy.

The frontend's `/health/live` and `/health/ready` describe its own process.
Backend readiness is reported separately on the page. A backend-process failure
can be displayed; a shared-host outage can still make both services unreachable.

## Optional Compose project

[compose.frontend.yaml](../../deploy/compose.frontend.yaml) is a **standalone**
project. It is not an overlay for the core stack and is not managed by
`scripts/compose-env.sh`. Keeping its own project avoids changing the existing
development/staging/production service inventories and validation scripts.

Prepare an ignored frontend configuration:

```sh
install -m 600 deploy/frontend.env.example .local/frontend.env
docker compose --env-file .local/frontend.env -f deploy/compose.frontend.yaml --profile public-frontend config --quiet
```

The example attaches only to the development listener network `iwa_listeners`.
That external network must already exist. For staging or production select the
corresponding `<project>_listeners` network, an unused loopback frontend port,
a distinct frontend project name, and the tested/approved image. The frontend
mounts no secrets and has no database-network connection or startup dependency
on backend readiness.

After selecting an image that includes `/iwa-frontend`, deliberately start it:

```sh
docker compose --env-file .local/frontend.env -f deploy/compose.frontend.yaml --profile public-frontend up -d --pull never frontend
```

This example publishes the frontend on loopback only. To view it from another
workstation, use the [status forward or private HTTPS route](../operations/private-access.md).
Keep the frontend separate from administration. Public routing, TLS and
production activation remain explicit deployment work. See
[release operations](../operations/releases.md). To deploy on a separate host,
use the command with the backend's public HTTPS origin and an appropriate local
listener/proxy instead of attaching to this same-host external network.

## Verification

```sh
go test -race ./internal/frontend
go build -o bin/iwa-frontend ./cmd/iwa-frontend
```

Synthetic tests verify delayed sources alongside healthy service availability,
escaping, separate timestamps, empty versus failed reads, expired cursors,
rate limits, oversized/malformed responses, backend outage, cancellation,
redirect rejection, cursor preservation and private-route isolation. They also
verify that concurrent visitors share one availability and one coverage read,
that only issued cursors reach the backend, that the later-page rate leaves the
first page available and that a failure is neither shown as success nor retried
inside its interval.
