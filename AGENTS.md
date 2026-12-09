# AGENTS.md

This tool is **kenno** (formerly `gum`). It is not [charmbracelet/gum](https://github.com/charmbracelet/gum); never apply Charm's flags or docs here.

Idiomatic Go applies unless an ADR says otherwise.
Plane map and ladder commands: [catalog-info.yaml](catalog-info.yaml).
Terms: [GLOSSARY.md](GLOSSARY.md).

## Route

| Question | Read |
|---|---|
| Why does this exist? Who is it for? | [product/vision.md](product/vision.md) |
| What is changing, and why now? | [briefs/](briefs/) (status *shaping*) |
| Why did it change? | [briefs/](briefs/) (status *landed*), by the ID in the commit trailer |
| Why is it built this way? What is forbidden? | [architecture/ADRs/](architecture/ADRs/) |
| What are its neighbours? | [architecture/context-map.md](architecture/context-map.md) |
| How does it work? | [docs/architecture.md](docs/architecture.md) |
| How does it behave? | `integration_test.go` (black-box CLI scenarios) |
| What flags does a command take? | [docs/reference/commands.md](docs/reference/commands.md) (generated) |

## Truth order

When sources disagree: passing tests and `make lint` > ADRs > the shaping brief > landed briefs > prose docs.
Report the conflict; do not resolve it silently.

## Before you commit

Run `make check` (gofmt, vet, unit tests). Never bypass it; fix the cause.
Before a pull request, run `make ci`; it is what the merge gate runs.
Name the brief in a commit trailer: `Refs: BR-001`.
A code comment with an ADR ID is a guard: read the ADR before you change that code.

## Local deltas

- The read path never scans the disk; discovery runs only on `--refresh` or from cron ([ADR-0001](architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
- `integration_test.go` touches the real `$HOME` and is slow; it is not part of `make check` or `make ci`.
- If you change a command or flag, run `make docs`; the reference is never edited by hand.
