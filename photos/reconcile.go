package photos

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type argsReconcile struct {
	inputDir  string
	outputDir string
	simulate  bool
}

func parseReconcile(arguments []string) argsReconcile {
	var a argsReconcile
	fs := flag.NewFlagSet("reconcile", flag.ExitOnError)
	fs.StringVar(&a.inputDir, "input", "./", "Path to the input directory containing the photos and videos.")
	fs.StringVar(&a.outputDir, "output", "", "Path to the output directory where the reconciled files will be stored.")
	fs.BoolVar(&a.simulate, "simulate", false, "If set, the program will only simulate the reconciliation process without making any changes.")
	fs.Parse(arguments)

	if a.outputDir == "" && !a.simulate {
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

func Reconcile(arguments []string) {
	args := parseReconcile(arguments)

	// Check if exiftool is available
	if err := exifToolExists(); err != nil {
		fmt.Println("Error: exiftool is not available. Please install exiftool to use the reconcile command.")
		os.Exit(1)
	}

	// Scan the input directory
	scanner := newScanner()
	if err := scanner.scan(args.inputDir); err != nil {
		fmt.Printf("Error scanning input directory: %v\n", err)
		os.Exit(1)
	}

	// Halt unless we have a perfect match of media files and JSON files
	if len(scanner.mediaFiles) != len(scanner.matchedJsonMap) {
		fmt.Printf("Error: Found %d media files but only %d matched JSON files. Please ensure that all media files have corresponding JSON metadata files.\n", len(scanner.mediaFiles), len(scanner.matchedJsonMap))
		os.Exit(1)
	}

	fmt.Println("SUCCESS!!!")
}
