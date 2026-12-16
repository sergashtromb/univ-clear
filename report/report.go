package report

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"univ-clear/cleaner"
)

// Summary holds the overall scan summary.
type Summary struct {
	TotalFiles    int
	TotalSize     int64
	EmptyDirs     []string
	DirsScanned   int
	Duration      time.Duration
}

// FormatText renders the summary as human-readable text.
func FormatText(w io.Writer, summary Summary, dirResults []cleaner.DirResult) {
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(w, "\n=== UniveClean Scan Report ===\n")
	fmt.Fprintf(w, "Time:        %s\n", now)
	fmt.Fprintf(w, "Dirs scanned: %d\n", summary.DirsScanned)
	fmt.Fprintf(w, "Files found:  %d\n", summary.TotalFiles)
	fmt.Fprintf(w, "Total size:   %s\n", humanSize(summary.TotalSize))

	if summary.TotalFiles > 0 {
		fmt.Fprintln(w, "\n--- Files ---")
		ww := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "  "+strings.Repeat("-", 80))
		fmt.Fprintf(w, "  %-60s %10s %s\n", "PATH", "SIZE", "MODIFIED")
		fmt.Fprintln(w, "  "+strings.Repeat("-", 80))

		// Sort by path for deterministic output
		type fileRow struct {
			path    string
			size    int64
			modTime time.Time
		}
		var rows []fileRow
		for _, dr := range dirResults {
			for _, f := range dr.Files {
				rows = append(rows, fileRow{f.Path, f.Size, f.ModTime})
			}
		}
		sort.Slice(rows, func(i, j int) bool {
			return rows[i].path < rows[j].path
		})
		for _, r := range rows {
			fmt.Fprintf(w, "  %-60s %10s %s\n",
				r.path,
				humanSize(r.size),
				r.modTime.Format("2006-01-02 15:04:05"),
			)
		}
		ww.Flush()
	}

	if len(summary.EmptyDirs) > 0 {
		fmt.Fprintln(w, "\n--- Empty Directories ---")
		for _, d := range summary.EmptyDirs {
			fmt.Fprintf(w, "  %s\n", d)
		}
	}

	fmt.Fprintf(w, "\n==============================\n")
}

// FormatJSON renders the summary as JSON.
func FormatJSON(w io.Writer, summary Summary, dirResults []cleaner.DirResult) {
	fmt.Fprintln(w, "{")
	fmt.Fprintf(w, "  \"time\": \"%s\",\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(w, "  \"dirs_scanned\": %d,\n", summary.DirsScanned)
	fmt.Fprintf(w, "  \"total_files\": %d,\n", summary.TotalFiles)
	fmt.Fprintf(w, "  \"total_size_bytes\": %d,\n", summary.TotalSize)

	fmt.Fprintln(w, "  \"files\": [")
	type fileRow struct {
		path    string
		size    int64
		modTime time.Time
	}
	var rows []fileRow
	for _, dr := range dirResults {
		for _, f := range dr.Files {
			rows = append(rows, fileRow{f.Path, f.Size, f.ModTime})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].path < rows[j].path
	})
	for i, r := range rows {
		comma := ","
		if i == len(rows)-1 {
			comma = ""
		}
		fmt.Fprintf(w, "    {\"path\": %q, \"size\": %d, \"mod_time\": %q}%s\n",
			r.path, r.size, r.modTime.Format(time.RFC3339), comma)
	}
	fmt.Fprintln(w, "  ],")

	fmt.Fprintln(w, "  \"empty_dirs\": [")
	for i, d := range summary.EmptyDirs {
		comma := ","
		if i == len(summary.EmptyDirs)-1 {
			comma = ""
		}
		fmt.Fprintf(w, "    %q%s\n", d, comma)
	}
	fmt.Fprintln(w, "  ]")
	fmt.Fprintln(w, "}")
}

// humanSize formats bytes into a human-readable string.
func humanSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	if n < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(n)/(1024*1024*1024))
}
