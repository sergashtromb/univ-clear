package config

import (
	"fmt"
	"os"
	"time"

	"univ-clear/rules"
)

// Config holds the full application configuration, loaded from YAML
// and potentially overridden by CLI flags.
type Config struct {
	// Directories to scan
	Directories []string `yaml:"directories"`

	// Rules for matching files
	Rules []RuleConfig `yaml:"rules"`

	// Patterns to exclude from scanning
	Excludes []string `yaml:"excludes"`

	// Default minimum age for files (applied when rule doesn't specify)
	DefaultMinAge time.Duration `yaml:"default_min_age"`

	// Config file path (internal, not serialized)
	ConfigPath string `yaml:"-"`
}

// RuleConfig is a YAML-serializable version of rules.Rule.
type RuleConfig struct {
	Glob   string        `yaml:"glob"`
	Regex  string        `yaml:"regex"`
	MinAge time.Duration `yaml:"min_age"`
}

// ToRules converts RuleConfig slice to rules.Config.
func (c *Config) ToRules() rules.Config {
	r := make([]rules.Rule, len(c.Rules))
	for i, rc := range c.Rules {
		rule := rules.Rule{
			Glob:   rc.Glob,
			Regex:  rc.Regex,
			MinAge: rc.MinAge,
		}
		// Apply default min age if rule doesn't specify one
		if rule.MinAge == 0 && c.DefaultMinAge > 0 {
			rule.MinAge = c.DefaultMinAge
		}
		r[i] = rule
	}
	return rules.Config{
		Rules:    r,
		Excludes: c.Excludes,
	}
}

// Validate checks the configuration.
func (c *Config) Validate() error {
	if len(c.Directories) == 0 {
		return fmt.Errorf("no directories specified")
	}
	rc := c.ToRules()
	return rc.Validate()
}

// LoadFromFile reads configuration from a YAML file.
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	cfg := &Config{ConfigPath: path}
	if err := yamlUnmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	return cfg, nil
}

// yamlUnmarshal decodes YAML data.
// We use a simple approach to avoid external dependencies in this package.
func yamlUnmarshal(data []byte, v any) error {
	// Use gopkg.in/yaml.v3
	return unmarshalYAML(data, v)
}
