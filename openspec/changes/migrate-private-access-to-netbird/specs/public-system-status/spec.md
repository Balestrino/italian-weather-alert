## ADDED Requirements

### Requirement: Independent deadlines for readiness and coverage
The public status frontend SHALL bound shared readiness reads to four seconds and coverage reads to twelve seconds, including later pages. It SHALL allow seventeen seconds for both sequential reads and retain the existing response size, cursor and sharing limits.

#### Scenario: Coverage takes longer than readiness
- **WHEN** readiness succeeds and a valid first coverage page arrives after five seconds but within twelve seconds
- **THEN** the page shows the readiness result and the coverage response together

#### Scenario: A coverage read stalls
- **WHEN** the coverage deadline expires
- **THEN** the shared request is cancelled and the page distinguishes unavailable coverage from a successful empty result
