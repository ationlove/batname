package batname

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Config holds the command line configuration
type Config struct {
	Expression  string // -e expression for renaming
	Suffix      string // -s new suffix
	Replace     bool   // -x flag set
	ReplaceOld  string // -x old string
	ReplaceNew  string // -x new string
	Yes         bool   // -y skip confirmation
	Recursive   bool   // -r recursive
	StartNum    int    // -b starting number for increment
	Directory   string // target directory
}

// ParseFlags parses command line arguments
func ParseFlags() (*Config, error) {
	config := &Config{}

	flag.StringVar(&config.Expression, "e", "", "Expression for renaming (e.g., \"file-{000}\")")
	flag.StringVar(&config.Suffix, "s", "", "New suffix/extension for files")
	flag.BoolVar(&config.Yes, "y", false, "Skip confirmation")
	flag.BoolVar(&config.Recursive, "r", false, "Process directories recursively")
	flag.IntVar(&config.StartNum, "b", 0, "Starting number for increment (default: 0)")

	// Custom flag for -x which takes two arguments
	var replaceOld, replaceNew string
	flag.StringVar(&replaceOld, "x_old", "", "String to replace (internal)")
	flag.StringVar(&replaceNew, "x_new", "", "Replacement string (internal)")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: batname [options] <directory>\n\n")
		fmt.Fprintf(os.Stderr, "A CLI tool for batch renaming files.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -e <expr>    Expression for renaming (e.g., \"file-{000}\")\n")
		fmt.Fprintf(os.Stderr, "  -s <suffix>  Change file extension\n")
		fmt.Fprintf(os.Stderr, "  -x <old> <new>  Replace string in filename\n")
		fmt.Fprintf(os.Stderr, "  -b <num>     Starting number for increment (default: 0)\n")
		fmt.Fprintf(os.Stderr, "  -y           Skip confirmation\n")
		fmt.Fprintf(os.Stderr, "  -r           Process directories recursively\n")
		fmt.Fprintf(os.Stderr, "\nExpression patterns:\n")
		fmt.Fprintf(os.Stderr, "  {0}          Incrementing number (0, 1, 2, ...)\n")
		fmt.Fprintf(os.Stderr, "  {000}        Zero-padded number (000, 001, 002, ...)\n")
		fmt.Fprintf(os.Stderr, "  {yyyy}       Year (2026)\n")
		fmt.Fprintf(os.Stderr, "  {MM}         Month (01-12)\n")
		fmt.Fprintf(os.Stderr, "  {dd}         Day (01-31)\n")
		fmt.Fprintf(os.Stderr, "  {HH}         Hour 24h (00-23)\n")
		fmt.Fprintf(os.Stderr, "  {hh}         Hour 12h (01-12)\n")
		fmt.Fprintf(os.Stderr, "  {mm}         Minute (00-59)\n")
		fmt.Fprintf(os.Stderr, "  {ss}         Second (00-59)\n")
		fmt.Fprintf(os.Stderr, "  {date}       Date (2026-01-15)\n")
		fmt.Fprintf(os.Stderr, "  {time}       Time (143000)\n")
		fmt.Fprintf(os.Stderr, "  {datetime}   Date and time (2026-01-15 143000)\n")
		fmt.Fprintf(os.Stderr, "  {ticks}      Unix timestamp in milliseconds\n")
		fmt.Fprintf(os.Stderr, "\nNote: Filenames cannot contain these characters: \\ / : * ? \" < > |\n")
	}

	// Parse arguments manually to handle -x with two arguments
	args := os.Args[1:]
	var flagArgs []string
	var dirArgs []string
	i := 0

	for i < len(args) {
		arg := args[i]
		if arg == "-x" {
			if i+2 >= len(args) {
				return nil, fmt.Errorf("-x requires two arguments: old string and new string")
			}
			config.Replace = true
			config.ReplaceOld = args[i+1]
			config.ReplaceNew = args[i+2]
			i += 3
			continue
		}
		if strings.HasPrefix(arg, "-") {
			flagArgs = append(flagArgs, arg)
			// Check if this flag needs a value
			if arg == "-e" || arg == "-s" || arg == "-b" {
				if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
					flagArgs = append(flagArgs, args[i+1])
					i++
				}
			}
		} else {
			dirArgs = append(dirArgs, arg)
		}
		i++
	}

	// Parse standard flags
	if err := flag.CommandLine.Parse(flagArgs); err != nil {
		return nil, err
	}

	// Get directory
	if len(dirArgs) > 0 {
		config.Directory = dirArgs[len(dirArgs)-1]
	} else {
		// Default to current directory
		config.Directory = "."
	}

	// Set default expression if none specified
	if config.Expression == "" && config.Suffix == "" && !config.Replace {
		config.Expression = "{0}"
	}

	return config, nil
}
