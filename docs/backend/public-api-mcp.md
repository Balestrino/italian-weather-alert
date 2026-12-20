# Public JSON API and MCP

## Interactive documentation

Open `/docs` on the public listener (locally, `http://127.0.0.1:8080/docs`)
for Scalar's interactive reference. `/openapi.json` serves the embedded OpenAPI
contract and `/contratto.schema.json` serves its referenced response schemas.
The reference includes the five query groups below and the retained-copy
download endpoint. Requests from the reference target the current public server
directly and use its usual access rules and rate limits.

The page loads Scalar 1.85.0 from jsDelivr, so interactive rendering requires
browser access to that CDN. The JSON specifications are served locally. These
documentation routes are available only on the public listener.

The bundle is the only third-party code the public origin executes. Its
`<script>` tag names an exact version and carries a `sha384` subresource
integrity digest with `crossorigin="anonymous"`: a browser refuses to run a
file that differs from that digest, and the page then still shows its plain
link to `/openapi.json`. `/docs` is also served with a content security policy
derived from the embedded page at startup. It allows script execution only from
that exact bundle URL and from the page's own initializer (by hash), inline
styles injected by the bundle, same-origin requests, and no framing; there is
no `unsafe-inline` or `unsafe-eval` for scripts. Requests from the reference
therefore reach only the same public origin.

To change the Scalar version, edit the URL in
`internal/backend/transport/httpapi/public_docs.html` and replace the digest
with the one computed from the new file:

```sh
curl -fsS https://cdn.jsdelivr.net/npm/@scalar/api-reference@<version>/dist/browser/standalone.js \
  | openssl dgst -sha384 -binary | openssl base64 -A
```

Then load `/docs` in a browser and confirm that the six endpoints render and
the console reports no content security policy violation; a new release can
need a different policy. The 28 November 2026 check used headless Chromium
against a local public handler: the reference rendered all six endpoints with
no violation, and a deliberately wrong digest left only the plain link. That
check did not send a request from the reference's interactive client.

In development the public host port binds to `0.0.0.0`. Restrict incoming
traffic to the two approved NetBird readers with a host filter. Use the
VM's mesh address for `/docs`, JSON API and MCP on the same origin.
Keep the filter in sync with `IWA_PUBLIC_PORT`. Staging/production public ports
and every administrative host port remain on loopback.

For remote development use the [NetBird access guide](../operations/private-access.md).
The example SSH forward serves Scalar at `http://127.0.0.1:18080/docs`. For
private HTTPS, give the public listener a separate hostname and forward its
whole origin. Verify that `/docs`, `/openapi.json` and `/mcp` use that origin.
Keep administrative paths unavailable there. To roll back, remove only the
dedicated API route and verify administration and status still work.

The 2 October 2026 development browser check rendered all six documented
endpoints through the private proxy in use at the time and preserved the
existing routes. Recheck each new route separately. Keep environment
addresses and rollback captures private.

Integration follows the [Scalar HTML/JS documentation](https://scalar.com/products/api-references/integrations/html-js).

Task 6.2 exposes the five read-only query groups from `internal/publicquery`
on the public listener. Access is anonymous: neither HTTP nor MCP requires an
account, API key, or authorization header.

## Public surface

| Query group | JSON API | MCP tool |
| --- | --- | --- |
| Municipality and zone discovery | `GET /v1/municipalities` | `discover_municipalities` |
| Municipality situation | `GET /v1/municipalities/{istat}/situation` | `get_municipality_situation` |
| Document, measure, or regional search | `GET /v1/search` | `search_alerts` |
| Document and retained versions | `GET /v1/documents/{id}` | `get_document` |
| Source coverage and updating | `GET /v1/sources/coverage` | `get_source_coverage` |

Every operation uses the same application dispatcher for parsing temporal
boundaries, calling the read-only query interface, constructing `data`/`meta`
or error envelopes, and mapping failures. Successful metadata includes a
content-derived `dataset_version`, evaluation and delivery times, history
bounds/gaps, limitations, view expiry, and a null next cursor. MCP application
failures carry the same structured error and set `isError=true`; protocol
failures remain protocol errors.

The MCP endpoint is `/mcp`, using stateless Streamable HTTP and protocol
`2026-07-28`. The official Go SDK supplies `server/discover`, standard method
and name header validation, and JSON-RPC handling. The service additionally
rejects other protocol versions, limits request bodies, propagates disconnect
cancellation, and applies Go cross-origin protection. The five descriptors and
their complete input/output JSON Schemas are embedded directly from the
reviewed `api/public/mcp-tools.json` artifact.

Only the public role registers these routes and tools. The administrative role
does not register `/v1` or `/mcp`; the public query interface has no collection,
inference, source mutation, or administration method. Public calls therefore
cannot schedule upstream work through this transport.

## Deliberate current boundaries

Task 6.2 does not claim the later operational controls are complete. Task 6.3
adds the [shared public request budget and response cap](public-limits.md).
Task 6.4 adds [persistent consistent views and authenticated cursors](public-views.md),
so `dataset_version`, `page_size`, and `cursor` now share snapshots across both
interfaces. Task 6.5 adds [application-mediated retained-copy access](public-copies.md),
disabled by default and reauthorized at each delivery. Task 6.6 publishes
[verified API/MCP consumer examples](public-usage.md) for all five groups.

## Verification

Run from the repository root:

```sh
go test ./internal/backend/transport/httpapi ./internal/backoffice -run 'TestPublic' -v
go test -race ./...
go vet ./...
docker build -t iwa-app:task-6.2 .
openspec validate define-toscana-alert-service --strict
```

The server test connects through `httptest.Server` with the official MCP Go
client, negotiates protocol `2026-07-28`, lists exactly the five reviewed tools,
and calls every tool. For identical explicit `evaluation_time` and `known_at`,
each structured MCP result is compared with the corresponding anonymous JSON
API response. Tests also cover structured MCP application errors, exact
read-only annotations, legacy-protocol rejection, cross-origin rejection, and
absence of public routes/tools from the administrative listener. The fake used
at this transport boundary implements only the five read methods and verifies
exactly one application call per API/MCP request; the separate task-6.1
PostgreSQL fixture verifies that those shared queries do not change collection
or inference records.

The task-6.6 example verification additionally executes the published JSON
examples against a local service, rejects administrative paths on the public
listener, checks that no generated-safety field is present in the public MCP
schemas, and uses the PostgreSQL fixture to prove a retained internal DPC
comparison document remains absent from public search and coverage.

## Development publication

Explicit development installations can publish manually selected municipalities,
including their applicable regional products, before production acceptance.
`development_publication` on discovery/coverage records and `meta.limitations`
identify this scope; situation source products retain pending acceptance. Revocation
expires saved views and cursors on API and MCP. See [operator controls and limits](../operations/development-publication.md).

## Situation response

`GET /v1/municipalities/{municipality_istat}/situation` and
`get_municipality_situation` return the same `data` shape:

```json
{
  "municipality": {"istat": "050004", "name": "Calcinaia", "zones": ["A4"]},
  "processed_data": {
    "summary": "Conclusions supported by the available sources.",
    "regional_alerts": [],
    "local_measures": [],
    "operational_phases": [],
    "references": []
  },
  "source_summaries": {
    "regional": {"name": "Regione Toscana / CFR", "status": "not_collected", "summary": "No publishable data in this view.", "products": []},
    "municipal": {"name": "Comune di Calcinaia", "status": "not_collected", "summary": "No publishable data in this view.", "products": []},
    "cittadino_informato": {"name": "Cittadino Informato", "status": "not_collected", "summary": "No publishable data in this view.", "products": []}
  }
}
```

This illustrates structure only, not the live Calcinaia contents. The usual `meta`
envelope retains evaluation/view/history/cursor information. Processed facts carry
`status`, `reliability`, compact `validity`, affected `limitations` and
`reference_ids`; references identify exact documents, versions, official URLs and
PDF pages. `supported` describes interpreted evidence, not source acceptance.
An `undetermined` measure is documented but cannot be confirmed in force. Regional
`not_applicable` remains distinct from green and unknown. Conclusions describe
prepared evidence and never generate conduct advice.

Supported vigilance facts in both regional search and `processed_data.regional_alerts`
can carry optional `weather`: `phenomenon`, `graphical_status` (`depicted`,
`not_depicted`, `unresolved`) and `under_evaluation` from the HTML table. Rainfall
also carries literal `rainfall_band`, `total_rainfall_band`, `total_period`,
`unit: "mm"` and `amount_scope: "area_average"`. The total describes the PDF's
cumulative period rather than the daily validity. Both hydrological risk categories
share the rainfall observation. Vigilance warning levels stay `not_applicable`;
`not_depicted` never establishes absence of risk. Older projections can omit
`weather`. See [graphical interpretation and verification](../operations/cfr-graphics.md).

Each source summary states its contents and data availability; individual
products preserve check timestamps and `coverage_status`. `available` identifies
fresh available acquisitions, not complete interpretation or accepted coverage.
`partial` can indicate mixed availability or delayed checks. No acquired/publishable
platform data is `not_collected`, not proof that the platform has no notices.
No isolated trial or private channel contents are inserted into this view.

This replaces the former raw top-level situation lists. Consumers should use
`processed_data.local_measures`, `processed_data.regional_alerts` and
`processed_data.operational_phases`. Full document metadata, verification receipts
and detailed quality/coverage remain in search, document and coverage operations.
The status frontend consumes coverage and does not depend on the changed fields.
See [snapshot pagination](public-views.md) for cursor transition and repeatable
full-scope summaries.
