package photos

import (
	"fmt"
	"path/filepath"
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

// targetPath calculates the destination path for a media file, using the original filename from metadata
// while preserving markers like '-edited' or duplicate suffixes '(1)'.
func (r *Reconciler) targetPath(mediaPath string, metadataTitle string) (string, error) {
	// Get relative directory from inputDir to maintain folder structure
	relDir, err := filepath.Rel(r.inputDir, filepath.Dir(mediaPath))
	if err != nil {
		return "", fmt.Errorf("error calculating relative directory: %w", err)
	}

	// Extract markers from the current filename on disk
	originalBase := filepath.Base(mediaPath)
	originalExt := filepath.Ext(originalBase)
	originalName := originalBase[:len(originalBase)-len(originalExt)]

	var duplicateMarker string
	if idx := len(originalName) - 3; idx > 1 && originalName[idx] == '(' && originalName[len(originalName)-1] == ')' && originalName[idx-1] != ' ' {
		duplicateMarker = originalName[idx:]
		originalName = originalName[:idx]
	}

	isEdited := false
	if len(originalName) > 7 && originalName[len(originalName)-7:] == "-edited" {
		isEdited = true
		originalName = originalName[:len(originalName)-7]
	}

	// Build new filename using the base name from the metadata Title
	titleExt := filepath.Ext(metadataTitle)
	titleBase := metadataTitle[:len(metadataTitle)-len(titleExt)]

	newName := titleBase
	if isEdited {
		newName += "-edited"
	}
	newName += duplicateMarker
	newName += titleExt

	return filepath.Join(r.outputDir, relDir, newName), nil
}

// ReconcileFile applies metadata changes to a media file and restores its original filename.
func (r *Reconciler) ReconcileFile(mediaPath, jsonPath string) error {
	// Plan the reconciliation to determine what changes are needed
	metadata, _, changes, err := r.plan(mediaPath, jsonPath)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return err
	}

	// Determine the destination path (restoring original filename if needed)
	destPath, err := r.targetPath(mediaPath, metadata.Title)
	if err != nil {
		atomic.AddInt32(&r.failed, 1)
		return err
	}

	// Copy the media file to the destination path before applying metadata changes
	if err := helpers.CopyFile(mediaPath, destPath); err != nil {
		atomic.AddInt32(&r.failed, 1)
		return fmt.Errorf("[FAIL] Error copying file from %s to %s: %v", mediaPath, destPath, err)
	}

	// Apply the metadata changes if any are needed
	if len(changes) > 0 {
		if err := runExifTool(destPath, changes); err != nil {
			atomic.AddInt32(&r.failed, 1)
			return fmt.Errorf("[FAIL] Error applying metadata to %s: %v", destPath, err)
		}
	} else {
		atomic.AddInt32(&r.skipped, 1)
		return nil
	}

	atomic.AddInt32(&r.applied, 1)
	return nil
}

// SimulateFile logs the metadata changes and potential renaming for a media file.
func (r *Reconciler) SimulateFile(mediaPath, jsonPath string) error {
	metadata, existing, changes, err := r.plan(mediaPath, jsonPath)
	if err != nil {
		return err
	}

	// Check for renaming
	target, err := r.targetPath(mediaPath, metadata.Title)
	if err == nil && filepath.Base(target) != filepath.Base(mediaPath) {
		fmt.Printf("[SIMULATE] Rename: '%s' -> '%s'\n", filepath.Base(mediaPath), filepath.Base(target))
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
