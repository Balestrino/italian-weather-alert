# Software releases, images and production recovery

This is the public procedure for preparing and checking an IWA release. The production Compose project is configured on the same VM as development and staging but has not been started; PBS backup and public source readiness remain open. Keep actual hostnames, credentials, backup records and approval evidence in private operational records. The [environment guide](environments.md) describes all three projects.

## Versioned software releases

### Listener security upgrade

Before replacing either listener, follow the
[credential migration and rollback](environments.md#upgrade-listener-credentials).
Rehearse both listeners with the release image. Reapply grants after restore.

### Unreleased storage changes

Before deploying a revision containing `bound-evidence-storage`, verify the
[backup and restore prerequisites](pbs-recovery.md). Apply the additive
migrations and upgrade all readers, including the backup worker, before
enabling compressed writes. An older reader cannot open a gzip original.
Follow the [storage rollout and rollback procedure](evidence-storage.md)
before reverting to a raw-only image. The daily timer is installed separately.

### Published versions

The current minor release is [v0.4.0](../releases/v0.4.0.md), with indexed and batched public reads, completed supported CFR graphical interpretation, municipal interpretation repairs, audited archive recovery and ordinary scoped platform comparisons. Its upgrade notes cover additive migrations, processing replica replacement, development public-image selection and the security dependency update. The [v0.3.0 release](../releases/v0.3.0.md) introduced the current situation response shape and evidence-bound verification; the [v0.2.0 release](../releases/v0.2.0.md) introduced disabled-by-default embedding controls. Their consumer and upgrade requirements still apply when upgrading from earlier releases.

The first software release is [v0.1.0](../releases/v0.1.0.md), an internal-pilot baseline. The [v0.1.2 patch](../releases/v0.1.2.md) adds reviewed municipal attachment handling, Cascina interpretation reuse and backoffice improvements, including the background and territorial controls described in the earlier [v0.1.1 preparation notes](../releases/v0.1.1.md). A Git tag and GitHub release identify published source code. Image publication and production activation follow the separate checks below.

Prepare software releases on `dev`: move the dated entries being released from `CHANGELOG.md` into a version/date section, keep exactly one `## Unreleased` section for future changes, and add a new dated entry describing the release preparation. Keep the release notes concise, covering the available features, installation references and known limits. Preserve historical entries and keep private deployment evidence out of the notes.

Run the changelog check against `origin/main`, and promote `dev` through a pull request after CI, Coverage and Security pass for its current head. Use a merge commit to retain the per-commit history. Wait for the required workflows on the merged `main` revision, then create an annotated `v<version>` tag on that exact revision and publish the reviewed notes as a GitHub release. Align `dev` with the merged `main` history before continuing development. A version below 1.0 remains subject to interface changes; notes must explicitly state the source and service readiness limits.

## Image identity and manual approval

Use one clean Git revision in the shared checkout. Run CI-equivalent tests and the checks relevant to the change. Do not change the checkout between build, staging validation and publish. Build once with:

```sh
scripts/release-image.sh build
```

The helper prints `ghcr.io/balestrino/italian-weather-alert:<full-commit-sha>`. Set `IWA_APP_IMAGE` in staging's ignored `.local/staging.env` to that exact tag. Follow the exact [staging initialization commands](environments.md#fresh-staging), which reuse that candidate for migrations, storage initialization and listener startup with rebuilding disabled. Keep the worker off unless the change requires a controlled source or inference check. Development/staging default startup excludes processing and backup; a test uses `processing-worker` explicitly and ends with `stop worker` plus `ps --all worker`. See [background selection and activation](environments.md#background-service-selection).

Every release check includes:

1. Passing Go test, race, vet, build, integration coverage and vulnerability workflows for the intended revision.
2. Successful `scripts/compose-env.sh staging config --quiet`, staging migration/storage initialization, healthy dependencies/listeners, `python3 scripts/smoke-compose.py staging`, and `python3 scripts/check-deployment-config.py --environment staging --runtime`.
3. Representative JSON API and MCP queries against known staging fixtures, truthful coverage/updating state, and absence of administration on the public listener. Check the administrative listener only from its restricted path.
4. Review of logs, failed jobs, source status and any change-specific source or inference regression. A code pass does not accept or publicly enable a source.

The ordinary [Compose smoke check](../../scripts/smoke-compose.py) changes no services. Its `staging --allow-interruption` option stops/restarts staging RustFS and belongs only on a throwaway stack or a planned staging interruption; production interruption is rejected.

After the staging checks, authenticate to GHCR using private credentials and run `scripts/release-image.sh publish`. Publication first compares the configured and running staging application image IDs/revision labels with the clean-revision candidate and refuses a mismatch before pushing. It then pushes the tested local image and prints a `ghcr.io/...@sha256:...` reference. The first GHCR package is private by default; an operator must explicitly make the image public before using anonymous production pulls. Record the Git revision, staging results, published digest, prior production digest and operator approval together. A public image contains application code, never deployment secrets. Keep at least the previous compatible digest available for rollback.

## Prepared production project and resource limits

The prepared project uses ignored `.local/production.env` and `.local/production/secrets` in the shared checkout. [The environment wrapper](../../scripts/compose-env.sh) fixes the `iwa-production` project name and adds [compose.production.yaml](../../deploy/compose.production.yaml), which removes local build directives. The example reserves loopback ports `38080` and `38081`; the proxy and private operator route have not been connected to them. The image remains a placeholder until an approved digest replaces it. `config` and `ps --all` are safe preparation checks; neither starts containers.

Every production service has a profile, so an unqualified `up` selects no service after valid image selection. An explicitly named service can activate its own profile; profiles do not constitute deployment approval. The `production` profile contains the listeners, PostgreSQL, RustFS and Crawl4AI. The `production-worker` profile is separate, and the `application-backup` profile is not used while PBS protects the VM. The initial per-container ceilings are:

| Service | RAM | CPU |
| --- | ---: | ---: |
| Public, admin | 256 MiB each | 0.5 each |
| PostgreSQL, RustFS | 768 MiB each | 1.0 each |
| Crawl4AI | 1536 MiB | 1.5 |
| Worker, when separately enabled | 768 MiB | 1.5 |
| Application backup, normally disabled | 512 MiB | 0.5 |

The five core services can reach **3.5 GiB** in aggregate; the worker adds **0.75 GiB**. These are ceilings, not measured requirements. Named volumes have no disk quota, and a container may fail if its limit is too low. Rehearse the expected workload in staging, measure host headroom and disk growth, and adjust the limits before approving production startup. Account for all environments, the OS, image-build peaks and database/object growth. Review sustained RAM or disk use above the agreed 70% threshold. Choose host expansion, adjusted limits/retention or workload scheduling from measurements before activation; a template budget alone cannot show sufficient headroom.

## Controlled fixture procedure

Use only synthetic or authorized fixtures. Keep staging workers off, leave provider keys absent, and keep notifications disabled during fixture validation. The repository already provides a reproducible synthetic transport corpus and an isolated PostgreSQL fixture covering all five query groups:

```sh
go test ./internal/backend/transport/httpapi ./internal/backoffice -run TestPublishedUsageExamplesAgainstLocalService -v
go test -tags=integration ./internal/backend/publicquery -run TestFiveSharedPublicQueryGroups -v
```

These tests create their own fixture service/database; they do not populate or modify the running staging database. They test the examples in [public-usage-examples.json](../backend/public-usage-examples.json), including retained versions, municipal measures, regional facts, coverage and public/admin separation. Record their result alongside the exact candidate's runtime checks. On fresh staging, additionally verify empty coverage/search are truthful and discover the expected MCP tool surface:

```sh
curl --fail http://127.0.0.1:28080/v1/sources/coverage
curl --fail 'http://127.0.0.1:28080/v1/search?kind=document'
curl --fail -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -H 'MCP-Protocol-Version: 2026-07-28' --data '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}' http://127.0.0.1:28080/mcp
```

For release checks requiring populated staging, prepare a consistent private synthetic database/object fixture through the documented administration and retention interfaces. Record its known records, version IDs, object hashes, expected query results and limitations. Transfer database and objects together; keep collection/inference/notifications disabled. Run the [five API/MCP examples](../backend/public-usage.md) against the selected staging ports, replacing automated fixture IDs/times with those in the reviewed fixture. Do not label automated fixture acceptance as acceptance of a real alert source. An empty staging query alone is insufficient evidence for a data-processing release.

## Production deployment

Before deployment, select the **approved digest** in `.local/production.env` and set proxy trust, public origin and private administration origin for the reviewed route. Digest syntax is enforced before image-consuming operations; local diagnostics with the preparation placeholder remain usable. Builds are rejected. Record the prior digest/configuration, a recent recoverable PBS backup and working backup alerts, and migration compatibility with the prior image. Complete concurrent-load, restore and routing readiness checks before approving initial activation.

After approval, initial startup is:

```sh
scripts/compose-env.sh production --profile production config --quiet
scripts/compose-env.sh production --profile production pull public admin postgres rustfs crawl4ai
scripts/compose-env.sh production --profile production up -d --no-build --wait --wait-timeout 180 postgres rustfs crawl4ai
scripts/compose-env.sh production --profile production run --rm --no-deps --pull never admin migrate
scripts/compose-env.sh production --profile production run --rm --no-deps --pull never admin storage-init
scripts/compose-env.sh production --profile production up -d --no-build --pull never --wait --wait-timeout 180 public admin
python3 scripts/check-deployment-config.py --environment production --runtime
python3 scripts/smoke-compose.py production
curl --fail http://127.0.0.1:38080/health/ready
curl --fail http://127.0.0.1:38081/health/ready
```

Keep remote administration restricted to the [reviewed SSH and private HTTPS paths over NetBird](private-access.md). Check external HTTPS API/MCP separately, including trusted client-address forwarding, absence of admin/configuration routes, truthful coverage/source ages and known document/evidence references. Production retains its own state; no data copy or source activation occurs as part of image promotion.

Only after provider/source settings are reviewed and collection is deliberately authorized, enable the optional worker. Use [region → municipality → source activation](environments.md#territorial-and-source-activation) through CLI or admin first, with the production environment selected explicitly. Keep the current collector until the handover is scheduled; at that handover stop its development/staging worker and verify it is stopped before starting production. The continuous collector then runs only in production; this policy does not deduplicate intentionally parallel checks.

```sh
scripts/compose-env.sh production --profile production --profile production-worker up -d --no-build --pull never worker
scripts/compose-env.sh production --profile production --profile production-worker logs --tail=100 worker
```

For example, inspect the production territorial/source choices without starting processing:

```sh
scripts/compose-env.sh production --profile production run --rm --no-deps --pull never admin region-status 09
scripts/compose-env.sh production --profile production run --rm --no-deps --pull never admin municipality-status 09 050004
scripts/compose-env.sh production --profile production run --rm --no-deps --pull never admin source-status <source-id>
```

Replace the source placeholder before execution. Source/publication flags, territorial gates and worker selection are independent. Profiles do not stop a previously running worker or prevent its `unless-stopped` recovery after a host restart. Explicit service targets can activate profiles; default exclusion alone is not a runtime stop.

Its provider key belongs in `.local/production/secrets/regolo_api_key` or the private configured path and must be readable by application UID 65532. Do not select `application-backup` while whole-VM PBS protection is in use.

## Upgrade and rollback

Validate a new candidate in staging, publish it and obtain approval for its exact digest. Record a pre-release backup and the current compatible digest/configuration. Change only the intended private image/configuration settings, then repeat production pull, migration, storage initialization, listener startup and health checks above. Update an already activated worker explicitly with its reviewed settings. Application changes may need scheduled writer interruption; migrations must remain compatible with the prior image.

For application rollback, restore the **previous compatible digest and configuration** in `.local/production.env`, pull it and recreate listeners without rebuilding:

```sh
scripts/compose-env.sh production --profile production pull public admin
scripts/compose-env.sh production --profile production up -d --no-build --pull never --wait --wait-timeout 180 public admin
python3 scripts/smoke-compose.py production
```

Roll back an activated worker separately with both profiles, and verify known evidence references, source ages and backup monitoring. Preserve additive migrations, database/object volumes and acquired evidence. The municipal state migration preserves existing configured-source eligibility without overriding explicit choices; copied data therefore still require disabled territories and stopped nonproduction workers. Once municipal disablement is used, do not run an older worker image that ignores that gate: keep processing stopped until a compatible gate-enforcing image is selected. Rolling back profiles requires inspecting resolved selection again, since old defaults may select workers. Never use `down -v` or reverse migrations as an image rollback. An incompatible/corrupt data state requires stopping writers and restoring PostgreSQL plus RustFS together; explicitly decide how to handle post-backup data.

## Roll out dependency restart policies

All services now declare `unless-stopped`, but an already created container retains its prior policy until updated. After confirming recovery protection, capture selected container image IDs/mounts/policies privately, obtain the dependency IDs using the selected wrapper's `ps -q postgres rustfs crawl4ai`, and verify their project/service labels. Apply `docker update --restart unless-stopped` only to those verified IDs. This changes restart policies without rebuilding/recreating containers or replacing volumes. Verify unchanged image IDs/mounts and run the selected runtime/readiness checks. Record prior policies for rollback.

Reboot recovery needs an actual disposable-host rehearsal, then a separately scheduled current-host restart after the restore check. A nondisruptive runtime check does not prove a host reboot or a one-hour restore target.

## Adopt the isolated networks and pinned images

The crawler and administrative networks, the crawler restrictions and the image digests are part of the service definitions. An installation created earlier keeps its old networks and images until its containers are recreated; the nondisruptive runtime check reports this as a failed isolation probe. Adoption interrupts the listeners and collection for the time of the recreate and keeps volumes and secrets.

Schedule it per environment, after confirming a recent backup and recording the current container images, networks and restart policies privately:

```sh
scripts/compose-env.sh staging up -d --no-build --pull never --wait --wait-timeout 180 postgres rustfs crawl4ai public admin
python3 scripts/check-deployment-config.py --environment staging --runtime
python3 scripts/smoke-compose.py staging
```

Recreate an activated worker separately with its own profile. Then confirm that the administrative interface answers on its published port and configured private origin, that the optional frontend still reaches the public listener, and that an ordinary collection succeeds. Rollback is the previous repository revision and the same recreate. Never use `down -v`.

## Third-party service upgrades

The December 2026 pins select PostgreSQL 16.16, RustFS 1.1.0 and Crawl4AI 0.9.6. The application uses Go 1.27.5 and Alpine 3.24 with PostgreSQL 16 client tools. Use the exact digests in Compose and the Dockerfile. Check the installed versions and available space before a rollout.

For a PostgreSQL patch update, initialize a disposable volume with the previous image, commit a fixture row, stop the server cleanly and start the candidate on the same volume. Verify the row and a new write. This passed from 16.15 to 16.16. Review the [16.16 migration notes](https://www.postgresql.org/docs/release/16.16/) for extension compatibility and affected indexes. Keep a recoverable, consistent pre-upgrade backup of both data services for rollback.

The RustFS rehearsal passed from both 1.0.0 and 1.0.7 to 1.1.0. The Crawl4AI contract passed on 0.9.6. Repeat both opt-in tests on disposable resources with the selected images present locally before adopting further upgrades.

RustFS migrates its data when a newer release starts, so treat an upgrade as one-way: **the rollback is restoring the object volume from the backup taken before the rollout, not returning to the previous image.** Restore PostgreSQL and RustFS together from the same point.

```sh
docker pull rustfs/rustfs:<new>
IWA_RUSTFS_UPGRADE_FROM=rustfs/rustfs:<current> IWA_RUSTFS_UPGRADE_TO=rustfs/rustfs:<new> \
  go test -tags=integration ./internal/backend/documents -run TestRustFSUpgradeKeepsObjects -v
```

The test stores objects with the current version, starts the new version on the same volume and requires identical content, a new write and a read. After it passes, change the pin in `compose.yaml` and the tag named by the integration helpers together; the deployment check rejects a mismatch. Take a fresh backup before each environment's rollout, then verify a sample of retained originals referenced by the database.

Crawl4AI keeps no state. Check free disk before downloading it. Both images coexist during the upgrade, and the registry download size can understate local disk use. Record the previous digest for rollback. If the image has been removed, pull that digest before recreating the crawler with the previous pin.

After verification, check for stopped containers as well as running ones with `docker ps -a --filter ancestor=<previous-image>`. A stopped container in another environment may still need the old image. Before removing it, verify the project, service, stopped state and mounts, and obtain approval for that environment. Remove only the approved container and the exact unused image. Preserve volumes and check the resulting free disk space.

```sh
docker pull unclecode/crawl4ai:<new>
IWA_CRAWL4AI_IMAGE=unclecode/crawl4ai:<new> \
  go test -tags=integration ./internal/backend/acquisition -run TestCrawl4AIContainerContract -v
```

The test starts the crawler with the restrictions from `compose.yaml`, serves a fixture page and calls the application's client. It allows internal addresses for the fixture only inside the test container. A rehearsal that cannot run leaves the pin unchanged.

## Update proposals

Dependabot proposes grouped updates every week for Go modules, workflow actions, the `Dockerfile` base images and the Compose service images; security updates arrive when an advisory is published. A proposal is never merged as it is. Its commit has no changelog entry, so its `changelog` job fails by design; the Go, Coverage, Security and image-build jobs are the signal to read.

Adopt a proposal from a clean, up-to-date `main`:

```sh
python3 scripts/adopt-update.py <pull-request-number>
```

The command squashes the proposal into one commit with a dated changelog entry and does not push. Run the usual checks, push `main`, and Dependabot closes the proposal. Use `--kind Security` and `--summary` for an advisory. A RustFS or Crawl4AI image proposal is adopted only after the rehearsal above, and a new digest for a service image means a recreate in each environment.

## PBS backup and recovery target

Protect the entire shared VM on a physically separate Proxmox Backup Server. Confirm that every VM disk holding all three projects' PostgreSQL/RustFS data, the Compose checkout, `.local` settings and secrets, and required host configuration is included. Keep an independent recovery record for external proxy routes, DNS, certificate renewal and NetBird group policies. Recheck [operator access and isolation](private-access.md#acceptance-and-recovery) before reopening private routes. A host failure now stops development, staging and production together. Keep the application `backup` worker disabled while whole-VM PBS protection is the selected strategy.

The agreed targets are **no more than six hours of lost data** and **one hour from outage detection to verified public API/MCP recovery**. Begin with a PBS backup every three hours, plus a pre-release backup. Alert on a failed job and when the newest successful, recoverable backup approaches four hours old; treat six hours as a breached objective. Measure real backup duration and adjust cadence if it erodes that margin. An initial retention proposal is the latest 16 snapshots, 14 daily, 8 weekly and 6 monthly snapshots; confirm actual PBS capacity and source retention obligations before adopting it. Schedule verification of new backups and periodic reverification of older ones, with failure notifications to the operational mailbox.

Use Proxmox snapshot mode with the running guest agent's filesystem freeze/thaw where supported, then prove recoverability rather than assuming a successful snapshot is application consistent. Before public activation and after material storage changes, restore a PBS backup to an isolated VM without production network identity or outbound collection, provider calls or notification delivery. Time from simulated outage detection until the restored public API/MCP is healthy and representative PostgreSQL records resolve to the correct RustFS originals and versions. Check that historical source-check times remain historical and incomplete jobs recover safely. Record backup age, restore time, data checks and any gap privately. A one-hour target is not achieved until the timed drill proves it.

The public [OpenSpec readiness tasks](../../openspec/changes/define-toscana-alert-service/tasks.md) keep PBS configuration, isolated restore and production deployment verification open until performed and evidenced. The committed examples are checked by `python3 scripts/check-deployment-config.py`; before deployment, inspect `scripts/compose-env.sh production --profile production config --format json` and confirm the project name, limits, ports and absence of application `build` settings.

Platform references: [GHCR image access and digest pulls](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry), [Proxmox VE backup and restore modes](https://github.com/proxmox/pve-docs/blob/master/vzdump.adoc), and [PBS pruning and verification](https://pbs.proxmox.com/docs/maintenance.html).
