# Changelog

All notable changes to gum. Each entry links its brief; structural changes also link ADRs.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed
- **Renamed from gum to kenno** so it is not confused with charmbracelet/gum. The binary, command and Go module (`github.com/shalomb/kenno`) are renamed ([BR-002](briefs/BR-002-kenno/brief.md)).
- The index lives at `~/.cache/kenno/kenno.db`. On first run an existing `~/.cache/gum` is moved there and `~/.cache/gum` is left as a link to it; a config at `~/.config/gum/config.yaml` is read until `~/.config/kenno/config.yaml` exists.
- `make install` links `gum` to `kenno` for existing scripts, unless another `gum` is installed.

### Added
- `kenno now scan`: work in flight across your repositories (unmerged and unpushed branches, dirty worktrees, stashes, significant commits), tiered by recent activity and cached ([BR-002](briefs/BR-002-kenno/brief.md) KR-4).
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
