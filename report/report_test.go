package report

import (
	"bytes"
	"testing"
	"time"

	"univ-clear/cleaner"
)

func TestHumanSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
		{2147483648, "2.0 GB"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			got := humanSize(tt.input)
			if got != tt.want {
				t.Errorf("humanSize(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatText(t *testing.T) {
	t.Parallel()

	dirResults := []cleaner.DirResult{
		{
			DirPath: "/tmp",
			Files: []cleaner.FileInfo{
				{Path: "/tmp/a.log", Size: 1024, ModTime: time.Now()},
			},
		},
	}
	summary := Summary{
		TotalFiles:    1,
		TotalSize:     1024,
		EmptyDirs:     []string{"/tmp/empty"},
		DirsScanned:   1,
		Duration:      0,
	}

	var buf bytes.Buffer
	FormatText(&buf, summary, dirResults)

	output := buf.String()
	if !bytes.Contains([]byte(output), []byte("Total files:  1")) {
		t.Error("FormatText missing 'Total files: 1'")
	}
	if !bytes.Contains([]byte(output), []byte("/tmp/a.log")) {
		t.Error("FormatText missing file path")
	}
	if !bytes.Contains([]byte(output), []byte("/tmp/empty")) {
		t.Error("FormatText missing empty dir")
	}
}

func TestFormatJSON(t *testing.T) {
	t.Parallel()

	dirResults := []cleaner.DirResult{
		{
			DirPath: "/tmp",
			Files: []cleaner.FileInfo{
				{Path: "/tmp/a.log", Size: 2048, ModTime: time.Now()},
			},
		},
	}
	summary := Summary{
		TotalFiles:    1,
		TotalSize:     2048,
		DirsScanned:   1,
	}

	var buf bytes.Buffer
	FormatJSON(&buf, summary, dirResults)

	output := buf.Bytes()
	if !bytes.Contains(output, []byte(`"total_files": 1`)) {
		t.Error("FormatJSON missing total_files")
	}
	if !bytes.Contains(output, []byte(`/tmp/a.log`)) {
		t.Error("FormatJSON missing file path")
	}
	if !bytes.Contains(output, []byte(`"total_size_bytes": 2048`)) {
		t.Error("FormatJSON missing total_size_bytes")
	}
}
