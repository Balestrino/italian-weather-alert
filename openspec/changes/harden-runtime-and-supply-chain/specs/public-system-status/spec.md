# Spec Delta

## ADDED Requirements

### Requirement: Backend reads independent of visitor count
The frontend SHALL reuse the result of a backend read for a short configured interval, so that the number of backend reads does not grow with the number of visitors. The first coverage page and backend availability SHALL each be read at most once per interval. A later page SHALL be read from the backend only for a cursor the frontend itself issued and still retains, and later-page reads SHALL be limited to a configured rate. A request with any other cursor SHALL receive the restart message without a backend read. The observation time shown on the page SHALL be the time of the backend read being displayed, not the time the page was rendered. A failed read SHALL NOT be shown as a successful result, and SHALL be retried no later than the next interval.

#### Scenario: Many visitors open the first page
- **WHEN** many visitors request the first page within one interval
- **THEN** the backend receives at most one availability read and one coverage read, and every visitor sees that result with its observation time

#### Scenario: A visitor supplies an unknown cursor
- **WHEN** a request carries a cursor the frontend did not issue or no longer retains
- **THEN** the page asks the visitor to restart from the first page and no backend read is made

#### Scenario: Later pages are requested faster than the configured rate
- **WHEN** later-page reads exceed the configured rate
- **THEN** further later pages report temporary limitation while the first page remains available to all visitors

#### Scenario: The backend becomes unavailable
- **WHEN** a backend read fails after an earlier successful one
- **THEN** once the interval of the earlier result ends the page reports the information as unavailable rather than repeating the earlier result
