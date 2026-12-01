package now

import (
	"reflect"
	"testing"
)

func TestParseConventional(t *testing.T) {
	cases := []struct {
		subject  string
		typ      string
		scope    string
		breaking bool
	}{
		{"feat: add thing", "feat", "", false},
		{"fix(now): handle nil", "fix", "now", false},
		{"feat(api)!: drop v1", "feat", "api", true},
		{"refactor!: rename everything", "refactor", "", true},
		{"chore(deps): bump", "chore", "deps", false},
		{"FEAT(Now): shouty", "feat", "Now", false},
		{"feat(a/b): nested scope", "feat", "a/b", false},
		{"BREAKING CHANGE: all gone", "", "", true},
		{"Merge branch 'main' into x", "", "", false},
		{"feat add thing", "", "", false},
		{"feat:nospace", "", "", false},
		{"feat(): empty scope", "feat", "", false},
		{"", "", "", false},
		{"fix(x)!:  spaced", "fix", "x", true},
	}
	for _, c := range cases {
		t.Run(c.subject, func(t *testing.T) {
			typ, scope, breaking := ParseConventional(c.subject)
			if typ != c.typ || scope != c.scope || breaking != c.breaking {
				t.Fatalf("got (%q,%q,%v) want (%q,%q,%v)", typ, scope, breaking, c.typ, c.scope, c.breaking)
			}
		})
	}
}

func TestRankSignificant(t *testing.T) {
	commits := []Commit{
		{SHA: "a", Type: "chore", Lines: 1000},
		{SHA: "b", Type: "feat", Lines: 10},
		{SHA: "c", Type: "fix", Lines: 50},
		{SHA: "d", Type: "refactor", Breaking: true, Lines: 30},
		{SHA: "e", Type: "docs", Lines: 5},
		{SHA: "f", Type: "feat", Lines: 10},
		{SHA: "g", Type: "fix", Lines: 70},
		{SHA: "h", Type: "feat", Lines: 1},
		{SHA: "i", Type: "", Lines: 999},
	}
	got := RankSignificant(commits, 5)
	var shas []string
	for _, c := range got {
		shas = append(shas, c.SHA)
	}
	want := []string{"g", "c", "d", "b", "f"} // lines desc; ties keep input order
	if !reflect.DeepEqual(shas, want) {
		t.Fatalf("got %v want %v", shas, want)
	}
}

func TestRankSignificantEmpty(t *testing.T) {
	got := RankSignificant([]Commit{{SHA: "a", Type: "chore", Lines: 3}}, 5)
	if got == nil || len(got) != 0 {
		t.Fatalf("want empty non-nil slice, got %#v", got)
	}
}
