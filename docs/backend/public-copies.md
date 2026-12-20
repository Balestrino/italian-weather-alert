# Application-mediated retained copies

Task 6.5 adds one public content route for an exact retained document version:

```text
GET /v1/documents/{document_id}/versions/{version_id}/content
```

The route is disabled by default. Enabling the global switch is necessary but
not sufficient: the document's source must still be publicly enabled and its
**current active configuration** must record `policy.copies_permitted=true`.
That permission already requires evidenced retention and publication policy in
the registry. A current restriction always wins over a link stored in an older
query view.

When authorized, every `Document.copy_url` is the configured public origin plus
the exact document/version path. It is never a RustFS URL, object key, presigned
URL or mutable official-source URL. The content handler repeats current policy
authorization, looks up the original resource for that exact version, reads it
through the internal document store and verifies byte length and SHA-256 before
delivery. Responses use `Content-Disposition: attachment`, `nosniff`, an exact
SHA-256 ETag and `Cache-Control: no-store`. The normal shared per-IP public
budget applies.

Disabled access returns `copy_access_disabled` (403). A source-level or current
publication restriction returns `copy_access_restricted` (403), an unknown
document/version returns `unknown_identifier` (404), and database/object or
integrity failure returns `service_unavailable` (503). Document metadata and
its official link remain available with `copy_url=null` when copies are denied;
interpretation failure does not erase either metadata or retained bytes.

## Configuration and isolation

| Variable | Default | Meaning |
| --- | --- | --- |
| `IWA_PUBLIC_COPY_ACCESS_ENABLED` | `false` | global application gate |
| `IWA_PUBLIC_BASE_URL` | empty | required HTTP(S) origin when enabled |
| `IWA_RUSTFS_*` secret files | only when enabled | read retained objects only after authorization |

By default public receives no object secrets. Before enabling copies,
create a dedicated RustFS user in the private IAM administration interface
and attach only [this policy](../../deploy/public-copies-policy.json).
Use the [RustFS IAM guide](https://docs.rustfs.com/en/security-compliance/iam).
Keep the console private. The account can read all objects under
`iwa-originals/sha256/`, including unpublished originals if a key is known.
It cannot list, upload or delete them. The application still authorizes each
request. Never copy the root keys into the reader files.

Place its access key in `public_rustfs_access_key` and secret in
`public_rustfs_secret_key` under the environment's protected secrets directory,
readable by the container UID. Set `IWA_PUBLIC_COPY_ACCESS_ENABLED=true`
and `IWA_PUBLIC_BASE_URL` in the selected environment file.
`scripts/compose-env.sh` includes the [copy overlay](../../deploy/compose.public-copies.yaml)
automatically. Recreate public and check a permitted and a denied document.
To disable, set the flag to false, recreate public and revoke the IAM user.

Source restrictions are data, not deployment toggles: operators must
activate an evidenced configuration with `copies_permitted=true`; the global
switch cannot override a source prohibition.

## Verification

```sh
go test ./internal/backend/publiccopy ./internal/backend/transport/httpapi ./internal/backoffice ./internal/backend/config
go test -tags=integration ./internal/backend/publicquery -run TestFiveSharedPublicQueryGroups -v
go test -race ./...
go vet ./...
docker compose config --quiet
```

Server tests verify exact IDs/bytes, security and cache headers, shared request
accounting, all contract error mappings, and removal of links from an existing
dataset view after policy revocation without rerunning the domain query. The
isolated PostgreSQL/object fixture enables copies for the municipal source but
not the regional source, reads two stable-URL versions by exact ID, and confirms
that the newer uninterpreted version retains its official URL, metadata and
bytes. Default-off and source-restricted reads are denied. Compose verification
continues to assert that RustFS has no published host port and that secret
values do not appear in rendered configuration, logs or responses.
