package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"univ-clear/cleaner"
	"univ-clear/config"
	"univ-clear/logger"
)

// version is set at build time via -ldflags.
var version = "dev"

// NewRootCommand creates the root CLI command with subcommands.
func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "univ-clear",
		Short: "Universal disk cleaner — scan, clean, and purge",
		Long: `univ-clear is a CLI tool for scanning directories for old or
matching files, reporting results, and optionally removing them.

It supports glob and regex patterns, age-based filtering,
exclusion rules, and YAML configuration files.`,
		Version: version,
	}

	// Global flags
	cmd.PersistentFlags().StringP("config", "c", "", "path to YAML config file")
	cmd.PersistentFlags().BoolP("json", "j", false, "output in JSON format")
	cmd.PersistentFlags().BoolP("yes", "y", false, "confirm deletion (skip dry-run)")
	cmd.PersistentFlags().BoolP("verbose", "v", false, "enable verbose/debug logging")

	viper.BindPFlags(cmd.PersistentFlags())

	// Subcommands
	cmd.AddCommand(newScanCommand())
	cmd.AddCommand(newCleanCommand())
	cmd.AddCommand(newPurgeCommand())

	return cmd
}

// loadConfig reads config from file and applies flag overrides.
func loadConfig(cmd *cobra.Command) (*config.Config, *logger.Logger, error) {
	jsonOut, _ := cmd.Flags().GetBool("json")

	lgr := logger.New(jsonOut)

	// Load from file
	cfgPath, _ := cmd.Flags().GetString("config")
	var cfg *config.Config
	var err error

	if cfgPath != "" {
		cfg, err = config.LoadFromFile(cfgPath)
		if err != nil {
			return nil, lgr, fmt.Errorf("load config: %w", err)
		}
		lgr.Info("Loaded config", "file", cfgPath)
	} else {
		cfg = &config.Config{}
	}

	// Flag overrides (flags take precedence over config)
	if dirs, err := cmd.Flags().GetStringArray("dir"); err == nil && len(dirs) > 0 {
		cfg.Directories = dirs
	}
	if rules, err := cmd.Flags().GetStringArray("rule"); err == nil && len(rules) > 0 {
		cfg.Rules = parseRuleFlags(rules)
	}
	if excludes, err := cmd.Flags().GetStringArray("exclude"); err == nil && len(excludes) > 0 {
		cfg.Excludes = excludes
	}
	if minAge, err := cmd.Flags().GetString("min-age"); err == nil && minAge != "" {
		d, err := time.ParseDuration(minAge)
		if err != nil {
			return nil, lgr, fmt.Errorf("parse min-age: %w", err)
		}
		cfg.DefaultMinAge = d
	}

	return cfg, lgr, nil
}

// parseRuleFlags converts --rule "glob:*.log,min_age:7d" into RuleConfig.
func parseRuleFlags(flags []string) []config.RuleConfig {
	var rules []config.RuleConfig
	for _, f := range flags {
		rc := config.RuleConfig{}
		parts := strings.Split(f, ",")
		for _, part := range parts {
			kv := strings.SplitN(part, ":", 2)
			if len(kv) != 2 {
				continue
			}
			key := strings.TrimSpace(kv[0])
			val := strings.TrimSpace(kv[1])
			switch key {
			case "glob":
				rc.Glob = val
			case "regex":
				rc.Regex = val
			case "min_age":
				if d, err := time.ParseDuration(val); err == nil {
					rc.MinAge = d
				}
			}
		}
		if rc.Glob != "" || rc.Regex != "" {
			rules = append(rules, rc)
		}
	}
	return rules
}

// scanDirectories performs the actual directory scan using os.DirFS.
func scanDirectories(dirs []string, rulesCfg config.Config, lgr *logger.Logger) ([]cleaner.DirResult, error) {
	var allResults []cleaner.DirResult
	cl := cleaner.New(rulesCfg.ToRules())

	for _, dir := range dirs {
		lgr.Step("Scanning " + dir)

		absDir, err := filepath.Abs(dir)
		if err != nil {
			absDir = dir
		}

		fsys := os.DirFS(dir)
		results, err := cl.ScanDir(fsys, ".")
		if err != nil {
			return nil, fmt.Errorf("scan %s: %w", dir, err)
		}

		// Rebuild results with absolute paths
		for _, dr := range results {
			for i := range dr.Files {
				dr.Files[i].Path = filepath.Join(absDir, dr.Files[i].Path)
			}
			dr.DirPath = absDir
			allResults = append(allResults, dr)
		}

		lgr.Done(fmt.Sprintf("Scanned %s — %d matching files", dir, len(results)))
	}

	return allResults, nil
}

// runAction executes the given function with confirmation.
// If --yes is not set, it prints what would be done and returns.
func runAction(cmd *cobra.Command, lgr *logger.Logger, action func() error) error {
	yes, _ := cmd.Flags().GetBool("yes")

	if !yes {
		lgr.Warn("Dry-run mode — no files will be deleted. Use --yes to confirm.")
		if err := action(); err != nil {
			return err
		}
		lgr.Warn("Dry-run complete. Re-run with --yes to apply changes.")
		return nil
	}

	return action()
}

// addDirectoryFlag adds a -d / --dir flag to the command.
func addDirectoryFlag(cmd *cobra.Command) {
	cmd.Flags().StringArrayP("dir", "d", []string{}, "directory to scan (can be repeated)")
	_ = cmd.MarkFlagRequired("dir")
}

// addRuleFlags adds rule-related flags to the command.
func addRuleFlags(cmd *cobra.Command) {
	cmd.Flags().StringArrayP("rule", "r", []string{}, "matching rule: glob:*.log,min_age:7d (can be repeated)")
	cmd.Flags().StringArrayP("exclude", "e", []string{}, "exclude pattern (can be repeated)")
	cmd.Flags().String("min-age", "0d", "default minimum file age (e.g. 7d, 24h)")
}

// collectFlags copies values from pflag.FlagSet into viper.
// This ensures flag overrides are applied before config loading.
func collectFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Changed {
			viper.Set(f.Name, f.Value)
		}
	})
}
