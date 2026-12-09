[← AGENTS](../AGENTS.md)

# Vision

**For** developers who live in a terminal across dozens of repositories
**who** need to jump to the right project or directory in under a second,
**kenno** is a local index **that** keeps their projects and working
directories ranked and ready for a picker like `fzf`.
**Unlike** `find`-based shell scripts or shell-hook jumpers, **it** does the
slow discovery in the background and learns from where processes actually
run, with no shell hook to install.

## Outcomes

- Listing projects or directories answers from the index, without a disk scan.
- The top five `kenno dirs` entries are where you worked today.
- `kenno clone OWNER/REPO` always puts a repository in the same, predictable place.

## Out of scope

- A user interface; kenno prints lines, the picker draws.
- Managing Git state (commits, branches) beyond `fetch`.
- Multi-user or networked operation.
