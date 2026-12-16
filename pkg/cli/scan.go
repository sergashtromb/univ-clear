package cli

import (
	"time"

	"github.com/spf13/cobra"

	"univ-clear/cleaner"
	"univ-clear/report"
)

func newScanCommand() *cobra.Command {
	var (
		jsonOut bool
	)

	cmd := &cobra.Command{
		Use:   "scan [flags] DIR...",
		Short: "Scan directories and produce a report (no deletion)",
		Long: `Scan the specified directories for files matching the configured rules.
Outputs a detailed report of found files, their sizes, and ages.

This command never deletes anything.`,
		Example: `  univ-clear scan -d /tmp -d /var/log -r "glob:*.log,min_age:7d"
  univ-clear scan -c config.yaml --json`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, lgr, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			// Merge positional args with --dir flag
			dirs := cfg.Directories
			if dirFlags, _ := cmd.Flags().GetStringArray("dir"); len(dirFlags) > 0 {
				dirs = dirFlags
			}
			if len(dirs) == 0 {
				return &ErrNoDirectories{}
			}

			lgr.Info("Starting scan", "directories", dirs)
			start := time.Now()

			rulesCfg := cfg.ToRules()
			if err := rulesCfg.Validate(); err != nil {
				return err
			}

			results, err := scanDirectories(dirs, *cfg, lgr)
			if err != nil {
				return err
			}

			// Build summary
			var totalFiles int
			var totalSize int64
			for _, dr := range results {
				totalFiles += len(dr.Files)
				for _, f := range dr.Files {
					totalSize += f.Size
				}
			}

			summary := report.Summary{
				TotalFiles:  totalFiles,
				TotalSize:   totalSize,
				EmptyDirs:   nil,
				DirsScanned: len(dirs),
				Duration:    time.Since(start),
			}

			if jsonOut {
				report.FormatJSON(cmd.OutOrStdout(), summary, results)
			} else {
				report.FormatText(cmd.OutOrStdout(), summary, results)
			}

			lgr.Info("Scan complete", "files", totalFiles, "size", cleaner.EstimateSize(nil))
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOut, "json", false, "output in JSON format")
	addDirectoryFlag(cmd)
	addRuleFlags(cmd)

	return cmd
}

type ErrNoDirectories struct{}

func (*ErrNoDirectories) Error() string {
	return "no directories specified. Use -d DIR or --config"
}
