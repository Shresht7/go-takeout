package photos

import (
	"flag"
	"fmt"
	"path/filepath"
)

// Command-line arguments for the scan subcommand
type argsScan struct {
	inputDir string
}

// Parse the command-line arguments for the scan subcommand and return an argsScan struct.
func parseScan(arguments []string) argsScan {
	var args argsScan

	// Parse the command-line arguments for the scan subcommand
	scanCmd := flag.NewFlagSet("scan", flag.ExitOnError)
	scanCmd.StringVar(&args.inputDir, "input", "./", "Path to the Google Takeout Photos directory")
	scanCmd.Parse(arguments)

	// Resolve absolute paths for input directory
	inputDir, err := filepath.Abs(args.inputDir)
	if err != nil {
		fmt.Printf("Error resolving input directory: %v\n", err)
		return args
	}
	args.inputDir = inputDir

	return args
}

// Scan is the main function for the "scan" subcommand.
func Scan(arguments []string) {
	args := parseScan(arguments)

	scanner := newScanner()
	err := scanner.Scan(args.inputDir)
	if err != nil {
		fmt.Printf("Error scanning directory: %v\n", err)
		return
	}

	fmt.Printf("Scan: %s\n\n", args.inputDir)
	scanner.printSummary()
}
