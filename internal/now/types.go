// Package now builds a "what am I working on right now" snapshot of local git
// repositories using only shallow git commands.
package now

import "time"

// SnapshotVersion is the version of the JSON contract emitted by Scan.
const SnapshotVersion = 1

// Tier classifies a repository by how recently its git metadata changed.
type Tier string

const (
	TierHot  Tier = "hot"
	TierWarm Tier = "warm"
	TierCool Tier = "cool"
	TierCold Tier = "cold"
)

// Thresholds are the maximum metadata ages for the hot, warm and cool tiers.
// Anything older than Cool is cold.
type Thresholds struct {
	Hot  time.Duration
	Warm time.Duration
	Cool time.Duration
}

// DefaultThresholds are 48h / 14d / 90d.
var DefaultThresholds = Thresholds{
	Hot:  48 * time.Hour,
	Warm: 336 * time.Hour,
	Cool: 2160 * time.Hour,
}

// Snapshot is the v1 JSON document emitted by `kenno now scan --json`.
type Snapshot struct {
	Version     int       `json:"version"`
	GeneratedAt time.Time `json:"generated_at"`
	Repos       []Repo    `json:"repos"`
}

// Repo is one repository in a Snapshot.
type Repo struct {
	Path          string    `json:"path"`
	Name          string    `json:"name"`
	Remote        string    `json:"remote"`
	DefaultBranch string    `json:"default_branch"`
	Tier          Tier      `json:"tier"`
	MetadataMtime time.Time `json:"metadata_mtime"`
	Scanned       bool      `json:"scanned"`
	Branches      []Branch  `json:"branches"`
}

// Branch is a local branch with its state relative to its base and upstream.
type Branch struct {
	Name         string         `json:"name"`
	Head         string         `json:"head"`
	Upstream     *string        `json:"upstream"`
	Ahead        int            `json:"ahead"`
	Behind       int            `json:"behind"`
	Unpushed     int            `json:"unpushed"`
	Base         string         `json:"base"`
	Merged       bool           `json:"merged"`
	LastCommitAt time.Time      `json:"last_commit_at"`
	LastSubject  string         `json:"last_subject"`
	Worktree     *WorktreeState `json:"worktree"`
	Significant  []Commit       `json:"significant"`
	Scopes       map[string]int `json:"scopes"`
	Stashes      int            `json:"stashes"`
	Orphan       bool           `json:"orphan"`
}

// WorktreeState is the working tree checked out on a branch.
type WorktreeState struct {
	Path      string `json:"path"`
	Dirty     bool   `json:"dirty"`
	Untracked int    `json:"untracked"`
}

// Commit is a commit between a branch's base and head.
type Commit struct {
	SHA      string    `json:"sha"`
	Type     string    `json:"type"`
	Scope    string    `json:"scope"`
	Breaking bool      `json:"breaking"`
	Subject  string    `json:"subject"`
	At       time.Time `json:"at"`
	Lines    int       `json:"lines"`
}
