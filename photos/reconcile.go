package photos

import (
	"fmt"
	"strings"

	"github.com/Shresht7/go-takeout/helpers"
)

// Constants representing the result of the reconciliation process for a single media file
const (
	processed = 1
	skipped   = 0
	failed    = -1
)

// Reconcile a single media file with its corresponding JSON metadata file by applying the necessary metadata changes using exiftool.
func reconcileFile(mediaPath, jsonPath string, args argsReconcile) (int, error) {
	// Read the JSON metadata file into an ImageMetadata struct
	var metadata ImageMetadata
	if err := helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
		return failed, fmt.Errorf("[FAIL] Error reading JSON metadata from %s: %v\n", jsonPath, err)
	}

	// Read the existing EXIF tags from the media file
	existing, err := readExistingTags(mediaPath)
	if err != nil {
		return failed, fmt.Errorf("[FAIL] Error reading existing EXIF tags from %s: %v\n", mediaPath, err)
	}

	// Build the exiftool arguments for the metadata changes needed to reconcile the media file with the JSON metadata
	changes := buildExifArgs(metadata, existing)
	if len(changes) == 0 {
		fmt.Printf("[SKIP] No metadata changes needed for %s\n", mediaPath)
		return skipped, nil
	}

	// If --simulate is set, print the changes that would be applied without making any changes to the media file
	if args.simulate {
		fmt.Printf("[SIMULATE] Would apply metadata changes to: %s\n", mediaPath)
		for _, change := range changes {
			parts := strings.SplitN(change, "=", 2)
			tag := parts[0][1:] // Remove leading '-' from tag name
			newValue := parts[1]
			oldValue := existing.Get(tag)
			fmt.Printf("  %s: '%s' -> '%s'\n", tag, oldValue, newValue)
		}
		return skipped, nil
	}

	// Determine output path, mirroring the input directory structure if outputDir is specified
	destPath, err := helpers.MirrorPath(args.inputDir, args.outputDir, mediaPath)
	if err != nil {
		return failed, fmt.Errorf("[FAIL] Error determining destination path for %s: %v\n", mediaPath, err)
	}

	// Copy the media file to the destination path
	if err := helpers.CopyFile(mediaPath, destPath); err != nil {
		return failed, fmt.Errorf("[FAIL] Error copying file from %s to %s: %v\n", mediaPath, destPath, err)
	}

	// Apply metadata changes using exiftool
	if err := runExifTool(destPath, changes); err != nil {
		return failed, fmt.Errorf("[FAIL] Error applying metadata to %s: %v\n", destPath, err)
	}

	fmt.Printf("[INFO] Successfully applied metadata to %s\n", destPath)
	return processed, nil
}

// Copy the album metadata.json file to the destination directory, mirroring the input directory structure if outputDir is specified.
func copyAlbum(albumPath string, args argsReconcile) (int, error) {
	// Determine destination path for the album metadata, mirroring the input directory structure if outputDir is specified
	destAlbumPath, err := helpers.MirrorPath(args.inputDir, args.outputDir, albumPath)
	if err != nil {
		return failed, fmt.Errorf("[FAIL] Error determining destination path for album metadata %s: %v\n", albumPath, err)
	}

	// If --simulate is set, print the action that would be taken without making any changes
	if args.simulate {
		fmt.Printf("[SIMULATE] Copy album metadata from %s to %s\n", albumPath, destAlbumPath)
		return skipped, nil
	}

	// Copy the album metadata file to the destination path
	if err := helpers.CopyFile(albumPath, destAlbumPath); err != nil {
		return failed, fmt.Errorf("[FAIL] Error copying album metadata from %s to %s: %v\n", albumPath, destAlbumPath, err)
	}

	fmt.Printf("[INFO] Successfully copied album metadata to %s\n", destAlbumPath)
	return processed, nil
}
