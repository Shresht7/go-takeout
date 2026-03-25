package photos

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Shresht7/go-takeout/helpers"
	"github.com/schollz/progressbar/v3"
)

type Reconciler struct {
	inputDir  string
	outputDir string
	simulate  bool
	applied   int32
	skipped   int32
	failed    int32
	bar       *progressbar.ProgressBar
	errors    []string
	mu        sync.Mutex
}

// addError safely adds an error to the Reconciler's error list.
func (r *Reconciler) addError(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errors = append(r.errors, err.Error())
}

// plan analyzes a media file and its JSON metadata to determine what EXIF changes are needed.
func (r *Reconciler) plan(mediaPath, jsonPath string) (metadata ImageMetadata, existing ExistingTags, changes []string, err error) {
	// Read the JSON metadata file into an ImageMetadata struct
	if err = helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
		return metadata, existing, nil, fmt.Errorf("[FAIL] Error reading JSON metadata from %s: %v", jsonPath, err)
	}

	// Read the existing EXIF tags from the media file
	existing, err = readExistingTags(mediaPath)
	if err != nil {
		return metadata, existing, nil, fmt.Errorf("[FAIL] Error reading existing EXIF tags from %s: %v", mediaPath, err)
	}

	// Build the exiftool arguments for the metadata changes needed
	changes = buildExifArgs(mediaPath, metadata, existing)
	return metadata, existing, changes, nil
}

// ReconcileFile applies metadata changes to a media file.
func (r *Reconciler) ReconcileFile(mediaPath, jsonPath string) error {
	// Plan the reconciliation to determine what changes are needed
	_, _, changes, err := r.plan(mediaPath, jsonPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return err
	}

	// If no changes are needed, skip the file
	if len(changes) == 0 {
		atomic.AddInt32(&r.skipped, 1)
		return nil
	}

	// Determine the destination path for the reconciled file in the output directory
	destPath, err := helpers.MirrorPath(r.inputDir, r.outputDir, mediaPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error determining destination path for %s: %v", mediaPath, err)
	}

	// Copy the media file to the destination path before applying metadata changes
	if err := helpers.CopyFile(mediaPath, destPath); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error copying file from %s to %s: %v", mediaPath, destPath, err)
	}

	// Apply the metadata changes to the copied file using exiftool
	if err := runExifTool(destPath, changes); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error applying metadata to %s: %v", destPath, err)
	}

	atomic.AddInt32(&r.applied, 1)
	return nil
}

// SimulateFile logs the metadata changes that would be applied to a media file.
func (r *Reconciler) SimulateFile(mediaPath, jsonPath string) error {
	_, existing, changes, err := r.plan(mediaPath, jsonPath)
	if err != nil {
		return err
	}

	if len(changes) == 0 {
		fmt.Printf("[SKIP] No metadata changes needed for %s\n", mediaPath)
		atomic.AddInt32(&r.skipped, 1)
		return nil
	}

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

// ReconcileAlbum copies an album metadata file to the destination directory.
func (r *Reconciler) ReconcileAlbum(albumPath string) error {
	// Determine the destination path for the album metadata file in the output directory
	destAlbumPath, err := helpers.MirrorPath(r.inputDir, r.outputDir, albumPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error determining destination path for album metadata %s: %v", albumPath, err)
	}

	// Copy the album metadata file to the destination path
	if err := helpers.CopyFile(albumPath, destAlbumPath); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error copying album metadata from %s to %s: %v", albumPath, destAlbumPath, err)
	}

	atomic.AddInt32(&r.applied, 1)
	return nil
}

// SimulateAlbum logs the action of copying an album metadata file.
func (r *Reconciler) SimulateAlbum(albumPath string) error {
	destAlbumPath, _ := helpers.MirrorPath(r.inputDir, r.outputDir, albumPath)
	fmt.Printf("[SIMULATE] Copy album metadata from %s to %s\n", albumPath, destAlbumPath)
	atomic.AddInt32(&r.skipped, 1)
	return nil
}

type job struct {
	mediaPath string
	jsonPath  string
	albumPath string
	isAlbum   bool
}

// worker processes jobs from the jobs channel, calling the appropriate Reconcile methods.
func (r *Reconciler) worker(jobs <-chan job, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		var err error
		if j.isAlbum {
			err = r.ReconcileAlbum(j.albumPath)
		} else {
			err = r.ReconcileFile(j.mediaPath, j.jsonPath)
		}
		if err != nil {
			r.addError(err)
		}
		if r.bar != nil {
			r.bar.Add(1)
		}
	}
}
