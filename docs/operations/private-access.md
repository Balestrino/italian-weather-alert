# Private access over NetBird

The backoffice has **no application login**. Keep the host port on loopback and
the Compose listener on its [dedicated ingress](environments.md#network-isolation).
Only authorized operators may reach it. Host and Origin checks protect the
browser but do not authenticate a device.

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
Development's public service also listens on other host interfaces. Adding
a private URL leaves existing LAN access unchanged.

## Configure private HTTPS

Use distinct hostnames for each environment and surface. Forward the whole
origin to its own upstream so assets, forms and API requests stay together.
Restrict the admin hostname to the designated operator group. Review effective
[NetBird policies](https://docs.netbird.io/manage/access-control/manage-network-access)
including overlapping groups and broad allow rules.

- With [NetBird Reverse Proxy](https://docs.netbird.io/manage/reverse-proxy),
  require a cluster with the `Private` capability, select **NetBird-Only Access**
  for the intended group and enable **Pass Host Header**. Check upstream
  reachability from the proxy's actual network namespace. **Direct Upstream**
  uses the proxy host's network. A remote host or isolated proxy container
  cannot use its own loopback to reach this VM's admin port.
- Alternatively run a host-local HTTPS proxy bound only to the VM's NetBird
  address. Restrict its listener to authorized peers, serve the exact reviewed
  hostname, reject unknown hosts and preserve the original Host and Origin.
  Check IPv4, IPv6 and automatic HTTP redirects for unintended listeners.

Verify DNS, the certificate chain and hostname from an operator device, and
record who renews the certificate and how renewal is monitored. If any check
fails, keep SSH access and leave the private route disabled. Never publish
the dashboard on a public proxy or expand the backend bind address.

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

Enable only the reviewed routes. Record results privately for each environment.

1. From an authorized peer, verify HTTPS without a certificate exception,
   dashboard navigation, assets and `/admin/status`. Use disposable data to
   test form submissions and cross-origin rejection.
2. Confirm that an excluded peer and a device outside NetBird cannot open
   the dashboard. No remote device should reach the admin backend port
   directly. A successful request from the VM itself cannot verify this.
3. Check status and the [public API contract](../backend/public-api-mcp.md)
   separately. Verify Scalar loads `/openapi.json` on its own origin, the
   MCP client can list public tools at `/mcp`, and `/admin/status` returns
   404 on both public surfaces. Confirm the admin tunnel still works.

If access is unexpectedly granted or service verification fails, disable
the new route immediately. Use SSH to restore the prior private policy
and local-only admin settings. Clear the private origin, select the saved
compatible admin image if necessary, and repeat the admin-only recreation
and local checks. Retest the SSH path and public separation. For a status
or Scalar proxy change, revert only that route and verify the other two
surfaces. Keep recovery records separate from the VM backup.
