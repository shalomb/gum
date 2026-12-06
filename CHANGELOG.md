# Changelog

All notable changes to gum. Each entry links its brief; structural changes also link ADRs.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- CI workflow, Dependabot, contributing guide, security policy, issue and PR templates ([BR-001](briefs/BR-001-oss-readiness/brief.md)).
- Declarative-repository L1 planes: `catalog-info.yaml`, `AGENTS.md`, `GLOSSARY.md`, `product/`, `briefs/`, `architecture/` ([BR-001](briefs/BR-001-oss-readiness/brief.md)).
- `make docs` generates the command reference from `--help`; `make check` and `make ci` stations.
- Apache-2.0 licence.

### Changed
- README and `docs/architecture.md` rewritten to match the code ([BR-001](briefs/BR-001-oss-readiness/brief.md)).
- ADR-0001 moved to `architecture/ADRs/` ([ADR-0001](architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).

### Fixed
- `gum --help` showed the Cobra scaffold text; removed the dead `--toggle` and `--clear-all-cache` flags.
- Empty project queries returned `null` in JSON output instead of `[]`.

### Removed
- Tracked binary, coverage output, ad-hoc test scripts and stale planning docs.
