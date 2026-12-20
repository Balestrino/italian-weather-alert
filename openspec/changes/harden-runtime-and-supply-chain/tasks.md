# Tasks

Sections 1–6 are repository work verified on disposable resources; they do not touch any running stack. Section 7 changes running installations and needs explicit operator authorization when reached. A missing prerequisite (disk space, authorization) leaves its task open without blocking the others. Private evidence stays outside commits.

## 1. Crawler and administrative isolation

- [x] 1.1 Add the `crawl` and `admin_ingress` networks to `compose.yaml` with the membership in design decision 1, and set the administrative listener to its ingress alias; verify with the resolved configuration of development, staging and production that `crawl4ai` is not on `backend`, `admin` is not on `listeners`, no other service joins `admin_ingress`, and the frontend Compose file still resolves.
- [x] 1.2 Extend the template mode of the deployment check to assert that membership; verify it passes on the new files and fails on a synthetic file that puts the crawler back on the data network or another service on the administrative ingress.
- [x] 1.3 Rehearse on a disposable Compose project with synthetic secrets: verify from the crawler container that the database and object-store names do not resolve and that the administrative port refuses a request with a loopback Host header; verify from the host that the administrative interface answers on its published port, that the administrative health check is healthy, and that public readiness still reports the crawler. If binding by alias is unreliable, implement the accept-path fallback with unit tests and repeat the rehearsal.
- [x] 1.4 Try the crawler restrictions in the order of design decision 2 on a disposable container, keeping each only if the service is healthy and the application's client retrieves a fixture page; verify the kept set with that crawl and record every dropped restriction with its observed reason.
- [x] 1.5 Document the topology, what the crawler can still reach, the kept and dropped restrictions and the recreate requirement in the environment and release guides; verify local links resolve and the commands shown match the wrapper.

## 2. Immutable references

- [x] 2.1 Pin the images in `compose.yaml` and `Dockerfile` to the multi-platform digests of the versions already in use, keeping the tags; verify each digest against the registry and that `docker compose config` and an application image build succeed.
- [ ] 2.2 Pin the workflow actions to commits with the version in a trailing comment; verify each commit is the one the release tag points to and that CI, Coverage and Security pass on the branch.
- [ ] 2.3 Add a helper that reads the pinned test images from `compose.yaml`, pulls them and tags them with the plain names, and use it in the Coverage workflow and the developer setup; verify with a unit test on synthetic input and that the Coverage workflow passes using it.
- [x] 2.4 Make the deployment check fail on an unpinned third-party image, `FROM` line or action, and on a test or workflow image tag that differs from the pinned one; verify with synthetic failing inputs for each case and a pass on the repository.

## 3. Update proposals

- [ ] 3.1 Add `.github/dependabot.yml` with weekly grouped updates for Go modules, workflow actions, the `Dockerfile` and the Compose file, a small open-proposal limit and PostgreSQL major versions ignored; verify GitHub accepts the file and lists the four ecosystems.
- [x] 3.2 Add `scripts/adopt-update.py` as in design decision 4 with tests on synthetic repositories; verify it produces one commit with the update and a dated entry that `scripts/changelog.py check` accepts, refuses a dirty or outdated branch, never pushes, and that an unadopted proposal commit fails the check.
- [ ] 3.3 Add a CI job that builds the application image without publishing it; verify it passes on the branch and fails on a synthetic branch with a broken `Dockerfile`.
- [x] 3.4 Document in `CONTRIBUTING.md` and the release guide how proposals arrive, why their changelog job fails, how to adopt one and the extra rehearsal for service images; verify local links resolve.

## 4. Service upgrades

- [x] 4.1 Add the opt-in RustFS upgrade test of design decision 5 and run it from 1.0.0 to 1.0.7 with both images present; verify identical content for objects written before the upgrade, a new write and read after it, and that the test is skipped when the images are not named.
- [x] 4.2 Move the RustFS pin and the two integration helpers to 1.0.7; verify the storage and backup integration suites pass and the deployment check accepts the references.
- [x] 4.3 Add the opt-in crawler contract test of design decision 5 and run it against the version in use under the kept restrictions; verify the client receives success, status, content and internal links from the fixture page.
- [x] 4.4 With at least 8 GB of free disk, run the crawler contract test against 0.9.6 and move the pin; verify the test passes on 0.9.6. Without the space, leave the pin unchanged and record the prerequisite.
  - 28 November 2026: not run. The development host had about 6 GB free after cleanup, against roughly 6 GB for the new image beside the one in use. The pin stays at 0.9.3; the contract test passes on 0.9.3 under the applied restrictions. Prerequisite: a larger disk or another Docker host.
  - 20 December 2026: 0.9.6 passed the restricted container contract with a synthetic page, including its content, status and links. The Compose pin now selects 0.9.6.
- [x] 4.5 Document each service's upgrade rehearsal and rollback, including the volume restore for RustFS, in the release guide; verify local links resolve.
- [x] 4.6 Rehearse PostgreSQL 16.15 to 16.16 on an isolated volume and RustFS 1.0.0 and 1.0.7 to 1.1.0 on disposable volumes. Verify existing reads and new writes before changing the pins.
- [x] 4.7 Update the Go toolchain, modules and Alpine base. Verify module integrity, run the reachable vulnerability check, build the image and confirm it ships PostgreSQL 16 client tools.

## 5. Status page reads

- [x] 5.1 Add the read cache, cursor retention and later-page rate of design decision 6 with the two optional settings; verify with tests that many concurrent first-page requests cause one availability read and one coverage read, an unknown cursor causes none, a remembered cursor causes one, exceeding the page rate limits later pages while the first page still renders, a failure is not shown as success and is retried after the interval, and invalid settings are rejected.
- [x] 5.2 Show the time of the displayed read instead of the render time; verify with a test that two requests within the interval show the same observation time and the existing separate-timestamp tests still pass.
- [x] 5.3 Update the frontend guide, its example environment file and the frontend Compose file with the settings and the worst-case read formula; verify the Compose file resolves and local links work.

## 6. Repository verification

- [x] 6.1 Run the changelog and environment script tests, race tests, vet, command builds, the deployment check, the full integration suite with the pinned images and `openspec validate harden-runtime-and-supply-chain --strict`; verify all pass.
- [x] 6.2 Record changelog entries for each commit and update the progress table in `openspec/README.md`; verify `scripts/changelog.py check` accepts the commits and CI, Coverage and Security pass after the push.
  - 20 December 2026: CI, Coverage and Security passed on the merged security revision `f08c094`.

## 7. Authorized rollout

- [ ] 7.1 With operator authorization, recreate development from the merged revision through the environment wrapper after confirming a recent backup; verify readiness, the isolation checks of 1.3 against the real stack, the administrative interface on its published port and private origin, the status frontend still reaching the public listener, and one ordinary collection, recording container identities and rollback privately.
- [ ] 7.2 With operator authorization and a fresh backup, adopt the upgraded RustFS in development; verify retained originals referenced by the database are readable and unchanged on a sample and that new originals are stored, recording the evidence privately.
- [ ] 7.3 With operator authorization and the Crawl4AI pin moved, adopt the upgraded crawler in development; verify scheduled collection on real sources over at least one cycle without new crawl failures.
- [x] 7.4 Restart the development frontend on an image containing the read cache; verify the page renders, shows its observation time and that repeated requests within the interval do not add backend reads.

## 8. Public credentials and private access

- [x] 8.1 Provision the public PostgreSQL role and test query access, saved pages and denied writes.
- [x] 8.2 Remove public root keys and test the optional scoped copy configuration.
- [x] 8.3 Require a separate admin password and test challenges, authenticated requests, origin refusal and readiness.
- [x] 8.4 Restrict default ports to loopback and gate the optional development socket on firewall installation.
- [x] 8.5 Verify checks and document upgrade, rollback and remaining live checks.

On 20 December 2026 disposable PostgreSQL checks covered repeated migration,
permissions, paginated coverage, municipality queries and retained copies.
A synthetic RustFS 1.1.0 account could read under the approved prefix and
was denied listing, uploading and reading outside the prefix. In isolated
Linux network namespaces the nftables example and socket proxy allowed two
synthetic readers and blocked a third. The systemd units passed static
verification. Disposable development and staging Compose tests covered
readiness, credentials, network isolation, restart and RustFS recovery.
The Go race suite, vet, builds, public query integration tests, 54 Python
tests, template checks and strict validation passed.

The disposable checks above did not change running installations.

## 9. Development listener rollout

- [x] 9.1 Verify a local PostgreSQL restore and rehearse the reader grants. Apply only the listener credentials and grants in development, recreate only public and admin, and check the API, MCP, authentication, service isolation and filtered relay.
- [ ] 9.2 Verify requests from both approved readers and rejection from excluded clients after the switch. Confirm the socket and filter recover after a planned host reboot.

The 20 December 2026 development check covered local responses and the
server-side route. No peer requests were observed during the verification
window. The database restore does not establish off-host recovery or object
store backup coverage. Storage migrations, worker upgrades, staging and
production remain separate.
