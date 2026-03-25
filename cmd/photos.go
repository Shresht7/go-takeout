package cmd

import (
	"fmt"

	"github.com/Shresht7/go-takeout/photos"
)

// RunPhotos is the entry point for the "photos" subcommand.
// It parses the subcommand arguments and dispatches to the appropriate function in the photos package.
func RunPhotos(arguments []string) {
	// If no subcommand is provided, default to "scan"
	if len(arguments) == 0 {
		arguments = append(arguments, "scan")
	}

	// Determine the subcommand to execute based on the first argument
	subcommand := arguments[0]

	// Dispatch to the appropriate function in the photos package based on the subcommand
	switch subcommand {
	case "scan":
		photos.Scan(arguments[1:])
	case "json", "expect":
		photos.Expect(arguments[1:])
	case "metadata", "info":
		photos.GetMetadata(arguments[1:])
	case "reconcile", "apply", "process":
		photos.Reconcile(arguments[1:])
	case "dedupe":
		photos.Dedupe(arguments[1:])
	case "help", "--help", "-h":
		showHelp()
	default:
		fmt.Printf("Unknown subcommand: %s\n", subcommand)
		fmt.Println("Use --help for more information")
	}
}

// showHelp displays usage information for the "photos" subcommand and its available subcommands and options.
func showHelp() {
	fmt.Println("Usage: go-takeout photos <subcommand> [options]")
	fmt.Println()
	fmt.Println("Subcommands:")
	fmt.Println("  scan    		Scan the specified directory")
	fmt.Println("  expect  		Show expected JSON metadata filepath for a given media file")
	fmt.Println("  metadata 	Get metadata for a media file")
	fmt.Println("  reconcile  	Reconcile media files with their JSON metadata")
	fmt.Println("  dedupe     	Find and link duplicate files")
	fmt.Println("  fix-timestamps 	Fix timestamps for media files based on their EXIF metadata")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --help, -h    Show this help message")
}
