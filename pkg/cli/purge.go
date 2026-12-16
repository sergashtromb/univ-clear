package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"univ-clear/cleaner"
	"univ-clear/report"
)

func newPurgeCommand() *cobra.Command {
	var (
		jsonOut bool
	)

	cmd := &cobra.Command{
		Use:   "purge [flags] DIR...",
		Short: "Remove empty directories after cleaning",
		Long: `First scans for matching files and deletes them (same as 'clean'),
then removes directories that became empty as a result.

Uses dry-run mode by default — use --yes to actually remove.`,
		Example: `  univ-clear purge -d /tmp -r "glob:*.tmp" --yes
  univ-clear purge -c config.yaml -y`,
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

			lgr.Info("Starting purge", "directories", dirs)
			start := time.Now()

			// Phase 1: scan and collect candidates
			results, err := scanDirectories(dirs, *cfg, lgr)
			if err != nil {
				return err
			}

			candidates := cleaner.RemoveCandidates(results)
			totalSize := cleaner.EstimateSize(candidates)

			// Summary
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
				lgr.Info("No files to purge")
				return nil
			}

			// Dry-run or actual purge
			return runAction(cmd, lgr, func() error {
				// Phase 2: delete files
				deletedFiles := 0
				for _, f := range candidates {
					lgr.Step("Removing file " + f.Path)
					if err := os.Remove(f.Path); err != nil {
						lgr.Error("Failed to remove file", "path", f.Path, "error", err)
						continue
					}
					deletedFiles++
				}

				// Phase 3: find and remove empty directories
				emptyDirs := findEmptyDirs(dirs)
				deletedDirs := 0
				// Sort by depth (deepest first) for safe removal
				sort.Slice(emptyDirs, func(i, j int) bool {
					return depth(emptyDirs[i]) > depth(emptyDirs[j])
				})
				for _, dir := range emptyDirs {
					lgr.Step("Removing empty dir " + dir)
					if err := os.RemoveAll(dir); err != nil {
						lgr.Error("Failed to remove dir", "path", dir, "error", err)
						continue
					}
					deletedDirs++
				}

				//lgr.Done("Purge complete",
				//	"deleted_files", deletedFiles,
				//	"deleted_dirs", deletedDirs,
				//	"total_size", totalSize,
				//)
				return nil
			})
		},
	}

	cmd.Flags().BoolVar(&jsonOut, "json", false, "output in JSON format")
	addDirectoryFlag(cmd)
	addRuleFlags(cmd)

	return cmd
}

// findEmptyDirs walks the given directories and returns a list of
// directories that are (or will be) empty. It uses a bottom-up approach.
func findEmptyDirs(dirs []string) []string {
	var emptyDirs []string

	for _, dir := range dirs {
		visited := make(map[string]bool)

		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				return nil
			}
			visited[path] = true
			return nil
		})
		if err != nil {
			continue
		}

		// Check bottom-up for empty directories
		paths := make([]string, 0, len(visited))
		for p := range visited {
			paths = append(paths, p)
		}
		// Sort by depth (deepest first)
		sortPathsByDepth(paths)

		for _, p := range paths {
			if isEmpty(p) {
				emptyDirs = append(emptyDirs, p)
			}
		}
	}

	return emptyDirs
}

// isEmpty checks if a directory is empty.
func isEmpty(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	_, err = f.Readdir(1)
	// fix
	return false
}

// sortPathsByDepth sorts paths by depth, deepest first.
func sortPathsByDepth(paths []string) {
	for i := 0; i < len(paths); i++ {
		for j := i + 1; j < len(paths); j++ {
			if depth(paths[j]) > depth(paths[i]) {
				paths[i], paths[j] = paths[j], paths[i]
			}
		}
	}
}

func depth(path string) int {
	return strings.Count(path, string(filepath.Separator)) + 1
}
