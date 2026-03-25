package photos

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// Command-line arguments for the reconcile subcommand
type argsReconcile struct {
	inputDir  string
	outputDir string
	simulate  bool
	force     bool
}

// Parse the command-line arguments for the reconcile subcommand and return an argsReconcile struct.
func parseReconcile(arguments []string) argsReconcile {
	var a argsReconcile
	fs := flag.NewFlagSet("reconcile", flag.ExitOnError)
	fs.StringVar(&a.inputDir, "input", "./", "Path to the input directory containing the photos and videos.")
	fs.StringVar(&a.outputDir, "output", "", "Path to the output directory where the reconciled files will be stored.")
	fs.BoolVar(&a.simulate, "simulate", false, "If set, the program will only simulate the reconciliation process without making any changes.")
	fs.BoolVar(&a.force, "force", false, "If set, the program will force the reconciliation process even if there are mismatches.")
	fs.Parse(arguments)

	if a.outputDir == "" {
		fmt.Println("Error: --output is required")
		os.Exit(1)
	}

	inputDir, _ := filepath.Abs(a.inputDir)
	a.inputDir = inputDir
	if a.outputDir != "" {
		outputDir, _ := filepath.Abs(a.outputDir)
		a.outputDir = outputDir
	}

	return a
}

// The reconcile subcommand is responsible for reconciling media files
// with their corresponding JSON metadata files by applying the metadata to the media files using exiftool.
func Reconcile(arguments []string) {
	args := parseReconcile(arguments)

	// Check if exiftool is available
	if err := exifToolExists(); err != nil {
		fmt.Println("Error: exiftool is not available. Please install exiftool to use the reconcile command.")
		os.Exit(1)
	}

	// Scan the input directory
	scanner := newScanner()
	if err := scanner.Scan(args.inputDir); err != nil {
		fmt.Printf("Error scanning input directory: %v\n", err)
		os.Exit(1)
	}

	// Halt unless we have a perfect match of media files and JSON files, unless --force is specified
	if len(scanner.mediaFiles) != len(scanner.matchedJsonMap) && !args.force {
		fmt.Printf("Error: Found %d media files but only %d matched JSON files. Please ensure that all media files have corresponding JSON metadata files.\n", len(scanner.mediaFiles), len(scanner.matchedJsonMap))
		os.Exit(1)
	}

	var applied, skipped, failed int

	// Reconcile each media file with its corresponding JSON metadata file
	for mediaPath, jsonPath := range scanner.matchedJsonMap {
		if result, err := reconcileFile(mediaPath, jsonPath, args); err != nil {
			fmt.Printf("%v\n", err)
			failed++
			continue
		} else {
			switch result {
			case processed:
				applied++
			case skipped:
				skipped++
			case failed:
				failed++
			}
		}
	}

	// Copy album metadata.json files
	for _, albumPath := range scanner.albumPaths {
		if result, err := copyAlbum(albumPath, args); err != nil {
			fmt.Printf("%v\n", err)
			failed++
			continue
		} else {
			switch result {
			case processed:
				applied++
			case skipped:
				skipped++
			case failed:
				failed++
			}
		}
	}

	fmt.Printf("\nReconciliation complete. Applied: %d, Skipped: %d, Failed: %d\n", applied, skipped, failed)
}
