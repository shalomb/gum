# Contributing

Thanks for taking an interest in kenno.

## Before you start

For anything larger than a small fix, open an issue first so we can agree
on the approach. Read [docs/architecture.md](docs/architecture.md), and in
particular its "Known debt" section, which lists the changes most worth making.

## Workflow

1. Fork and branch from `main`.
2. Write a failing test first, then make it pass.
3. Run `make check` locally; CI runs `make ci` (adds the race detector and a build).
   For a non-trivial change, add a brief under [briefs/](briefs/) and reference it with a `Refs: BR-NNN` trailer.
4. If you change a command or flag, run `make docs` and commit the regenerated reference.
5. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:` …),
   one logical change per commit.
6. Open a pull request; `main` is protected and needs a green CI run.

## Building

Requires Go (see `go.mod`) and a C compiler for the cgo SQLite driver.

```bash
make build      # ./kenno
make test       # unit tests
make test-race  # with the race detector
```
