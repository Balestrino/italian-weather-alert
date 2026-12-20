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

- [ ] 4.1 Verify the two reader identities, effective NetBird policies and DNS from both clients. Check operator SSH policy separately.
- [x] 4.2 Rehearse on a disposable stack with synthetic settings. Verify authorized requests succeed, rejected requests have no effect, removing the route leaves SSH access usable and no wildcard listener is added.
- [x] 4.3 Compare the candidate with the running admin revision and confirm schema compatibility without enabling unrelated changes. Rehearse SSH forwarding in isolation and confirm local access before replacing admin. Track the independent operator verification under 5.3.

## 5. Authorized development rollout and closure

- [x] 5.1 Save the previous image, private configuration, policy and service identities. Migrate development's setting and recreate only admin via the environment wrapper. Verify local readiness, configured image and unchanged identities for other services.
- [ ] 5.2 Validate direct API access from both approved readers, denial from a different peer and the LAN, and absence of direct remote access to the admin and frontend ports. Verify persistence after boot.
- [ ] 5.3 Run the development runtime checker and nondisruptive smoke test. Verify the frontend, Scalar, OpenAPI and MCP remain usable, private paths stay unavailable publicly, and a separate operator workstation can use an SSH forward over NetBird.
- [x] 5.4 Migrate remaining private environment files under their respective authorizations without starting services. Verify zero obsolete settings per environment and leave unapproved environments explicitly pending. Update the progress table and changelog without publishing operational evidence.
- [x] 5.5 Add the two-reader host filter, boot unit and direct municipality check. Test allowed and excluded ingress with synthetic interfaces, verify local readiness and host-port denial from another network namespace and compare container identities.
- [x] 5.6 Reproduce coverage timing out, test independent readiness and coverage deadlines, and verify a valid status page on the updated standalone development frontend.
- [x] 5.7 Verify that both authorized readers request the Calcinaia situation and receive successful responses on the private interface.

## Verification record

On 20 December 2026 the [CI](https://github.com/Balestrino/italian-weather-alert/actions/runs/50616713198), [Coverage](https://github.com/Balestrino/italian-weather-alert/actions/runs/50616713189) and [Security](https://github.com/Balestrino/italian-weather-alert/actions/runs/50616713184) checks passed on `d71b0c7`. Local checks covered the Go race suite, vet, command builds, module integrity, reachable vulnerabilities, 49 Python tests and strict OpenSpec validation.

Two disposable builds exercised the private origin changes, one with the change branch and one with only the Go access changes on the previous application baseline. Both used synthetic secrets, separate data volumes and loopback ports. A TLS proxy preserved the browser authority. The dashboard returned HTTP 403 for foreign hosts, mismatched origins and cross-site requests. An independent OpenSSH forward still reached the dashboard after the test proxy stopped. The simplified development route uses SSH without a proxy. Remote peer policy and a real operator workstation remain separate acceptance checks.

On 20 December 2026 a delayed synthetic response reproduced the frontend failure.
Tests cover the independent time limits and a successful slow HTTP response.
A compatible build passed isolated SSH and private origin checks, followed by
local runtime, isolation, smoke and status checks. The workstation, external
peer exclusions and a real host restart require independent verification.

Both designated readers requested the municipal situation and the API returned
HTTP 200 on each connection. This verifies HTTP delivery at the server.
Interpretation and display inside consuming applications remain separate.
