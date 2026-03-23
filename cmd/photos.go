package cmd

import (
	"flag"
	"fmt"
	"path/filepath"
)

// args struct holds the parsed command-line arguments for the photos subcommand.
type args struct {
	inputDir  string
	outputDir string
}

// Processes the arguments for the photos subcommands and returns an args struct with the parsed values.
func parse(arguments []string) args {
	var a args

	// Parse the command-line arguments for the photos subcommand
	photosCmd := flag.NewFlagSet("photos", flag.ExitOnError)
	photosCmd.StringVar(&a.inputDir, "input", "./", "Path to the Google Takeout Photos directory")
	photosCmd.StringVar(&a.outputDir, "output", "./output", "Path to the output directory for processed photos")
	photosCmd.Parse(arguments)

	// Resolve absolute paths for input and output directories
	inputDir, err := filepath.Abs(a.inputDir)
	if err != nil {
		fmt.Printf("Error resolving input directory: %v\n", err)
		return a
	}
	a.inputDir = inputDir

	outputDir, err := filepath.Abs(a.outputDir)
	if err != nil {
		fmt.Printf("Error resolving output directory: %v\n", err)
		return a
	}
	a.outputDir = outputDir

	return a
}

// RunPhotos is the entry point for the photos subcommand.
// It processes the provided arguments and performs the necessary operations on the photos data.
func RunPhotos(photoArgs []string) {
	args := parse(photoArgs)
	fmt.Printf("Processing photos from %s to %s\n", args.inputDir, args.outputDir)
}
