# Security policy

Italian Weather Alert republishes official alert information through an anonymous, read-only public API and MCP endpoint. A defect that lets someone alter what the service reports, reach its private administration or stored data, or make it unavailable is a security problem.

## Report a vulnerability

Report it privately through GitHub: open the repository's **Security** tab and choose **Report a vulnerability**, or go directly to [the private report form](https://github.com/Balestrino/italian-weather-alert/security/advisories/new). The report is visible only to the maintainers and to you.

Do not open a public issue or pull request for a suspected vulnerability, and do not include credentials, personal data or private operational details in any report.

Include, as far as you can:

- the affected revision, release or deployed address;
- which interface is involved (public API, MCP, documentation page, status frontend, administration, collection or processing);
- the steps or request that show the problem, and what you observed;
- the impact you expect, and any fix or mitigation you have in mind.

Please keep tests proportionate: use your own checkout or the published request limits, and do not degrade a deployed service or read data that is not yours.

## Scope

The policy covers the code and configuration in this repository at the current `main` revision and the latest published release. Vulnerabilities in a third-party dependency, base image or upstream service are best reported to that project; tell us as well if this repository's use of it is exploitable.

A wrong, missing or outdated alert is a data discrepancy, not a vulnerability: use the public process in [CONTRIBUTING.md](CONTRIBUTING.md#report-a-discrepancy).

## What the project does

Known reachable Go vulnerabilities are checked on every push, on pull requests and weekly; GitHub dependency alerts are enabled for the repository. Fixes are recorded in [CHANGELOG.md](CHANGELOG.md) under the `Security` kind.
