package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"univ-clear/cleaner"

	"univ-clear/report"
)

func newCleanCommand() *cobra.Command {
	var (
		jsonOut bool
	)

	cmd := &cobra.Command{
		Use:   "clean [flags] DIR...",
		Short: "Scan and delete matching files",
		Long: `Scan the specified directories for files matching the configured rules,
then delete them. Uses dry-run mode by default — use --yes to actually delete.`,
		Example: `  univ-clear clean -d /tmp -r "glob:*.tmp" --yes
  univ-clear clean -c config.yaml -y`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, lgr, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			dirs := cfg.Directories
			if dirFlags, _ := cmd.Flags().GetStringArray("dir"); len(dirFlags) > 0 {
				dirs = dirFlags
			}
			if len(dirs) == 0 {
				return &ErrNoDirectories{}
			}

			rulesCfg := cfg.ToRules()
			if err := rulesCfg.Validate(); err != nil {
				return err
			}

			lgr.Info("Starting clean", "directories", dirs)
			start := time.Now()

			results, err := scanDirectories(dirs, *cfg, lgr)
			if err != nil {
				return err
			}

			candidates := cleaner.RemoveCandidates(results)
			totalSize := cleaner.EstimateSize(candidates)

			// Print summary before acting
			summary := report.Summary{
				TotalFiles:  len(candidates),
				TotalSize:   totalSize,
				DirsScanned: len(dirs),
				Duration:    time.Since(start),
			}

			if jsonOut {
				report.FormatJSON(cmd.OutOrStdout(), summary, results)
			} else {
				report.FormatText(cmd.OutOrStdout(), summary, results)
			}

			if len(candidates) == 0 {
				lgr.Info("No files to clean")
				return nil
			}

			// Dry-run or actual delete
			return runAction(cmd, lgr, func() error {
				deleted := 0
				for _, f := range candidates {
					lgr.Step("Removing " + f.Path)
					if err := os.Remove(f.Path); err != nil {
						lgr.Error("Failed to remove", "path", f.Path, "error", err)
						continue
					}
					deleted++
				}
				lgr.Done(fmt.Sprintf("Clean complete: deleted %d files, total size %s", deleted, totalSize))
				return nil
			})
		},
	}

	cmd.Flags().BoolVar(&jsonOut, "json", false, "output in JSON format")
	addDirectoryFlag(cmd)
	addRuleFlags(cmd)

	return cmd
}
