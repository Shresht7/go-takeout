package photos

import (
	"flag"
	"fmt"
	"path/filepath"
)

type args struct {
	inputDir string
}

func parse(arguments []string) args {
	var a args

	// Parse the command-line arguments for the photos subcommand
	photosCmd := flag.NewFlagSet("photos", flag.ExitOnError)
	photosCmd.StringVar(&a.inputDir, "input", "./", "Path to the Google Takeout Photos directory")
	photosCmd.Parse(arguments)

	// Resolve absolute paths for input directory
	inputDir, err := filepath.Abs(a.inputDir)
	if err != nil {
		fmt.Printf("Error resolving input directory: %v\n", err)
		return a
	}
	a.inputDir = inputDir

	return a
}

func Scan(arguments []string) {
	args := parse(arguments)

	scanner := newScanner()

	if err := filepath.WalkDir(args.inputDir, scanner.scanDir); err != nil {
		fmt.Printf("Error scanning directory: %v\n", err)
	}

	fmt.Printf("File type counts in %s:\n", args.inputDir)
	for ext, count := range scanner.counts {
		fmt.Printf("%s: %d\n", ext, count)
	}

	fmt.Println() // Empty line separator

	// Print summary of results
	scanner.summary()
}
