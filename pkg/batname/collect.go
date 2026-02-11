package batname

import (
	"os"
	"path/filepath"
	"sort"
)

// FileInfo represents a file to be renamed
type FileInfo struct {
	Path     string // Full path to the file
	Dir      string // Directory containing the file
	Name     string // File name without extension
	Ext      string // File extension (including dot)
	NewPath  string // New full path after rename
	NewName  string // New file name without extension
	NewExt   string // New file extension
	Conflict int    // Conflict counter (0 means no conflict)
}

// CollectFiles collects files from the target directory
func CollectFiles(config *Config) ([]string, error) {
	var files []string

	absDir, err := filepath.Abs(config.Directory)
	if err != nil {
		return nil, err
	}

	if config.Recursive {
		err = filepath.Walk(absDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			files = append(files, path)
			return nil
		})
	} else {
		entries, err := os.ReadDir(absDir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, filepath.Join(absDir, entry.Name()))
			}
		}
	}

	if err != nil {
		return nil, err
	}

	// Sort files for consistent ordering
	sort.Strings(files)

	return files, nil
}

// GroupFilesByDir groups files by their parent directory
func GroupFilesByDir(files []string) map[string][]string {
	groups := make(map[string][]string)
	for _, file := range files {
		dir := filepath.Dir(file)
		groups[dir] = append(groups[dir], file)
	}

	// Sort files within each group
	for dir := range groups {
		sort.Strings(groups[dir])
	}

	return groups
}
