package batname

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Rename represents a rename operation
type Rename struct {
	OldPath  string
	NewPath  string
	OldExt   string // Original extension (for conflict resolution)
	IsSuffix bool   // Whether this is a suffix change operation
}

// GenerateRenames generates new names for files based on config
func GenerateRenames(files []string, config *Config) ([]Rename, error) {
	var renames []Rename

	if config.Recursive {
		// Group by directory and process each separately
		groups := GroupFilesByDir(files)
		for _, dirFiles := range groups {
			dirRenames := generateRenamesForDir(dirFiles, config)
			renames = append(renames, dirRenames...)
		}
	} else {
		renames = generateRenamesForDir(files, config)
	}

	return renames, nil
}

// generateRenamesForDir generates renames for files in a single directory
func generateRenamesForDir(files []string, config *Config) []Rename {
	var renames []Rename

	for i, file := range files {
		dir, name, ext := SplitPath(file)
		// Apply starting number offset
		num := i + config.StartNum

		var newName, newExt string
		var isSuffix bool

		switch {
		case config.Replace:
			// -x: String replacement in filename
			newName = strings.ReplaceAll(name, config.ReplaceOld, config.ReplaceNew)
			newExt = ext
			isSuffix = false
		case config.Suffix != "":
			// -s: Change suffix
			newName = name
			// Handle case where both name and ext might cause collision
			if HasExpression(config.Suffix) {
				newExt = EvaluateSuffixExpression(config.Suffix, num)
			} else {
				newExt = config.Suffix
			}
			isSuffix = true
		default:
			// -e: Expression-based renaming
			if config.Expression != "" {
				expr := NewExpression(config.Expression)
				newName = expr.Evaluate(num)
				newExt = ext
			} else {
				// Default: natural number increment
				newName = formatNumber(num, 0)
				newExt = ext
			}
			isSuffix = false
		}

		newPath := JoinPath(dir, newName, newExt)
		renames = append(renames, Rename{
			OldPath:  file,
			NewPath:  newPath,
			OldExt:   ext,
			IsSuffix: isSuffix,
		})
	}

	return renames
}

// ResolveConflicts handles naming conflicts
// For -s (suffix change): append old extension to filename (e.g., a.jpg.mp3)
// For other cases: add prefix like [{0}]-
func ResolveConflicts(renames []Rename) []Rename {
	// Build a map of new paths to detect conflicts
	pathCount := make(map[string]int)
	for _, r := range renames {
		pathCount[r.NewPath]++
	}

	// Resolve conflicts
	result := make([]Rename, len(renames))
	conflictCount := make(map[string]int)

	for i, r := range renames {
		if pathCount[r.NewPath] > 1 {
			// There's a conflict
			conflictCount[r.NewPath]++
			dir, name, ext := SplitPath(r.NewPath)

			var newName string
			if r.IsSuffix {
				// For suffix change: append old extension to filename
				// e.g., a.jpg -> a.jpg.mp3
				newName = name + r.OldExt
			} else {
				// For other cases: add prefix like [{0}]-
				newName = formatConfictPrefix(conflictCount[r.NewPath]-1) + name
			}
			result[i] = Rename{
				OldPath:  r.OldPath,
				NewPath:  JoinPath(dir, newName, ext),
				OldExt:   r.OldExt,
				IsSuffix: r.IsSuffix,
			}
		} else {
			result[i] = r
		}
	}

	return result
}

// formatConfictPrefix formats the conflict prefix like [{0}]-
func formatConfictPrefix(index int) string {
	return "[" + formatNumber(index, 0) + "]-"
}

// PrintPreview prints the preview of renames
func PrintPreview(renames []Rename) {
	for _, r := range renames {
		oldPath, _ := filepath.Abs(r.OldPath)
		newPath, _ := filepath.Abs(r.NewPath)
		fmt.Println(oldPath)
		fmt.Println("  -> " + newPath)
		fmt.Println()
	}
}
