package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/shalomb/kenno/internal/database"
	"github.com/shalomb/kenno/internal/now"
	"github.com/spf13/cobra"
)

var nowCmd = &cobra.Command{
	Use:   "now",
	Short: "Show what is in flight across your repositories",
}

var nowScanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Snapshot branches, worktrees and recent work of local repositories",
	Long: `Scan repositories for work in flight: unmerged and unpushed branches, dirty
worktrees, stashes and the significant (feat/fix/breaking) commits on each branch.

Repositories come from --repo (repeatable) or, when absent, from the same
project list as 'kenno projects'. Each repo is tiered hot/warm/cool/cold by the
newest mtime of its git metadata; cold repos are never scanned and are only
listed (as stubs) with --all-tiers. Repos with nothing in flight are omitted.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		repos, _ := cmd.Flags().GetStringArray("repo")
		allTiers, _ := cmd.Flags().GetBool("all-tiers")
		asJSON, _ := cmd.Flags().GetBool("json")
		hot, _ := cmd.Flags().GetDuration("hot")
		warm, _ := cmd.Flags().GetDuration("warm")
		cool, _ := cmd.Flags().GetDuration("cool")

		if hot > warm || warm > cool {
			return fmt.Errorf("thresholds must satisfy --hot <= --warm <= --cool (got %s, %s, %s)", hot, warm, cool)
		}
		cmd.SilenceUsage = true

		var inputs []now.RepoInput
		if len(repos) > 0 {
			for _, r := range repos {
				inputs = append(inputs, now.RepoInput{Path: r})
			}
		} else {
			var err error
			if inputs, err = projectRepoInputs(); err != nil {
				return err
			}
		}

		cachePath, _ := cmd.Flags().GetString("cache")
		var cache *now.Cache
		if cachePath != "" {
			var err error
			if cache, err = now.LoadCache(cachePath); err != nil {
				return err
			}
		}
		snap := now.Scan(context.Background(), inputs, now.Options{
			Thresholds: now.Thresholds{Hot: hot, Warm: warm, Cool: cool},
			AllTiers:   allTiers,
			Cache:      cache,
			Warnf: func(format string, args ...any) {
				fmt.Fprintf(os.Stderr, "warning: "+format+"\n", args...)
			},
		})

		if cache != nil {
			if err := cache.Save(cachePath); err != nil {
				fmt.Fprintf(os.Stderr, "warning: saving scan cache: %v\n", err)
			}
		}
		out := cmd.OutOrStdout()
		if asJSON {
			return json.NewEncoder(out).Encode(snap)
		}
		printSnapshotText(out, snap)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(nowCmd)
	nowCmd.AddCommand(nowScanCmd)

	f := nowScanCmd.Flags()
	f.StringArray("repo", nil, "Repository path to scan (repeatable); default is the 'kenno projects' list")
	f.Bool("all-tiers", false, "Also list cold repos (as unscanned stubs)")
	f.Bool("json", false, "Emit the snapshot as JSON")
	f.String("cache", defaultNowCachePath(), "Scan cache file (reuses unchanged warm/cool repos); empty disables")
	f.Duration("hot", now.DefaultThresholds.Hot, "Metadata age below which a repo is hot")
	f.Duration("warm", now.DefaultThresholds.Warm, "Metadata age below which a repo is warm")
	f.Duration("cool", now.DefaultThresholds.Cool, "Metadata age below which a repo is cool (older is cold)")
}

// projectRepoInputs returns the repositories 'kenno projects' lists.
func projectRepoInputs() ([]now.RepoInput, error) {
	db, err := database.New()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	projects, err := database.NewDatabaseCache(db).GetProjects()
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}
	inputs := make([]now.RepoInput, 0, len(projects))
	for _, p := range projects {
		inputs = append(inputs, now.RepoInput{Path: p.Path, Remote: p.RemoteURL})
	}
	return inputs, nil
}

func printSnapshotText(out io.Writer, snap now.Snapshot) {
	fmt.Fprintf(out, "%d repos (%s)\n", len(snap.Repos), snap.GeneratedAt.Format(time.RFC3339))
	for _, r := range snap.Repos {
		fmt.Fprintf(out, "%-4s %s [%s]\n", r.Tier, r.Path, r.DefaultBranch)
		for _, b := range r.Branches {
			state := ""
			if b.Merged {
				state += " merged"
			}
			if b.Orphan {
				state += " orphan"
			}
			if b.Worktree != nil && b.Worktree.Dirty {
				state += " dirty"
			}
			fmt.Fprintf(out, "     %s +%d/-%d unpushed=%d stashes=%d%s\n", b.Name, b.Ahead, b.Behind, b.Unpushed, b.Stashes, state)
		}
	}
}

// defaultNowCachePath is $XDG_CACHE_HOME/kenno/now-scan.json.
func defaultNowCachePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "kenno", "now-scan.json")
}
