package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConfigToRules(t *testing.T) {
	t.Parallel()

	cfg := &Config{
		Rules: []RuleConfig{
			{Glob: "*.log", MinAge: 7 * 24 * time.Hour},
			{Regex: `\.(tmp|bak)$`},
		},
		Excludes:    []string{"important.*"},
		DefaultMinAge: 30 * 24 * time.Hour,
	}

	rulesCfg := cfg.ToRules()

	if len(rulesCfg.Rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rulesCfg.Rules))
	}

	// First rule should have explicit min age
	if rulesCfg.Rules[0].MinAge != 7*24*time.Hour {
		t.Errorf("rule[0] min_age = %v, want %v", rulesCfg.Rules[0].MinAge, 7*24*time.Hour)
	}

	// Second rule should inherit default min age
	if rulesCfg.Rules[1].MinAge != 30*24*time.Hour {
		t.Errorf("rule[1] min_age = %v, want %v", rulesCfg.Rules[1].MinAge, 30*24*time.Hour)
	}

	if len(rulesCfg.Excludes) != 1 || rulesCfg.Excludes[0] != "important.*" {
		t.Errorf("excludes = %v, want [important.*]", rulesCfg.Excludes)
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name:    "no directories — error",
			cfg:     &Config{Directories: []string{}},
			wantErr: true,
		},
		{
			name:    "directories but no rules — error",
			cfg:     &Config{Directories: []string{"/tmp"}},
			wantErr: true,
		},
		{
			name: "valid config",
			cfg: &Config{
				Directories: []string{"/tmp"},
				Rules:       []RuleConfig{{Glob: "*.log"}},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadFromFile(t *testing.T) {
	t.Parallel()

	// Create a temp YAML file
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
directories:
  - /tmp
  - /var/log
rules:
  - glob: "*.log"
    min_age: 7d
  - glob: "*.tmp"
excludes:
  - important.log
default_min_age: 30d
`
	err := os.WriteFile(cfgPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFromFile(cfgPath)
	if err != nil {
		t.Fatalf("LoadFromFile() error: %v", err)
	}

	if len(cfg.Directories) != 2 {
		t.Errorf("directories = %v, want 2", cfg.Directories)
	}

	if cfg.ConfigPath != cfgPath {
		t.Errorf("ConfigPath = %q, want %q", cfg.ConfigPath, cfgPath)
	}
}
