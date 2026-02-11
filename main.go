package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"batname/pkg/batname"
)

func main() {
	config, err := batname.ParseFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Collect files to rename
	files, err := batname.CollectFiles(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error collecting files: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Println("No files to rename.")
		return
	}

	// Generate new names
	renames, err := batname.GenerateRenames(files, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating renames: %v\n", err)
		os.Exit(1)
	}

	// Handle conflicts
	renames = batname.ResolveConflicts(renames)

	// Preview
	batname.PrintPreview(renames)

	// Confirm and execute
	if !config.Yes {
		fmt.Print("\nProceed with rename? [y/N]: ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))
		if response != "y" && response != "yes" {
			fmt.Println("Cancelled.")
			return
		}
	}

	// Execute renames
	errCount := batname.ExecuteRenames(renames)
	if errCount > 0 {
		fmt.Fprintf(os.Stderr, "\n%d errors occurred during renaming.\n", errCount)
		os.Exit(1)
	}

	fmt.Println("\nDone!")
}
