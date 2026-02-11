package batname

import (
	"fmt"
	"os"
)

// ExecuteRenames executes the rename operations
func ExecuteRenames(renames []Rename) int {
	errorCount := 0

	for _, r := range renames {
		err := os.Rename(r.OldPath, r.NewPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error renaming %s: %v\n", r.OldPath, err)
			errorCount++
		}
	}

	return errorCount
}
