[← Vision](../../product/vision.md)

# BR-002: Become kenno

**Status:** landed · **Serves:** all outcomes (one unambiguous name for the index of your work) · **Supersedes:** none

## Objective

**When a human or an agent asks "where is my work, and what is live in it?",
there is one answer, it is called kenno, and nothing else answers to that name.**

`gum` collides with [charmbracelet/gum](https://github.com/charmbracelet/gum),
a far better-known CLI. Agents read `gum` and reach for Charm's flags.
*Kenno* is Finnish for a honeycomb cell: one small cell per project and directory,
together the hive of your work.

## Key results

| KR | Key result | Measured by |
|---|---|---|
| KR-1 | **Identity.** The module, binary, command, config paths, docs and repository are named kenno. No live reference to `gum` remains outside history and compatibility notes. | `go list -m` is `github.com/shalomb/kenno`; `kenno --help` names kenno; repo-wide search for `gum` finds only allowlisted history (CHANGELOG, BR-001, this brief); `gh repo view shalomb/kenno` succeeds |
| KR-2 | **Continuity.** An existing user loses nothing: their index, frecency history and cron jobs keep working on upgrade. | On first run, kenno adopts `~/.cache/gum` when `~/.cache/kenno` is absent (unit test); `make install` links `gum` → `kenno` only if no other `gum` is on `PATH` |
| KR-3 | **Agent clarity.** An agent reading the repository can tell kenno from Charm's gum. | README explains the name in two sentences; AGENTS.md and `catalog-info.yaml` name kenno; no doc tells an agent to run `gum` |
| KR-4 | **What is live.** `kenno now scan` reports in-flight work across your repositories. | `feat/now-scan` rebased onto the rename and merged; `kenno now scan --help` exits 0 |
| KR-5 | **Clean landing.** All of the above reaches `main` through green pull requests, with nothing left behind. | PR #6 and the rename PR merged with CI green; no open feature branches or stale worktrees for this work; branch-doctor healthy on `main` |

## Done signal

`make ci` green on `main`; every KR's measure above holds.

## Constraints

- No behaviour change beyond the rename and the cache-path migration.
- Read path still never scans the disk ([ADR-0001](../../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
- Never overwrite or shadow another `gum` binary (Charm's) when installing the compatibility link.
- Migrating the cache never deletes the old directory's data.
- `docs/architecture.md` keeps its URL (linked externally, per BR-001).

## Examples

- Given `~/.cache/gum/` holds an index and `~/.cache/kenno/` does not exist,
  when the user runs `kenno projects`, they see their existing projects.
- Given Charm's `gum` is on `PATH`, when the user runs `make install`,
  only `kenno` is installed and Charm's `gum` still works.
- `kenno clone OWNER/REPO` lands in the same place `gum clone` did.

## Know · Believe · Unknown

- **Know:** `kenno` is free on Homebrew, PyPI, npm, crates.io, AUR, Debian and as `shalomb/kenno`.
- **Believe:** GitHub's rename redirect keeps old clone URLs and `go get github.com/shalomb/gum` working long enough.
- **Unknown:** whether any cron entry or script outside this repo calls `gum` by absolute path.

## Order of work

1. Land PR #6 (projects JSON fix).
2. Rename module, binary, command and docs on `refactor/rename-to-kenno`; migrate cache path; compatibility link.
3. Rename the GitHub repository after the rename PR merges; update the local clone folder.
4. Rebase `feat/now-scan`, rename its references, merge.

## Settled

| KR | Result | Evidence |
|---|---|---|
| KR-1 Identity | Met | `go list -m` = `github.com/shalomb/kenno`; `kenno --help`; repo renamed to `shalomb/kenno` (old URL redirects); no live `gum` outside history and compatibility code |
| KR-2 Continuity | Met | `internal/paths` adopts `~/.cache/gum` atomically and resumably (tests); `scripts/install_test.sh` (9 cases); live index of 1275 projects adopted |
| KR-3 Agent clarity | Met in this repo | README explains the name; AGENTS.md and GLOSSARY.md disambiguate from charmbracelet/gum |
| KR-4 What is live | Met | `kenno now scan` merged (#8) |
| KR-5 Clean landing | Met | #6, #7, #8, #9 merged with CI green; no feature branches or worktrees left |

- Scenarios: `cmd/root_name_test.go`, `cmd/isolation_test.go`, `internal/paths/paths_test.go`, `scripts/install_test.sh`, `internal/now/mtime_refs_test.go`, `internal/now/branch_history_error_test.go`, `internal/now/runner_env_test.go`.
- Adversarial reviews on #7 and #8 found five real bugs, all fixed test-first before merge. Minor findings tracked in #10, #11, #12.
- Learned: tests that run the binary or git inherit the developer's `HOME` and `GIT_DIR`; both are now isolated (`TestMain`, `now.CleanEnv`).
- Follow-up outside this repo: dotfiles still call `gum` (works through the compatibility link).
