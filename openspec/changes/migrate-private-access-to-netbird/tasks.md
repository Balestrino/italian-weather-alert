# Tasks

## 1. Baseline and compatibility

- [x] 1.1 Repeat the tracked inventory from the design, including escaped DNS suffixes and filenames. Save the search terms and counts privately and reconcile any change from 60 lines across 23 files.
- [x] 1.2 Capture the current local, public and administrative behavior in synthetic regression tests. Verify loopback access, public 404 responses and rejection of cross-site requests before changing the validator.

## 2. Application and Compose

- [x] 2.1 Replace the provider-specific validator and setting in Go configuration. Test empty, exact HTTPS, non-default port and all invalid cases in the dashboard delta. Verify startup errors omit the value.
- [x] 2.2 Update cmd/iwa, backoffice runtime and middleware together. Test navigation, assets, HTML forms and JSON, including wrong ports, repeated Origin, forwarded headers and cross-site refusal before mutations.
- [x] 2.3 Update Compose and examples for all three environments. Verify the origin appears only in admin, the default is empty, the ingress alias and loopback mapping survive, and all public ports remain unchanged.
- [x] 2.4 Extend deployment checks with synthetic environments. Verify a missing intended origin, a different runtime value and an exposed admin port are detected without printing private values.

## 3. Documentation and repository checks

- [x] 3.1 Update backoffice, architecture, API/MCP, release and recovery guidance. Include separate SSH and HTTPS paths for administration, frontend and Scalar. Verify links and port mappings against resolved templates.
- [x] 3.2 Align the active public access draft, related checklists, historical changelog prose and archived plans. Review dates and completion flags and verify zero retired provider references in the proposed tracked tree.
- [x] 3.3 Run Go race tests, vet, command builds, the deployment checker and Python environment tests. Validate this change and affected OpenSpec drafts against their baselines. Record the changelog and verify CI, Coverage and Security on the candidate revision when pushed.

## 4. Private routing and rehearsal

- [ ] 4.1 Verify the operator group, effective access policies, DNS, trusted TLS and renewal path. Record privately which proxy can reach the loopback upstream and preserve Host. Keep direct access pending if neither route in the design qualifies.
- [x] 4.2 Rehearse on a disposable stack with synthetic settings. Verify authorized requests succeed, rejected requests have no effect, removing the route leaves SSH access usable and no wildcard listener is added.
- [ ] 4.3 Compare the candidate with the running admin revision and confirm schema compatibility without enabling unrelated changes. Verify a separate operator workstation can use an SSH tunnel over NetBird before changing development.

## 5. Authorized development rollout and closure

- [ ] 5.1 Save the previous image, private configuration, policy and service identities. Migrate development's setting and recreate only admin via the environment wrapper. Verify local readiness, configured image and unchanged identities for other services.
- [ ] 5.2 Enable the reviewed private HTTPS route. Verify a trusted certificate and usable dashboard from an authorized peer, denial from an excluded peer and outside the mesh, and no direct remote access to the backend port. Apply the design rollback on failure.
- [ ] 5.3 Run the development runtime checker and nondisruptive smoke test. Verify the frontend, Scalar, OpenAPI and MCP remain usable, private paths stay unavailable publicly, and recovery via SSH still works.
- [x] 5.4 Migrate remaining private environment files under their respective authorizations without starting services. Verify zero obsolete settings per environment and leave unapproved environments explicitly pending. Update the progress table and changelog without publishing operational evidence.

## Verification record

On 20 December 2026 the [CI](https://github.com/Balestrino/italian-weather-alert/actions/runs/50616713198), [Coverage](https://github.com/Balestrino/italian-weather-alert/actions/runs/50616713189) and [Security](https://github.com/Balestrino/italian-weather-alert/actions/runs/50616713184) checks passed on `d71b0c7`. Local checks covered the Go race suite, vet, command builds, module integrity, reachable vulnerabilities, 49 Python tests and strict OpenSpec validation.

Two disposable builds exercised the private origin changes, one with the change branch and one with only the Go access changes on the previous application baseline. Both used synthetic secrets, separate data volumes and loopback ports. A TLS proxy preserved the browser authority. The dashboard returned HTTP 403 for foreign hosts, mismatched origins and cross-site requests. An independent OpenSSH forward still reached the dashboard after the test proxy stopped. Remote peer policy, certificate renewal and a real operator workstation remain separate acceptance checks.
