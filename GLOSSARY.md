# Glossary

Use these exact terms in briefs, ADRs, tests, code and docs.

| Term | Meaning | Avoid |
|---|---|---|
| **Project** | A Git repository on local disk, identified by its path. | repo (for local), workspace |
| **Project root** | A directory kenno walks to find projects, from `config.yaml` or auto-discovery. | project dir, search path |
| **Index** | The SQLite database at `$XDG_CACHE_HOME/kenno/kenno.db`. | cache (for the whole DB), store |
| **Refresh** | Rebuilding part of the index from disk, `/proc` or GitHub (`--refresh`, `sync`). | rescan, update (except the `update` command) |
| **Read path** | A listing call that answers from the index without scanning. | cached mode |
| **Frecency** | Directory rank from frequency and recency of sightings; see `calculateFrecencyScore`. | popularity, score (alone) |
| **Sighting** | One observation of a process working directory under `$HOME`. | visit, hit |
| **Picker** | The external tool that consumes kenno output: `fzf`, a tmux switcher, a shell function. | UI, frontend |
| **kenno** | This tool. Finnish for a honeycomb cell. Formerly `gum`; unrelated to charmbracelet/gum. | gum |
