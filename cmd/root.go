// Package cmd implements our commands
package cmd

/*
Copyright © 2023 shalomb <s.bhooshi@gmail.com>
*/

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/shalomb/kenno/internal/paths"

	"github.com/spf13/cobra"
	// "github.com/spf13/viper"
)

var (
	// Debug Enable debugging
	Debug bool
	// Crontab Generate crontab configuration
	Crontab bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "kenno",
	Short: "Find, rank and jump to your Git projects and working directories",
	Long: `kenno indexes the Git repositories and directories you actually work in
and keeps them in a local SQLite database, so shell pickers (fzf, zoxide-style
jumpers, tmux session switchers) can query them instantly.

  kenno projects           Git repositories under your configured project roots
  kenno dirs               Directories ranked by frecency (how often + how recently)
  kenno github             Your GitHub repositories, via the gh CLI
  kenno clone OWNER/REPO   Clone into a predictable location
  kenno sync               Refresh metadata in the background (cron-friendly)

Run 'kenno --crontab' for a suggested crontab that keeps the index warm.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return paths.AdoptLegacyCache()
	},
	Run: func(cmd *cobra.Command, args []string) {
		if Crontab {
			generateCrontab()
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.kenno.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolVarP(&Crontab, "crontab", "", false, "Generate ideal crontab configuration")

	// rootCmd.PersistentFlags().BoolVarP(&Debug, "debug", "d", false, "Display debugging output in the console. (default: false)")
	// viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
}

// generateCrontab generates an ideal crontab configuration for kenno
func generateCrontab() {
	kennoPath, err := exec.LookPath("kenno")
	if err != nil {
		// Fallback to current executable path
		kennoPath, err = os.Executable()
		if err != nil {
			kennoPath = "/usr/local/bin/kenno" // Default fallback
		}
	}

	// Check if updatedb is available
	hasUpdatedb := false
	if _, err := exec.LookPath("updatedb"); err == nil {
		hasUpdatedb = true
	}

	// Check current crontab
	currentCrontab := getCurrentCrontab()

	fmt.Println("# Ideal crontab configuration for kenno")
	fmt.Println("# Generated on:", getCurrentTime())
	fmt.Println("#")
	fmt.Println("# To install: crontab -e")
	fmt.Println("# Copy the lines below (uncomment as needed)")
	fmt.Println()

	if hasUpdatedb {
		if !strings.Contains(currentCrontab, "updatedb") {
			fmt.Println("# Update locate database daily at 2 AM")
			fmt.Println("0 2 * * * /usr/bin/updatedb")
		} else {
			fmt.Println("# updatedb already configured in crontab")
		}
		fmt.Println()
	}

	if !strings.Contains(currentCrontab, "kenno projects") {
		fmt.Println("# Refresh project cache daily at 3 AM (after updatedb)")
		fmt.Printf("0 3 * * * %s projects --refresh\n", kennoPath)
	} else {
		fmt.Println("# kenno projects already configured in crontab")
	}
	fmt.Println()

	if !strings.Contains(currentCrontab, "kenno dirs") {
		fmt.Println("# Refresh directory cache every 2 hours")
		fmt.Printf("0 */2 * * * %s dirs --refresh\n", kennoPath)
	} else {
		fmt.Println("# kenno dirs already configured in crontab")
	}
	fmt.Println()

	if !strings.Contains(currentCrontab, "kenno update") {
		fmt.Println("# Update databases every 6 hours")
		fmt.Printf("0 */6 * * * %s update\n", kennoPath)
	} else {
		fmt.Println("# kenno update already configured in crontab")
	}
	fmt.Println()

	if !strings.Contains(currentCrontab, "kenno sync") {
		fmt.Println("# Sync GitHub repository metadata daily at 5 AM")
		fmt.Printf("0 5 * * * %s sync --type full\n", kennoPath)
	} else {
		fmt.Println("# kenno sync already configured in crontab")
	}
	fmt.Println()

	fmt.Println("# Optional: Data export for external tools")
	fmt.Printf("# 0 4 * * * %s projects --format json > ~/.cache/kenno/projects-$(date +\\%%Y\\%%m\\%%d).json\n", kennoPath)
	fmt.Printf("# 0 4 * * * %s dirs --format json > ~/.cache/kenno/dirs-$(date +\\%%Y\\%%m\\%%d).json\n", kennoPath)
	fmt.Println()

	fmt.Println("# Optional: Weekly cache cleanup")
	fmt.Printf("# 0 5 * * 0 %s projects --clear-cache\n", kennoPath)
	fmt.Printf("# 0 5 * * 0 %s dirs --clear-cache\n", kennoPath)
	fmt.Println()

	fmt.Println("# Optional: Health monitoring")
	fmt.Printf("# 0 6 * * * %s projects --format simple | wc -l > ~/.cache/kenno/project-count-$(date +\\%%Y\\%%m\\%%d).txt\n", kennoPath)
}

// getCurrentCrontab returns the current user's crontab
func getCurrentCrontab() string {
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		return "" // No crontab or error
	}
	return string(output)
}

// getCurrentTime returns the current time in a readable format
func getCurrentTime() string {
	cmd := exec.Command("date")
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(output))
}
