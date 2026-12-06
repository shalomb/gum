[← Vision](../../product/vision.md)

# BR-001: OSS readiness

**Status:** landed · **Serves:** all outcomes (a trustworthy public project) · **Supersedes:** none

## Outcome
A visitor arriving from a CV or search can tell in one screen what gum does,
install it, and trust that the docs describe the code.

## Done signal
CI green on `main`; `make lint` passes; README, architecture and command
reference describe only behaviour that exists; no build artefacts tracked.

## Constraints
- No behaviour change beyond fixing bugs that the cleanup exposed.
- Keep the public URL `docs/architecture.md` stable (it is linked externally).

## Examples
- `gum --help` describes gum, not the Cobra scaffold.
- `gum projects --format json` on an empty index prints `[]`, not `null`.

## Settled
- Unit tests now run `projects_simple_test.go` (previously never executed).
- Command reference generated from `--help` (`make docs`).
- Apache-2.0 licence; CI, Dependabot, community files; declarative-repository L1 planes.
- ADR-0001 moved to `architecture/ADRs/`.
