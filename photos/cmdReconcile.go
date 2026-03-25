package photos

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Shresht7/go-takeout/helpers"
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

	for mediaPath, jsonPath := range scanner.matchedJsonMap {
		var metadata ImageMetadata
		if err := helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
			fmt.Printf("[FAIL] Error reading JSON metadata from %s: %v\n", jsonPath, err)
			failed++
			continue
		}

		existing, err := readExistingTags(mediaPath)
		if err != nil {
			fmt.Printf("[FAIL] Error reading existing EXIF tags from %s: %v\n", mediaPath, err)
			failed++
			continue
		}

		changes := buildExifArgs(metadata, existing)
		if len(changes) == 0 {
			fmt.Printf("[SKIP] No metadata changes needed for %s\n", mediaPath)
			skipped++
			continue
		}

		if args.simulate {
			fmt.Printf("[SIMULATE] Would apply metadata changes to: %s\n", mediaPath)
			for _, change := range changes {
				parts := strings.SplitN(change, "=", 2)
				tag := parts[0][1:] // Remove leading '-' from tag name
				newValue := parts[1]
				oldValue := existing.Get(tag)
				fmt.Printf("  %s: '%s' -> '%s'\n", tag, oldValue, newValue)
			}
			skipped++
			continue
		}

		// Determine output path, mirroring the input directory structure if outputDir is specified
		destPath, err := helpers.MirrorPath(args.inputDir, args.outputDir, mediaPath)
		if err != nil {
			fmt.Printf("[FAIL] Error determining destination path for %s: %v\n", mediaPath, err)
			failed++
			continue
		}

		// Copy the media file to the destination path
		if err := helpers.CopyFile(mediaPath, destPath); err != nil {
			fmt.Printf("[FAIL] Error copying file from %s to %s: %v\n", mediaPath, destPath, err)
			failed++
			continue
		}

		// Apply metadata changes using exiftool
		if err := runExifTool(destPath, changes); err != nil {
			fmt.Printf("[FAIL] Error applying metadata to %s: %v\n", destPath, err)
			failed++
			continue
		}

		fmt.Printf("[INFO] Successfully applied metadata to %s\n", destPath)
		applied++
	}

	// Copy album metadata.json files
	for _, albumPath := range scanner.albumPaths {
		destAlbumPath, err := helpers.MirrorPath(args.inputDir, args.outputDir, albumPath)
		if err != nil {
			fmt.Printf("[FAIL] Error determining destination path for album metadata %s: %v\n", albumPath, err)
			failed++
			continue
		}
		if args.simulate {
			fmt.Printf("[SIMULATE] Copy album metadata from %s to %s\n", albumPath, destAlbumPath)
			skipped++
			continue
		}
		if err := helpers.CopyFile(albumPath, destAlbumPath); err != nil {
			fmt.Printf("[FAIL] Error copying album metadata from %s to %s: %v\n", albumPath, destAlbumPath, err)
			failed++
			continue
		}
		fmt.Printf("[INFO] Successfully copied album metadata to %s\n", destAlbumPath)
		applied++
	}

	fmt.Printf("\nReconciliation complete. Applied: %d, Skipped: %d, Failed: %d\n", applied, skipped, failed)
}
