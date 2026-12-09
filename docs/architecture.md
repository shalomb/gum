# Architecture

kenno is a small Go CLI that answers two questions a shell user asks dozens of
times a day, and answers them in milliseconds:

1. **"Which Git projects do I have?"** → `kenno projects`
2. **"Which directories am I actually working in?"** → `kenno dirs`

Everything else (GitHub discovery, cloning, sync) exists to make those two
answers richer. kenno does not draw a UI; it prints lines that `fzf`, tmux
session pickers and shell functions consume.

## Design principles

| Principle | Consequence in the code |
|---|---|
| **The read path never scans the disk.** | `kenno projects` and `kenno dirs` read SQLite and print. Discovery only runs with `--refresh` or from cron. See [ADR-0001](../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md). |
| **Slow work happens off the interactive path.** | `kenno --crontab` prints a schedule for `--refresh`, `update` and `sync`, so the index is warm before you ask. |
| **Plain text out, pipes in.** | Every listing command supports `--format default|simple|fzf|json`. |
| **Local, single-user, zero config.** | One SQLite file under `$XDG_CACHE_HOME/kenno/`; an optional `config.yaml` under `$XDG_CONFIG_HOME/kenno/`. No daemon, no server. |
| **Shell out to tools the user already trusts.** | `git` for repo facts, `gh` for GitHub auth, `/proc` for working directories. kenno stores no credentials. |

## System context

```mermaid
flowchart LR
    user([You, in a shell])
    picker[fzf / tmux / shell fn]
    cron[[cron]]
    kenno[kenno CLI]
    db[("kenno.db (SQLite, WAL)")]
    fs[("project roots: ~/projects, config.yaml")]
    proc["/proc/*/cwd"]
    git[git]
    gh[gh CLI + GitHub API]

    user --> picker --> kenno
    cron -->|--refresh, sync| kenno
    kenno <--> db
    kenno -->|discover .git dirs| fs
    kenno -->|sample working dirs| proc
    kenno -->|remote, branch, fetch| git
    kenno -->|token, repo metadata| gh
```

## Read path vs write path

```mermaid
sequenceDiagram
    autonumber
    participant U as User / picker
    participant C as cron
    participant G as kenno
    participant D as kenno.db

    Note over C,D: write path (background)
    C->>G: kenno projects --refresh
    G->>G: walk project roots, find .git (follows symlinks)
    G->>D: upsert projects, project_dirs
    C->>G: kenno dirs --refresh
    G->>G: read /proc/*/cwd under $HOME
    G->>D: merge into dir_usage, recompute frecency

    Note over U,D: read path (interactive, no disk scan)
    U->>G: kenno projects --format fzf
    G->>D: SELECT … ORDER BY path
    D-->>G: rows
    G-->>U: one project per line
```

`kenno dirs` is the one exception: it also samples `/proc` on every call,
because "where are my shells right now" is cheap to read and is the signal
that keeps the ranking honest.

## Components

```
main.go                  → cmd.Execute()
cmd/                     Cobra commands; one file per command
  projects.go            discovery + listing of Git repositories
  dirs.go                /proc sampling, frecency ranking, legacy import
  github.go              repo discovery via `gh`, JSON file cache
  sync.go, update.go     GitHub metadata + `git fetch` across repos
  clone.go               clone OWNER/REPO into a predictable path
  migrate.go             one-off JSON-cache → SQLite migration, backup/restore
  integrity.go           PRAGMA integrity_check, FK/orphan/duplicate checks
  root.go                help text and `--crontab` generator
  utils.go               XDG paths and config.yaml loading
internal/database/       SQLite schema, CRUD, cache facade, migrator, integrity monitor
internal/github/         GitHub REST client (token from `gh auth token`)
internal/cache/          legacy TTL'd JSON file cache (still used by `kenno github`)
internal/locate/         locate/plocate wrapper (not yet wired into discovery)
```

## Data model

All state lives in `$XDG_CACHE_HOME/kenno/kenno.db` (default `~/.cache/kenno/kenno.db`),
opened in WAL mode with foreign keys on. Losing it costs nothing but a refresh.

```mermaid
erDiagram
    project_dirs ||--o{ projects : contains
    github_repos |o--o{ projects : "linked by remote"
    projects ||--o{ similarity_cache : scores
    project_dirs {
        text path UK
        int git_count
        timestamp last_scanned
    }
    projects {
        text path UK
        text name
        text remote_url
        text branch
        int github_repo_id FK
    }
    github_repos {
        text full_name UK
        bool is_private
        text description
    }
    dir_usage {
        text path UK
        int frequency
        timestamp last_seen
    }
    github_metadata {
        text full_name UK
        json topics
        text language
        int star_count
        timestamp pushed_at
    }
    github_sync_status {
        int id PK
        text sync_type
        text status
    }
```

The core tables are created by `internal/database/database.go`;
`github_metadata` and `github_sync_status` are created by `kenno sync`.
Schema changes (such as `projects.github_repo_id`) are applied in place by
`runMigrations` at open time. Frecency scores are computed at read time,
not stored.

## Project discovery

Project roots come from, in order:

1. `~/.config/kenno/config.yaml` → `projects: [~/projects, ~/work, …]`
2. Auto-discovery: `~/projects`, `~/code` and any `~/projects-*`

Each root is walked for `.git` directories. Symlinked roots and symlinked
repositories are resolved, so a repo reachable by two paths is listed once.
For each repo kenno asks `git` for the `origin` remote and the current branch.

## Directory frecency

`kenno dirs` ranks directories by *frecency*, a blend of how often and how
recently a shell or process was sitting in them.

```
score = ln(frequency + 1) × recency × 1000
```

| Age of last sighting | recency multiplier |
|---|---|
| < 1 hour | 1.0 |
| < 1 day | e^(−0.1·(h−1)) |
| < 1 week | 0.9·e^(−0.05·(h−24)) |
| < 30 days | 0.5·e^(−0.02·(h−168)) |
| older | 0.1·e^(−0.01·(h−720)), floored at 0.01 |

The log keeps a directory you sat in all month from burying today's work;
the floor keeps old directories reachable. `kenno dirs --demo` prints the
curve. The implementation is `calculateFrecencyScore` in `cmd/dirs.go`.

## GitHub and cloning

* **Auth** is borrowed from the GitHub CLI (`gh auth token`); kenno never
  stores a token.
* **`kenno github --refresh`** lists your repositories via `gh repo list`
  (currently capped at 100) into a JSON cache.
* **`kenno sync`** pulls richer metadata (topics, languages, stars, push time)
  through the REST API and runs a bounded-parallel `git fetch --all --prune`
  (20 at a time) over local repos. Modes: `full`, `incremental`, `metadata`, `repos`.
* **`kenno clone OWNER/REPO`** puts your own repos at `~/OWNER/REPO` and
  everyone else's at `~/projects/OWNER/REPO`, so paths are predictable
  without configuration. `--suggest` shows the choice without cloning.

## Concurrency and integrity

Cron jobs and interactive calls can overlap. SQLite WAL gives concurrent
readers with a single writer; writes are short upserts inside transactions.
`kenno integrity` runs `PRAGMA integrity_check`, foreign-key, orphan and
duplicate checks. Details: [architecture/concurrency.md](architecture/concurrency.md).

## Platform notes

* `kenno dirs` reads `/proc/<pid>/cwd`, so live sampling is **Linux-only**.
  On other systems it still ranks the history already in the database.
* The SQLite driver (`mattn/go-sqlite3`) uses cgo; builds need a C compiler.

## Known debt

Kept here so the next change starts from the truth:

* **Two GitHub stores.** `kenno github` uses the legacy JSON cache
  (`internal/cache`) while `kenno sync` writes `github_metadata` in SQLite.
  These should converge on the database.
* **`kenno sync` opens its own connection** and creates its own tables rather
  than going through `internal/database`.
* **`internal/locate` is not wired in.** It can find `.git` dirs via
  `plocate`/`mlocate` but discovery still walks the filesystem.
* **`--with-github`** on `kenno projects` is accepted but not yet populated.

## Further reading

* [ADR-0001: remove TTL-based cache invalidation](../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)
* [Concurrency and data integrity](architecture/concurrency.md)
* [Database reference](database.md)
* [Command reference](reference/commands.md)
