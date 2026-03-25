package photos

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Shresht7/go-takeout/helpers"
)

type Reconciler struct {
	inputDir  string
	outputDir string
	simulate  bool
	applied   int32
	skipped   int32
	failed    int32
}

// Reconcile a single media file with its corresponding JSON metadata file by applying the necessary metadata changes using exiftool.
func (r *Reconciler) reconcileFile(mediaPath, jsonPath string) error {
	// Read the JSON metadata file into an ImageMetadata struct
	var metadata ImageMetadata
	if err := helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error reading JSON metadata from %s: %v\n", jsonPath, err)
	}

	// Read the existing EXIF tags from the media file
	existing, err := readExistingTags(mediaPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error reading existing EXIF tags from %s: %v\n", mediaPath, err)
	}

	// Build the exiftool arguments for the metadata changes needed to reconcile the media file with the JSON metadata
	changes := buildExifArgs(metadata, existing)
	if len(changes) == 0 {
		fmt.Printf("[SKIP] No metadata changes needed for %s\n", mediaPath)
		atomic.AddInt32(&r.skipped, 1)
		return nil
	}

	// If --simulate is set, print the changes that would be applied without making any changes to the media file
	if r.simulate {
		fmt.Printf("[SIMULATE] Would apply metadata changes to: %s\n", mediaPath)
		for _, change := range changes {
			parts := strings.SplitN(change, "=", 2)
			tag := parts[0][1:] // Remove leading '-' from tag name
			newValue := parts[1]
			oldValue := existing.Get(tag)
			fmt.Printf("  %s: '%s' -> '%s'\n", tag, oldValue, newValue)
		}
		atomic.AddInt32(&r.skipped, 1)
		return nil
	}

	// Determine output path, mirroring the input directory structure if outputDir is specified
	destPath, err := helpers.MirrorPath(r.inputDir, r.outputDir, mediaPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error determining destination path for %s: %v\n", mediaPath, err)
	}

	// Copy the media file to the destination path
	if err := helpers.CopyFile(mediaPath, destPath); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error copying file from %s to %s: %v\n", mediaPath, destPath, err)
	}

	// Apply metadata changes using exiftool
	if err := runExifTool(destPath, changes); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error applying metadata to %s: %v\n", destPath, err)
	}

	fmt.Printf("[INFO] Successfully applied metadata to %s\n", destPath)
	atomic.AddInt32(&r.applied, 1)
	return nil
}

// Copy the album metadata.json file to the destination directory, mirroring the input directory structure if outputDir is specified.
func (r *Reconciler) copyAlbum(albumPath string) error {
	// Determine destination path for the album metadata, mirroring the input directory structure if outputDir is specified
	destAlbumPath, err := helpers.MirrorPath(r.inputDir, r.outputDir, albumPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error determining destination path for album metadata %s: %v\n", albumPath, err)
	}

	// If --simulate is set, print the action that would be taken without making any changes
	if r.simulate {
		fmt.Printf("[SIMULATE] Copy album metadata from %s to %s\n", albumPath, destAlbumPath)
		atomic.AddInt32(&r.skipped, 1)
		return nil
	}

	// Copy the album metadata file to the destination path
	if err := helpers.CopyFile(albumPath, destAlbumPath); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error copying album metadata from %s to %s: %v\n", albumPath, destAlbumPath, err)
	}

	fmt.Printf("[INFO] Successfully copied album metadata to %s\n", destAlbumPath)
	atomic.AddInt32(&r.applied, 1)
	return nil
}

type job struct {
	mediaPath string
	jsonPath  string
	albumPath string
	isAlbum   bool
}

// Worker processes jobs from the jobs channel until it is closed, applying metadata changes or copying album metadata as needed.
func (r *Reconciler) worker(jobs <-chan job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		var err error
		if job.isAlbum {
			err = r.copyAlbum(job.albumPath)
		} else {
			err = r.reconcileFile(job.mediaPath, job.jsonPath)
		}
		if err != nil {
			fmt.Printf("%v\n", err)
		}
	}
}
