package batname

import (
	"fmt"
	"os"
)

func ExecuteRenames(renames []Rename) int {
	errorCount := 0

	for i, r := range renames {
		tmpPath := r.OldPath + ".batname_tmp"
		err := os.Rename(r.OldPath, tmpPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating temp file %s: %v\n", r.OldPath, err)
			errorCount++
			continue
		}
		renames[i].OldPath = tmpPath
	}

	for _, r := range renames {
		finalPath := r.NewPath
		for {
			if _, err := os.Stat(finalPath); os.IsNotExist(err) {
				break
			}
			dir, name, ext := SplitPath(finalPath)
			newName := resolveRuntimeConflict(name)
			finalPath = JoinPath(dir, newName, ext)
		}

		if finalPath != r.NewPath {
			fmt.Printf("Warning: %s already exists, renaming to %s instead\n", r.NewPath, finalPath)
		}

		err := os.Rename(r.OldPath, finalPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error renaming %s: %v\n", r.OldPath, err)
			errorCount++
		}
	}

	return errorCount
}

func resolveRuntimeConflict(name string) string {
	return formatConfictPrefix(getNextConflictIndex(name)) + name
}

var runtimeConflictCounters = make(map[string]int)

func getNextConflictIndex(name string) int {
	runtimeConflictCounters[name]++
	return runtimeConflictCounters[name] - 1
}
