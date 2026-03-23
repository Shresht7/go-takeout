package cmd

import (
	"flag"
	"fmt"
	"path/filepath"

	"github.com/Shresht7/go-takeout/photos"
)

// args struct holds the parsed command-line arguments for the photos subcommand.
type args struct {
	subcommand string
	inputDir   string
	outputDir  string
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

	a.subcommand = photosCmd.Arg(0)
	if a.subcommand == "" {
		a.subcommand = "scan"
	}

	return a
}

// RunPhotos is the entry point for the photos subcommand.
// It processes the provided arguments and performs the necessary operations on the photos data.
func RunPhotos(photoArgs []string) {
	args := parse(photoArgs)

	switch args.subcommand {
	case "scan":
		photos.Scan(args.inputDir)
	default:
		fmt.Printf("Unknown subcommand: %s\n", args.subcommand)
		fmt.Println("Use --help for more information")
	}
}
