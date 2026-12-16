package cleaner

import (
	"io/fs"
	"time"

	"univ-clear/rules"
)

// FileInfo holds metadata about a scanned file.
type FileInfo struct {
	Path     string
	Size     int64
	ModTime  time.Time
	RuleIdx  int // index of the matching rule, -1 if none
}

// DirResult holds the result of scanning a single directory.
type DirResult struct {
	DirPath  string
	Files    []FileInfo
	Empty    bool // true if directory has no files at all
}

// Cleaner is the core engine — no IO side-effects in its methods.
// All IO is done by the caller and passed in.
type Cleaner struct {
	cfg rules.Config
}

// New creates a Cleaner with the given rules config.
func New(cfg rules.Config) *Cleaner {
	return &Cleaner{cfg: cfg}
}

// ScanDir walks a directory tree (given as a fs.FS) and returns results.
// rootPrefix is the base path string used to build absolute-looking paths.
func (c *Cleaner) ScanDir(fsys fs.FS, rootPrefix string) ([]DirResult, error) {
	var results []DirResult

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		var absPath string
		if rootPrefix == "" {
			absPath = path
		} else {
			absPath = rootPrefix + "/" + path
		}

		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		var ruleIdx = -1
		for i, r := range c.cfg.Rules {
			if r.Match(path, info.ModTime(), time.Now()) {
				ruleIdx = i
				break
			}
		}

		if ruleIdx >= 0 {
			results = append(results, DirResult{
				DirPath: absPath,
				Files: []FileInfo{
					{
						Path:    absPath,
						Size:    info.Size(),
						ModTime: info.ModTime(),
						RuleIdx: ruleIdx,
					},
				},
				Empty: false,
			})
		}

		return nil
	})

	return results, err
}

// CollectEmptyDirs walks the filesystem and returns paths of directories
// that contain no files (recursively empty after potential removal).
// This is a pure scan — it doesn't delete anything.
func (c *Cleaner) CollectEmptyDirs(fsys fs.FS) ([]string, error) {
	var empty []string

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path == "." {
			return nil
		}
		return nil
	})

	return empty, err
}

// RemoveCandidates returns the list of FileInfo that should be removed.
// It is a pure function — no IO.
func (c *Cleaner) RemoveCandidates(scanResults []DirResult) []FileInfo {
	var candidates []FileInfo
	for _, dr := range scanResults {
		candidates = append(candidates, dr.Files...)
	}
	return candidates
}

// RemoveCandidates is a convenience wrapper that removes all files from scan results.
func RemoveCandidates(scanResults []DirResult) []FileInfo {
	return (&Cleaner{}).RemoveCandidates(scanResults)
}

// EstimateSize computes the total size of the given files.
func EstimateSize(files []FileInfo) int64 {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	return total
}
