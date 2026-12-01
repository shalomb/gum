package now

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// WorktreeEntry is one record of `git worktree list --porcelain`.
type WorktreeEntry struct {
	Path     string
	Head     string
	Branch   string // short name; empty when detached or bare
	Bare     bool
	Detached bool
	Prunable bool
}

// ParseWorktreePorcelain parses `git worktree list --porcelain` output.
func ParseWorktreePorcelain(out string) []WorktreeEntry {
	var entries []WorktreeEntry
	var cur *WorktreeEntry
	flush := func() {
		if cur != nil {
			entries = append(entries, *cur)
			cur = nil
		}
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			flush()
			continue
		}
		key, val, _ := strings.Cut(line, " ")
		if key == "worktree" {
			flush()
			cur = &WorktreeEntry{Path: val}
			continue
		}
		if cur == nil {
			continue
		}
		switch key {
		case "HEAD":
			cur.Head = val
		case "branch":
			cur.Branch = strings.TrimPrefix(val, "refs/heads/")
		case "bare":
			cur.Bare = true
		case "detached":
			cur.Detached = true
		case "prunable":
			cur.Prunable = true
		}
	}
	flush()
	return entries
}

// ForEachRefFormat is the --format passed to `git for-each-ref refs/heads`.
// The subject is last so that tabs inside it survive parsing.
const ForEachRefFormat = "%(refname:lstrip=2)%09%(objectname:short)%09%(upstream:short)%09%(upstream:track)%09%(committerdate:iso-strict)%09%(contents:subject)"

// RefInfo is one local branch as reported by ForEachRefFormat.
type RefInfo struct {
	Name         string
	Head         string
	Upstream     string
	UpstreamGone bool
	Unpushed     int // commits ahead of the upstream
	CommittedAt  time.Time
	Subject      string
}

var trackAhead = regexp.MustCompile(`ahead (\d+)`)

// ParseForEachRef parses `git for-each-ref refs/heads --format=ForEachRefFormat`.
// Malformed lines are skipped.
func ParseForEachRef(out string) []RefInfo {
	var refs []RefInfo
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(line, "\t", 6)
		if len(f) < 6 {
			continue
		}
		ref := RefInfo{Name: f[0], Head: f[1], Upstream: f[2], Subject: f[5]}
		if f[3] == "[gone]" {
			ref.UpstreamGone = true
		} else if m := trackAhead.FindStringSubmatch(f[3]); m != nil {
			ref.Unpushed, _ = strconv.Atoi(m[1])
		}
		if t, err := time.Parse(time.RFC3339, f[4]); err == nil {
			ref.CommittedAt = t
		}
		refs = append(refs, ref)
	}
	return refs
}

// ParseStatusV2 reports whether `git status --porcelain=v2` lists tracked
// changes and how many untracked files it lists (zero when run with -uno).
func ParseStatusV2(out string) (dirty bool, untracked int) {
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "1 "), strings.HasPrefix(line, "2 "), strings.HasPrefix(line, "u "):
			dirty = true
		case strings.HasPrefix(line, "? "):
			untracked++
		}
	}
	return dirty, untracked
}

// LogFormat is the --format used with `git log --shortstat` for ParseLog.
const LogFormat = "%h%x09%s%x09%cI"

var (
	shortstatInsertions = regexp.MustCompile(`(\d+) insertions?\(\+\)`)
	shortstatDeletions  = regexp.MustCompile(`(\d+) deletions?\(-\)`)
)

// ParseLog parses `git log --format=LogFormat --shortstat` output into commits
// with Conventional Commit fields and changed-line counts filled in.
func ParseLog(out string) []Commit {
	var commits []Commit
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		if !strings.Contains(line, "\t") {
			// shortstat line for the preceding commit
			if len(commits) == 0 || !strings.Contains(line, "changed") {
				continue
			}
			c := &commits[len(commits)-1]
			for _, re := range []*regexp.Regexp{shortstatInsertions, shortstatDeletions} {
				if m := re.FindStringSubmatch(line); m != nil {
					n, _ := strconv.Atoi(m[1])
					c.Lines += n
				}
			}
			continue
		}
		first := strings.Index(line, "\t")
		last := strings.LastIndex(line, "\t")
		if first == last {
			continue
		}
		subject := line[first+1 : last]
		c := Commit{SHA: line[:first], Subject: subject}
		c.At, _ = time.Parse(time.RFC3339, line[last+1:])
		c.Type, c.Scope, c.Breaking = ParseConventional(subject)
		commits = append(commits, c)
	}
	return commits
}

// CountScopes counts conventional scopes across commits. The result is never nil.
func CountScopes(commits []Commit) map[string]int {
	scopes := map[string]int{}
	for _, c := range commits {
		if c.Scope != "" {
			scopes[c.Scope]++
		}
	}
	return scopes
}

// ParseLeftRightCount parses `git rev-list --left-right --count A...B` output
// into the left-only and right-only counts.
func ParseLeftRightCount(out string) (left, right int, err error) {
	f := strings.Fields(out)
	if len(f) != 2 {
		return 0, 0, fmt.Errorf("unexpected rev-list count output %q", out)
	}
	if left, err = strconv.Atoi(f[0]); err != nil {
		return 0, 0, err
	}
	if right, err = strconv.Atoi(f[1]); err != nil {
		return 0, 0, err
	}
	return left, right, nil
}

var stashSubject = regexp.MustCompile(`^(?:WIP on|On) (.+?): `)

// ParseStashBranches counts stashes per branch from `git stash list --format=%gs`.
// Stashes made on a detached HEAD are not attributed to any branch.
func ParseStashBranches(out string) map[string]int {
	counts := map[string]int{}
	for _, line := range strings.Split(out, "\n") {
		if m := stashSubject.FindStringSubmatch(line); m != nil && m[1] != "(no branch)" {
			counts[m[1]]++
		}
	}
	return counts
}
