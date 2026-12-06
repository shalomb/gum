# gum

[![ci](https://github.com/shalomb/gum/actions/workflows/ci.yml/badge.svg)](https://github.com/shalomb/gum/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/shalomb/gum.svg)](https://pkg.go.dev/github.com/shalomb/gum)
[![License](https://img.shields.io/github/license/shalomb/gum)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/shalomb/gum)](https://goreportcard.com/report/github.com/shalomb/gum)

**Your Git projects and working directories, indexed, ranked and ready for `fzf`.**

gum keeps a small SQLite index of the repositories you own and the
directories you actually work in, so shell pickers can jump to them in
milliseconds. Discovery runs in the background; the interactive path never
scans the disk.

```console
$ gum projects --format simple | fzf        # pick a repo
$ gum dirs --format simple | head -5        # where you've been working, by frecency
~/projects/shalomb/gum
~/projects/shalomb/dotfiles
~/projects/acme/platform-api
~/notes
~/Downloads
$ gum clone kubernetes/kubectl              # → ~/projects/kubernetes/kubectl
```

## Why

I replaced a pile of `find ~ -name .git` shell scripts that took seconds on
every keypress. gum splits the work: **cron writes, you read.**

* **Instant reads.** `gum projects` is a `SELECT` against a local database,
  not a filesystem walk ([ADR-0001](architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
* **Frecency, from real usage.** `gum dirs` samples the working directories
  of running processes and ranks them by how often *and* how recently you
  were there. No shell hooks to install.
* **Picker-friendly.** Every list speaks `--format default|simple|fzf|json`.
* **Predictable clones.** `gum clone OWNER/REPO` always lands in the same
  place, so your muscle memory and your tmux sessions agree.
* **No secrets.** GitHub access is borrowed from the `gh` CLI.

## Install

Requires Go 1.21+ and a C compiler (the SQLite driver uses cgo).

```bash
go install github.com/shalomb/gum@latest
```

or from a checkout:

```bash
git clone https://github.com/shalomb/gum && cd gum
make install-user      # builds and copies to ~/.local/bin/gum
```

Optional: [`gh`](https://cli.github.com/) for GitHub features, `fzf` for picking.

## Quick start

```bash
# 1. Tell gum where your projects live (optional; defaults to ~/projects, ~/code, ~/projects-*)
mkdir -p ~/.config/gum
cat > ~/.config/gum/config.yaml <<'EOF'
projects:
  - ~/projects
  - ~/work
EOF

# 2. Build the index once
gum projects --refresh

# 3. Keep it warm in the background
gum --crontab          # prints a suggested crontab; review, then `crontab -e`

# 4. Wire it into your shell
p() { cd "$(gum projects --format simple | fzf)" || return; }
d() { cd "$(gum dirs --format simple | fzf)" || return; }
```

## Commands

| Command | What it does |
|---|---|
| `gum projects` | List Git repositories under your project roots (`--refresh` to rescan) |
| `gum dirs` | Rank directories by frecency (`--demo` shows the scoring curve) |
| `gum github` | List your GitHub repositories via `gh` (`--refresh`, `--list`, `--clear`) |
| `gum clone OWNER/REPO` | Clone to `~/OWNER/REPO` (yours) or `~/projects/OWNER/REPO` (others); `--suggest` to preview |
| `gum sync` | Sync GitHub metadata and `git fetch` local repos (`--type full|incremental|metadata|repos`, `--dry-run`) |
| `gum integrity` | Check the database for corruption, orphans and duplicates |
| `gum version` | Build information |

Full flags: [docs/reference/commands.md](docs/reference/commands.md) (generated from `--help`).

## How it works

```mermaid
flowchart LR
    cron[[cron]] -->|--refresh, sync| gum
    you([shell / fzf]) --> gum
    gum <--> db[("~/.cache/gum/gum.db")]
    gum --> roots[("project roots")]
    gum --> proc["/proc/*/cwd"]
    gum --> gh[gh / GitHub API]
```

Read the [architecture overview](docs/architecture.md) for the data model,
the frecency formula and the known rough edges.

## Files

| Path | Purpose |
|---|---|
| `$XDG_CONFIG_HOME/gum/config.yaml` | Project roots (optional) |
| `$XDG_CACHE_HOME/gum/gum.db` | The index; safe to delete, rebuilt on `--refresh` |

## Troubleshoot

| Symptom | Go to |
|---|---|
| `gum projects` prints nothing | run `gum projects --refresh`; check roots in `~/.config/gum/config.yaml` ([configuration](docs/how-to-guides/configuration.md)) |
| Lists look stale | install the cron schedule from `gum --crontab` ([ADR-0001](architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)) |
| `gum github` / `gum sync` fail | `gh auth status`; gum borrows its token |
| Database errors | `gum integrity`; the index is safe to delete and rebuild |
| Build fails on `go-sqlite3` | install a C compiler; the driver uses cgo |

## Platform support

Linux is the primary target. Live directory sampling in `gum dirs` reads
`/proc`, so on macOS it ranks only previously recorded history; everything
else works.

## Development

```bash
make check         # commit gate: gofmt, go vet, unit tests
make ci            # merge gate: what CI runs
make lint          # gofmt + go vet
make test          # unit tests
make test-race     # unit tests with the race detector
make docs          # regenerate the command reference
```

See [docs/](docs/README.md) for the guides and reference, and
[CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.
Contributors and agents: start at [AGENTS.md](AGENTS.md). The repo follows the
declarative-repository layout at level L1 ([catalog-info.yaml](catalog-info.yaml)):
[vision](product/vision.md), [briefs](briefs/), [ADRs](architecture/ADRs/),
[glossary](GLOSSARY.md), [changelog](CHANGELOG.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).
