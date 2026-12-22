# 0004. License the project under MIT

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

Podtalk is open source and should be easy to use, study and build on, including in companies.

## Decision

The project is licensed under the MIT license. Contributions are accepted under the same license (inbound equals outbound), without a separate contributor agreement. Runtime dependencies must use licenses compatible with MIT.

## Alternatives considered

- Apache-2.0: adds an explicit patent grant, at the cost of a longer license and NOTICE handling.
- GPL-3.0: would require derivative works to stay open, which discourages company use.

## Consequences

Anyone may use, change and redistribute Podtalk, including in closed products, as long as the copyright notice is kept. GPL and AGPL runtime dependencies cannot be added.
