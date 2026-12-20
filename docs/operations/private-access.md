# Private access over NetBird

The backoffice requires HTTP Basic authentication with username `admin`
and the generated `admin_password` from the selected environment's private
secrets directory. Native admin startup reads `IWA_ADMIN_PASSWORD_FILE`.
Use a password manager and keep credentials out of URLs, shell arguments
and logs. Use only loopback, an SSH forward or a private HTTPS proxy that
passes Authorization to the backend. [Basic authentication](https://datatracker.ietf.org/doc/html/rfc7617)
does not encrypt credentials. This shared login provides no individual
attribution. Rotate it when access changes and recreate admin.

Keep the port on loopback with [dedicated ingress](environments.md#network-isolation).
Host and Origin checks apply before the challenge. Verify HTTP 401 without
credentials and HTTP 200 with `curl --user admin http://127.0.0.1:8081/admin/status`
using the interactive prompt. Only exact GET and HEAD requests to
`/health/live` and `/health/ready` are exempt from the password check.

## Development API for two readers

Use the existing NetBird network and the optional systemd relay below.
The development API shares TCP 8080 with MCP and Scalar.
An allowed reader can reach the entire public listener, including other
published municipalities. The example below requests only Calcinaia.

1. In [NetBird access control](https://docs.netbird.io/manage/access-control/manage-network-access),
   allow one-way TCP 8080 from a group containing exactly the two reader peers
   to a group containing only the development VM. Review overlapping allows.
   Keep operator SSH access separate. Never grant direct access to 8081 or 8082.
2. Check both reader identities and their NetBird IPv4 addresses against
   the management console. Confirm that the VM and readers see each other
   and that the VM name resolves to its mesh address on both readers.
   Recheck the list whenever a peer is replaced or an address changes.
3. Restrict host ingress as described below. Configure the clients with
   the VM's NetBird name or confirmed NetBird IPv4. Use HTTP only inside
   the tunnel or on loopback. Disable HTTP proxying for this endpoint.
   Do not fall back to the LAN address.

On each reader, set `IWA_BASE_URL` to the actual origin, for example
`http://vm.example.test:8080`. Run the self-contained Python 3 check
from the repository root or copy the single script to that machine.

```sh
python3 scripts/check_municipality_access.py
```

The check expects readiness, HTTP 404 for administration, and a valid
`GET /v1/municipalities/050004/situation` response. It bypasses environment
proxies and refuses redirects. For interpretation and pagination, consult
the [API contract](../backend/public-api-mcp.md) and [view rules](../backend/public-views.md).
Check source status, evaluation time, limitations and remaining pages before
using a result. An error or incomplete response cannot establish an all-clear.

## Host ingress on Linux

Docker publishes only on loopback. The optional relay uses the mesh IPv4. The
[example nftables table](../../deploy/iwa-api-filter.nft.example) filters
incoming packets to local TCP 8080 before [Docker port translation](https://docs.docker.com/engine/network/packet-filtering-firewalls/).
It permits only the reviewed source pair on the mesh interface to the
VM's mesh IPv4. Local requests and internal container-to-container calls
continue separately. The filter also denies IPv6 ingress to this port.

On a systemd host with nftables support for `destroy table`, save the current
rules privately. Check for a prior installation before replacing any unit. Copy
the example to a private file, replace the sample addresses, and check the
interface name and published port. Install this before publishing the port.

```sh
sudo nft --check --file .local/iwa-api-filter.nft
sudo install -m 0600 .local/iwa-api-filter.nft /etc/iwa-api-filter.nft
sudo install -m 0644 deploy/iwa-api-filter.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now iwa-api-filter.service
sudo nft list table inet iwa_api
```

After the [listener upgrade](environments.md#upgrade-listener-credentials),
verify Docker publishes the API only on 127.0.0.1. For direct readers copy
[the socket template](../../deploy/iwa-api-reader.socket) to
`.local/iwa-api-reader.socket` and set the same mesh IPv4, port and device
as in the filter. Keep a single explicit address. Check the
[relay service](../../deploy/iwa-api-reader.service) binary path and match
the destination to the Docker loopback port. Both readers share the relay's
request budget. Keep trusted proxies empty for this route.

```sh
sudo install -m 0644 .local/iwa-api-reader.socket deploy/iwa-api-reader.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now iwa-api-reader.socket
sudo systemctl status iwa-api-reader.socket
sudo nft list table inet iwa_api
```

The [filter unit](../../deploy/iwa-api-filter.service) runs before Docker.
The socket requires it, reapplies the filter before binding and listens only
on the selected device. A missing mesh address or failed filter load leaves
local access available. Start the socket again when the prerequisites recover.
Check after reboot and firewall changes. An out-of-band ruleset flush does
not stop a running socket. If rules are missing, immediately run
`sudo systemctl stop iwa-api-reader.socket iwa-api-reader.service`,
reload the reviewed filter and recheck clients after restarting the socket.
For rollback disable the socket with `sudo systemctl disable --now iwa-api-reader.socket`
and use SSH. Never flush the host ruleset to update this table.

## Start with SSH

From a separate operator workstation on NetBird, verify the VM's peer name and
SSH host key. Set `IWA_SSH_TARGET` on the workstation to the approved operating
system account and peer name, for example `operator@vm.example.test`. Check
the effective NetBird rules for SSH and the account's forwarding permissions.
Use [OpenSSH local forwarding](https://man.openbsd.org/ssh) to the VM's SSH
server. This works independently of the HTTPS proxy.

Each command runs in its own terminal. Start only the forwards needed. If
your local ports are in use, change the first port and the browser URL.
Replace the last port with the selected environment's actual host port.

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:18081:127.0.0.1:8081 "$IWA_SSH_TARGET"
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:18082:127.0.0.1:8082 "$IWA_SSH_TARGET"
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:18080:127.0.0.1:8080 "$IWA_SSH_TARGET"
```

| Surface | Workstation URL via SSH | Example private HTTPS URL | Development upstream on the VM |
| --- | --- | --- | --- |
| Administration | `http://127.0.0.1:18081/admin/` | `https://admin.example.test/admin/` | `http://127.0.0.1:8081` |
| Optional status frontend | `http://127.0.0.1:18082/` | `https://status.example.test/` | `http://127.0.0.1:8082` |
| Scalar, OpenAPI and MCP | `http://127.0.0.1:18080/docs` | `https://api.example.test/docs` | `http://127.0.0.1:8080` |

Open the selected page to verify the destination responds. Keep the admin
tunnel and an independent recovery session open during changes. Close each
forward with Ctrl+C when finished. The frontend is a separate project.
Development uses SSH forwarding for administration. Keep
`IWA_ADMIN_PRIVATE_ORIGIN=` empty. The HTTPS examples above apply only
to a separately approved private proxy with trusted TLS, host preservation,
restricted operator access and a verified renewal path.

## Migrate the selected environment

Save the previous admin image, private environment file, container identities,
proxy routes and group policies outside Git. Verify image compatibility with
the deployed schema. A change of access path requires no data migration.

In the ignored `.local/<environment>.env`, remove the former provider-specific
admin origin setting. Set `IWA_ADMIN_PRIVATE_ORIGIN=` for local and SSH access
only. For an approved private route supply **one** exact origin, for example
`IWA_ADMIN_PRIVATE_ORIGIN=https://admin.example.test`. Use a lowercase
ASCII hostname with at least two DNS labels and no final dot. Omit port 443.
Write other ports as decimal digits without leading zeros. Include the port
exactly as the browser sends it, for example `https://admin.example.test:8443`.
Omit the trailing slash. Wildcards, IP literals, credentials, paths, query
strings and fragments are invalid. Only admin receives this setting.
An invalid nonempty value prevents admin startup. Test the chosen origin on a
disposable instance before touching the selected deployment.

For an authorized development change, select the prepared `IWA_ADMIN_IMAGE`
in the private file and run the following from the repository root on the VM.
Keep the new proxy route disabled until local checks pass.

```sh
scripts/compose-env.sh development config --quiet
python3 scripts/check-deployment-config.py --environment development
scripts/compose-env.sh development up -d --no-deps --no-build --pull never --wait --wait-timeout 180 admin
python3 scripts/check-deployment-config.py --environment development --runtime
python3 scripts/smoke-compose.py development
```

Compare the intended setting with the resolved and running admin configuration
privately. Confirm that all other service identities are unchanged. Staging and
production settings require separate authorization. Editing an inactive
environment's settings does not require starting it.

## Acceptance and recovery

- Check both readers independently. Test denial from an excluded peer and
  the LAN. Inspect the counters with `sudo nft list table inet iwa_api`.
  A request from the VM itself only verifies local operation.
- From an authorized workstation, verify the SSH forward, dashboard assets
  and `/admin/status`. Verify direct access to 8081 and 8082 remains closed.
  Check the frontend and Scalar separately, including `/openapi.json`,
  MCP tool listing and HTTP 404 for admin routes on public surfaces.
- If the reader list is wrong, withdraw the NetBird grant and restore the
  last reviewed filter file. Validate and reload it, then repeat both
  allowed and denied checks. Keep the LAN closed during recovery.
- On dashboard failure, keep the external origin empty, restore the saved
  compatible admin image if needed and repeat the admin-only commands.
  Record results privately and keep recovery instructions off the VM too.
