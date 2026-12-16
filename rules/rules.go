package rules

import (
	"path/filepath"
	"regexp"
	"time"
)

// Rule describes a single matching rule: a glob or regex pattern
// with an optional age threshold.
type Rule struct {
	// Glob is a filepath.Match-style pattern (e.g. "*.log", "tmp/**").
	// Empty means disabled.
	Glob string `yaml:"glob"`

	// Regex is a Go regexp pattern applied to the full file path.
	// Empty means disabled.
	Regex string `yaml:"regex"`

	// MinAge is the minimum age a file must have to be matched.
	// A file older than (now - MinAge) is a candidate.
	// Zero means no age check.
	MinAge time.Duration `yaml:"min_age"`
}

// Validate checks that at least one pattern is set and patterns compile.
func (r Rule) Validate() error {
	if r.Glob == "" && r.Regex == "" {
		return ErrNoPattern
	}
	if r.Regex != "" {
		if _, err := regexp.Compile(r.Regex); err != nil {
			return &ErrInvalidRegex{Pattern: r.Regex, Err: err}
		}
	}
	return nil
}

// Match reports whether the given file matches this rule.
// name is the relative path from the scanned root (e.g. "sub/dir/file.log").
func (r Rule) Match(name string, modTime time.Time, now time.Time) bool {
	if r.Glob != "" {
		if ok, _ := filepath.Match(r.Glob, name); ok {
			return true
		}
		// Also try matching against just the base name
		if ok, _ := filepath.Match(r.Glob, filepath.Base(name)); ok {
			return true
		}
	}
	if r.Regex != "" {
		re := regexp.MustCompile(r.Regex)
		if re.MatchString(name) {
			return true
		}
	}
	if r.MinAge > 0 && !modTime.IsZero() {
		if now.Sub(modTime) >= r.MinAge {
			return true
		}
	}
	return false
}

// Config holds all matching rules and exclusion patterns.
type Config struct {
	Rules     []Rule `yaml:"rules"`
	Excludes  []string `yaml:"excludes"`
}

// Validate checks all rules.
func (c Config) Validate() error {
	for i, r := range c.Rules {
		if err := r.Validate(); err != nil {
			return &ErrRuleIndex{Index: i, Err: err}
		}
	}
	return nil
}

// MatchAny checks whether the file matches at least one rule and is not excluded.
func (c Config) MatchAny(name string, modTime time.Time, now time.Time) bool {
	if isExcluded(name, c.Excludes) {
		return false
	}
	for _, r := range c.Rules {
		if r.Match(name, modTime, now) {
			return true
		}
	}
	return false
}

// isExcluded checks whether the name matches any exclude glob.
func isExcluded(name string, excludes []string) bool {
	for _, ex := range excludes {
		if ok, _ := filepath.Match(ex, name); ok {
			return true
		}
		if ok, _ := filepath.Match(ex, filepath.Base(name)); ok {
			return true
		}
	}
	return false
}

// --- errors ---

var ErrNoPattern = &ErrNoPatternError{}

type ErrNoPatternError struct{}

func (*ErrNoPatternError) Error() string {
	return "rule has no glob or regex pattern"
}

type ErrInvalidRegex struct {
	Pattern string
	Err     error
}

func (e *ErrInvalidRegex) Error() string {
	return "invalid regex pattern " + e.Pattern + ": " + e.Err.Error()
}

func (e *ErrInvalidRegex) Unwrap() error {
	return e.Err
}

type ErrRuleIndex struct {
	Index int
	Err   error
}

func (e *ErrRuleIndex) Error() string {
	return "rule at index " + itoa(e.Index) + ": " + e.Err.Error()
}

func (e *ErrRuleIndex) Unwrap() error {
	return e.Err
}

// itoa is a tiny helper to avoid fmt import in errors.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b [32]byte
	j := len(b)
	for i > 0 {
		j--
		b[j] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		j--
		b[j] = '-'
	}
	return string(b[j:])
}
