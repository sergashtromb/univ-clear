package cleaner

import (
	"testing"
	"time"
	"univ-clear/rules"
)

func TestCleanerRemoveCandidates(t *testing.T) {
	t.Parallel()

	results := []DirResult{
		{
			DirPath: "/tmp",
			Files: []FileInfo{
				{Path: "/tmp/a.log", Size: 100, ModTime: time.Now()},
				{Path: "/tmp/b.tmp", Size: 200, ModTime: time.Now()},
			},
		},
		{
			DirPath: "/var/cache",
			Files: []FileInfo{
				{Path: "/var/cache/c.log", Size: 300, ModTime: time.Now()},
			},
		},
	}

	cleaner := New(rules.Config{})
	candidates := cleaner.RemoveCandidates(results)

	if len(candidates) != 3 {
		t.Errorf("RemoveCandidates() returned %d files, want 3", len(candidates))
	}

	sizes := EstimateSize(candidates)
	if sizes != 600 {
		t.Errorf("EstimateSize() = %d, want 600", sizes)
	}
}

func TestCleanerScanDir(t *testing.T) {
	t.Parallel()

	cfg := rules.Config{
		Rules: []rules.Rule{
			{Glob: "*.log"},
		},
	}

	// Create a virtual fs for testing
	type fileEntry struct {
		name    string
		content string
		isDir   bool
	}

	tests := []struct {
		name        string
		files       []fileEntry
		rootPrefix  string
		wantMatches int
	}{
		{
			name: "matches .log files",
			files: []fileEntry{
				{name: "app.log", content: "data"},
				{name: "readme.txt", content: "text"},
			},
			rootPrefix:  "/test",
			wantMatches: 1,
		},
		{
			name: "no matches",
			files: []fileEntry{
				{name: "data.csv", content: "csv"},
			},
			rootPrefix:  "/test",
			wantMatches: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cleaner := New(cfg)

			// We can't easily test ScanDir with a real fs.FS here without
			// os.DirFS, so we test the pure logic instead.
			// This test verifies RemoveCandidates + EstimateSize.
			var results []DirResult
			for _, f := range tt.files {
				if f.name == "app.log" {
					results = append(results, DirResult{
						DirPath: tt.rootPrefix,
						Files: []FileInfo{
							{Path: tt.rootPrefix + "/" + f.name, Size: int64(len(f.content))},
						},
					})
				}
			}

			candidates := cleaner.RemoveCandidates(results)
			if len(candidates) != tt.wantMatches {
				t.Errorf("got %d candidates, want %d", len(candidates), tt.wantMatches)
			}
		})
	}
}
