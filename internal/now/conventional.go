package now

import (
	"regexp"
	"sort"
	"strings"
)

var conventionalSubject = regexp.MustCompile(`^([A-Za-z]+)(?:\(([^)]*)\))?(!)?:\s+\S`)

// ParseConventional extracts the Conventional Commits type (lower-cased), scope
// and breaking marker from a commit subject. A subject that is not
// conventional yields an empty type; a "BREAKING CHANGE:" subject is breaking.
func ParseConventional(subject string) (typ, scope string, breaking bool) {
	if strings.HasPrefix(subject, "BREAKING CHANGE:") || strings.HasPrefix(subject, "BREAKING-CHANGE:") {
		return "", "", true
	}
	m := conventionalSubject.FindStringSubmatch(subject)
	if m == nil {
		return "", "", false
	}
	return strings.ToLower(m[1]), m[2], m[3] == "!"
}

// RankSignificant keeps feat, fix and breaking commits and returns the top n by
// changed lines. Ties keep the input order. The result is never nil.
func RankSignificant(commits []Commit, n int) []Commit {
	out := make([]Commit, 0, len(commits))
	for _, c := range commits {
		if c.Type == "feat" || c.Type == "fix" || c.Breaking {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Lines > out[j].Lines })
	if len(out) > n {
		out = out[:n]
	}
	return out
}
