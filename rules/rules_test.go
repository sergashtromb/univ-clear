package rules

import (
	"testing"
	"time"
)

func TestRuleValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		rule    Rule
		wantErr bool
	}{
		{
			name:    "empty rule — error",
			rule:    Rule{},
			wantErr: true,
		},
		{
			name:    "glob only — ok",
			rule:    Rule{Glob: "*.log"},
			wantErr: false,
		},
		{
			name:    "regex only — ok",
			rule:    Rule{Regex: `\.(tmp|bak)$`},
			wantErr: false,
		},
		{
			name:    "both — ok",
			rule:    Rule{Glob: "*.log", Regex: `tmp/.*`},
			wantErr: false,
		},
		{
			name:    "invalid regex — error",
			rule:    Rule{Regex: "[invalid"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.rule.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRuleMatch(t *testing.T) {
	t.Parallel()
	now := time.Now()

	tests := []struct {
		name    string
		rule    Rule
		file    string
		modTime time.Time
		want    bool
	}{
		{
			name:  "glob match",
			rule:  Rule{Glob: "*.log"},
			file:  "app.log",
			modTime: now,
			want:  true,
		},
		{
			name:  "glob no match",
			rule:  Rule{Glob: "*.log"},
			file:  "app.txt",
			modTime: now,
			want:  false,
		},
		{
			name:  "glob match base name in sub-path",
			rule:  Rule{Glob: "*.log"},
			file:  "sub/app.log",
			modTime: now,
			want:  true,
		},
		{
			name:  "regex match",
			rule:  Rule{Regex: `\.(tmp|bak)$`},
			file:  "cache.tmp",
			modTime: now,
			want:  true,
		},
		{
			name:  "regex no match",
			rule:  Rule{Regex: `\.(tmp|bak)$`},
			file:  "data.csv",
			modTime: now,
			want:  false,
		},
		{
			name:    "age check — old enough",
			rule:    Rule{Glob: "*", MinAge: 30 * 24 * time.Hour},
			file:    "old.log",
			modTime: now.Add(-60 * 24 * time.Hour),
			want:    true,
		},
		{
			name:    "age check — too recent",
			rule:    Rule{Glob: "*", MinAge: 30 * 24 * time.Hour},
			file:    "new.log",
			modTime: now.Add(-1 * 24 * time.Hour),
			want:    false,
		},
		{
			name:    "age check — no mod time",
			rule:    Rule{Glob: "*", MinAge: 30 * 24 * time.Hour},
			file:    "zero.log",
			modTime: time.Time{},
			want:    false,
		},
		{
			name:  "glob + regex both set — glob matches",
			rule:  Rule{Glob: "*.log", Regex: `.*`},
			file:  "test.log",
			modTime: now,
			want:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.rule.Match(tt.file, tt.modTime, now)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.file, got, tt.want)
			}
		})
	}
}

func TestConfigMatchAny(t *testing.T) {
	t.Parallel()
	now := time.Now()

	cfg := Config{
		Rules: []Rule{
			{Glob: "*.log"},
			{Regex: `\.(tmp|bak)$`},
		},
		Excludes: []string{"important.log", "keep/*"},
	}

	tests := []struct {
		name string
		file string
		want bool
	}{
		{"matches first rule", "app.log", true},
		{"matches second rule", "cache.tmp", true},
		{"excluded by name", "important.log", false},
		{"excluded by glob", "keep/old.tmp", false},
		{"no match", "data.csv", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := cfg.MatchAny(tt.file, now, now)
			if got != tt.want {
				t.Errorf("MatchAny(%q) = %v, want %v", tt.file, got, tt.want)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name:    "valid config",
			cfg:     Config{Rules: []Rule{{Glob: "*.log"}}},
			wantErr: false,
		},
		{
			name:    "invalid rule in list",
			cfg:     Config{Rules: []Rule{{}, {Glob: "*.log"}}},
			wantErr: true,
		},
		{
			name:    "empty config",
			cfg:     Config{},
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
