package now

import (
	"reflect"
	"testing"
	"time"
)

func TestParseWorktreePorcelain(t *testing.T) {
	out := "worktree /r/main\nHEAD aaaaaaaa\nbranch refs/heads/main\n\n" +
		"worktree /r/feat\nHEAD bbbbbbbb\nbranch refs/heads/feat/x\nlocked because\n\n" +
		"worktree /r/det\nHEAD cccccccc\ndetached\n\n" +
		"worktree /r/gone\nHEAD dddddddd\nbranch refs/heads/old\nprunable gitdir file points to non-existent location\n"
	want := []WorktreeEntry{
		{Path: "/r/main", Head: "aaaaaaaa", Branch: "main"},
		{Path: "/r/feat", Head: "bbbbbbbb", Branch: "feat/x"},
		{Path: "/r/det", Head: "cccccccc", Detached: true},
		{Path: "/r/gone", Head: "dddddddd", Branch: "old", Prunable: true},
	}
	if got := ParseWorktreePorcelain(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestParseWorktreePorcelainBare(t *testing.T) {
	out := "worktree /r/bare.git\nbare\n\nworktree /r/bare.git/.worktrees/main\nHEAD aaaa\nbranch refs/heads/main\n"
	got := ParseWorktreePorcelain(out)
	if len(got) != 2 || !got[0].Bare || got[1].Branch != "main" {
		t.Fatalf("unexpected %+v", got)
	}
	if got := ParseWorktreePorcelain(""); len(got) != 0 {
		t.Fatalf("empty input: %+v", got)
	}
}

func TestParseForEachRef(t *testing.T) {
	out := "main\tabc1234\torigin/main\t\t2025-06-01T10:00:00+02:00\tfeat: init\n" +
		"topic\tdef5678\torigin/topic\t[ahead 2, behind 1]\t2025-06-02T10:00:00Z\tfix(x): a\ttab in subject\n" +
		"solo\t0123456\t\t\t2025-06-03T10:00:00Z\tchore: nothing\n" +
		"stale\t9999999\torigin/stale\t[gone]\t2025-06-04T10:00:00Z\twip\n" +
		"ahead\t8888888\torigin/ahead\t[ahead 4]\t2025-06-05T10:00:00Z\ts\n"
	got := ParseForEachRef(out)
	if len(got) != 5 {
		t.Fatalf("got %d refs: %+v", len(got), got)
	}
	m := got[0]
	if m.Name != "main" || m.Head != "abc1234" || m.Upstream != "origin/main" || m.Unpushed != 0 || m.UpstreamGone {
		t.Fatalf("main: %+v", m)
	}
	if !m.CommittedAt.Equal(time.Date(2025, 6, 1, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("main date: %v", m.CommittedAt)
	}
	if got[1].Unpushed != 2 || got[1].Subject != "fix(x): a\ttab in subject" {
		t.Fatalf("topic: %+v", got[1])
	}
	if got[2].Upstream != "" || got[2].Unpushed != 0 {
		t.Fatalf("solo: %+v", got[2])
	}
	if !got[3].UpstreamGone || got[3].Unpushed != 0 || got[3].Upstream != "origin/stale" {
		t.Fatalf("stale: %+v", got[3])
	}
	if got[4].Unpushed != 4 {
		t.Fatalf("ahead: %+v", got[4])
	}
}

func TestParseForEachRefSkipsMalformed(t *testing.T) {
	if got := ParseForEachRef("garbage\n\n"); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestParseStatusV2(t *testing.T) {
	cases := []struct {
		name      string
		out       string
		dirty     bool
		untracked int
	}{
		{"clean", "", false, 0},
		{"modified", "1 .M N... 100644 100644 100644 aaa bbb file.go\n", true, 0},
		{"renamed", "2 R. N... 100644 100644 100644 aaa bbb R100 new\told\n", true, 0},
		{"unmerged", "u UU N... 1 2 3 4 aaa bbb ccc f\n", true, 0},
		{"untracked only", "? new.txt\n? other.txt\n", false, 2},
		{"mixed", "1 M. N... 100644 100644 100644 a b f\n? x\n", true, 1},
		{"ignored header lines", "# branch.oid abc\n# branch.head main\n", false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dirty, untracked := ParseStatusV2(c.out)
			if dirty != c.dirty || untracked != c.untracked {
				t.Fatalf("got (%v,%d) want (%v,%d)", dirty, untracked, c.dirty, c.untracked)
			}
		})
	}
}

func TestParseLog(t *testing.T) {
	out := "aaa1111\tfeat(now): add scan\t2025-06-01T10:00:00Z\n" +
		"\n" +
		" 3 files changed, 40 insertions(+), 2 deletions(-)\n" +
		"bbb2222\tfix: tab\tin subject\t2025-06-01T09:00:00Z\n" +
		"\n" +
		" 1 file changed, 5 deletions(-)\n" +
		"ccc3333\tchore: empty\t2025-06-01T08:00:00Z\n" +
		"ddd4444\tfeat!: boom\t2025-06-01T07:00:00Z\n" +
		"\n" +
		" 1 file changed, 7 insertions(+)\n"
	got := ParseLog(out)
	if len(got) != 4 {
		t.Fatalf("got %d: %+v", len(got), got)
	}
	if g := got[0]; g.SHA != "aaa1111" || g.Type != "feat" || g.Scope != "now" || g.Lines != 42 || g.Subject != "feat(now): add scan" ||
		!g.At.Equal(time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("first: %+v", g)
	}
	if g := got[1]; g.Subject != "fix: tab\tin subject" || g.Lines != 5 || g.Type != "fix" {
		t.Fatalf("second: %+v", g)
	}
	if g := got[2]; g.Lines != 0 || g.Type != "chore" {
		t.Fatalf("third: %+v", g)
	}
	if g := got[3]; !g.Breaking || g.Lines != 7 {
		t.Fatalf("fourth: %+v", g)
	}
}

func TestCountScopes(t *testing.T) {
	got := CountScopes([]Commit{{Scope: "a"}, {Scope: "b"}, {Scope: "a"}, {Scope: ""}})
	if !reflect.DeepEqual(got, map[string]int{"a": 2, "b": 1}) {
		t.Fatalf("got %v", got)
	}
	if got := CountScopes(nil); got == nil || len(got) != 0 {
		t.Fatalf("want empty non-nil map, got %#v", got)
	}
}

func TestParseLeftRightCount(t *testing.T) {
	l, r, err := ParseLeftRightCount("3\t5\n")
	if err != nil || l != 3 || r != 5 {
		t.Fatalf("got %d %d %v", l, r, err)
	}
	if _, _, err := ParseLeftRightCount("x"); err == nil {
		t.Fatal("want error")
	}
}

func TestParseStashBranches(t *testing.T) {
	out := "WIP on main: abc1234 feat: x\nOn feat/x: manual message\nWIP on main: def5678 y\nOn (no branch): detached\nweird\n"
	want := map[string]int{"main": 2, "feat/x": 1}
	if got := ParseStashBranches(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
