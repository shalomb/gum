[← AGENTS](../AGENTS.md)

# Context map

kenno is a leaf tool on a single workstation. It provides no API; its
contract is plain-text and JSON output on stdout.

```mermaid
graph LR
  git["git CLI"] -->|remote, branch, fetch| kenno
  gh["gh CLI / GitHub REST API"] -->|token, repo metadata| kenno
  proc["/proc (Linux)"] -->|process cwd| kenno
  kenno -->|lines, --format json| picker["picker: fzf, tmux, shell"]
```

| Neighbour | Relation | Contract | Pinned version |
|---|---|---|---|
| `git` | upstream | CLI: `remote get-url`, `branch --show-current`, `fetch` | any modern git |
| `gh` | upstream | `gh auth token`, `gh repo list --json`; GitHub REST v3 | not pinned |
| `/proc` | upstream | `/proc/<pid>/cwd` symlinks | Linux only |
| picker | downstream | `--format default|simple|fzf|json` | unversioned |
