package photos

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Shresht7/go-takeout/helpers"
	"github.com/schollz/progressbar/v3"
)

// VerifyConfig holds the configuration for the verify subcommand.
// OriginalDir is the Google Takeout source directory containing media files and
// their supplemental-metadata JSON files.
// ReconciledDir is the output directory produced by the reconcile command, where
// media files have had metadata applied and may have been renamed.
// When ReconciledDir is empty the command falls back to verifying OriginalDir
// in-place (legacy behaviour).
type VerifyConfig struct {
	OriginalDir   string
	ReconciledDir string
	Workers       int
}

type verifier struct {
	originalDir   string
	reconciledDir string
	bar           *progressbar.ProgressBar
	mu            sync.Mutex
	errors        []string
	checked       int32
}

func (v *verifier) addError(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.errors = append(v.errors, err.Error())
}

// reconciledMediaPath returns the path of the reconciled counterpart for an
// original media file. If a reconciled dir is set it mirrors the relative path
// and applies the same rename logic the reconciler uses (metadata Title).
func (v *verifier) reconciledMediaPath(originalMediaPath, jsonPath string) (string, error) {
	if v.reconciledDir == "" {
		return originalMediaPath, nil
	}

	// Read JSON to get the title for filename restoration
	var metadata ImageMetadata
	if err := helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
		return "", fmt.Errorf("could not read JSON: %v", err)
	}

	r := &Reconciler{inputDir: v.originalDir, outputDir: v.reconciledDir}
	return r.targetPath(originalMediaPath, metadata.Title)
}

func (v *verifier) verifyFile(originalMediaPath, jsonPath string) error {
	// Determine path of the reconciled media file to inspect
	reconciledPath, err := v.reconciledMediaPath(originalMediaPath, jsonPath)
	if err != nil {
		return fmt.Errorf("[FAIL] Could not determine reconciled path for %s: %v", originalMediaPath, err)
	}

	// 1. Read JSON
	var metadata ImageMetadata
	if err := helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
		return fmt.Errorf("[FAIL] Could not read JSON for %s: %v", originalMediaPath, err)
	}

	// 2. Read EXIF from the reconciled file
	existing, err := readExistingTags(reconciledPath)
	if err != nil {
		return fmt.Errorf("[FAIL] Could not read EXIF for %s: %v", reconciledPath, err)
	}

	// 3. Logic verification

	// Date Check
	if metadata.PhotoTakenTime.Timestamp > 0 {
		jsonTime := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC()
		expectedDate := jsonTime.Format("2006:01:02 15:04:05")
		if !isUnsetDate(existing.DateTimeOriginal) && existing.DateTimeOriginal != expectedDate {
			exifTime, parseErr := time.ParseInLocation("2006:01:02 15:04:05", existing.DateTimeOriginal, time.UTC)
			if parseErr != nil || !isValidTimezoneOffset(exifTime.Sub(jsonTime)) {
				return fmt.Errorf("[MISMATCH] Date mismatch for %s: EXIF='%s', JSON='%s'", reconciledPath, existing.DateTimeOriginal, expectedDate)
			}
		}
	}

	// GPS Check
	if !metadata.GeoData.IsZero() {
		// Tolerate small floating point differences
		if abs(existing.GPSLatitude-metadata.GeoData.Latitude) > 0.0001 ||
			abs(existing.GPSLongitude-metadata.GeoData.Longitude) > 0.0001 {
			return fmt.Errorf("[MISMATCH] GPS mismatch for %s: EXIF='%f,%f', JSON='%f,%f'",
				reconciledPath, existing.GPSLatitude, existing.GPSLongitude, metadata.GeoData.Latitude, metadata.GeoData.Longitude)
		}
	}

	// Title/Description Check
	if metadata.Title != "" && sanitizeExifString(metadata.Title) != existing.Title {
		return fmt.Errorf("[MISMATCH] Title mismatch for %s: EXIF='%s', JSON='%s'", reconciledPath, existing.Title, metadata.Title)
	}
	if metadata.Description != "" && sanitizeExifString(metadata.Description) != existing.Description {
		return fmt.Errorf("[MISMATCH] Description mismatch for %s: EXIF='%s', JSON='%s'", reconciledPath, existing.Description, metadata.Description)
	}

	// People Check
	for _, person := range metadata.People {
		found := false
		for _, ePerson := range existing.PersonInImage {
			if strings.EqualFold(person.Name, ePerson) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("[MISMATCH] Person '%s' not found in EXIF tags for %s", person.Name, reconciledPath)
		}
	}

	atomic.AddInt32(&v.checked, 1)
	return nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// isValidTimezoneOffset reports whether d could represent a valid UTC timezone offset.
// EXIF DateTimeOriginal stores local time; JSON photoTakenTime stores UTC. A difference
// of exactly a valid offset (multiple of 15 min, within ±14 h) is not a data mismatch.
func isValidTimezoneOffset(d time.Duration) bool {
	totalSeconds := int64(d.Seconds())
	if totalSeconds%60 != 0 {
		return false
	}
	totalMinutes := totalSeconds / 60
	return totalMinutes%15 == 0 && totalMinutes >= -14*60 && totalMinutes <= 14*60
}

func Verify(config VerifyConfig) {
	// Check if exiftool is available
	if err := exifToolExists(); err != nil {
		fmt.Println("Error: exiftool is not available. Please install exiftool to use the verify command.")
		return
	}

	// Scan the original/source directory for media+JSON pairs
	scanDir := config.OriginalDir
	scanner := newScanner()
	if err := scanner.Scan(scanDir); err != nil {
		fmt.Printf("Error scanning: %v\n", err)
		return
	}

	reconciledDir := config.ReconciledDir
	if reconciledDir != "" {
		absReconciled, err := filepath.Abs(reconciledDir)
		if err != nil {
			fmt.Printf("Error: could not resolve reconciled directory: %v\n", err)
			return
		}
		reconciledDir = absReconciled
	}

	totalJobs := len(scanner.matchedJsonMap)
	if totalJobs == 0 {
		fmt.Println("No media files with matching JSON metadata found.")
		return
	}

	fmt.Printf("Verifying %d files", totalJobs)
	if reconciledDir != "" {
		fmt.Printf(" (original: %s, reconciled: %s)", config.OriginalDir, reconciledDir)
	}
	fmt.Println()

	bar := progressbar.Default(int64(totalJobs))

	v := &verifier{
		originalDir:   scanDir,
		reconciledDir: reconciledDir,
		bar:           bar,
	}

	type verifyJob struct {
		media string
		json  string
	}

	jobs := make(chan verifyJob, 100)
	var wg sync.WaitGroup

	for i := 0; i < config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if err := v.verifyFile(j.media, j.json); err != nil {
					v.addError(err)
				}
				v.bar.Add(1)
			}
		}()
	}

	for m, j := range scanner.matchedJsonMap {
		jobs <- verifyJob{m, j}
	}
	close(jobs)
	wg.Wait()

	fmt.Println()
	if len(v.errors) > 0 {
		fmt.Printf("Found %d issues:\n", len(v.errors))
		for _, e := range v.errors {
			fmt.Println(e)
		}
	} else {
		fmt.Printf("All %d files verified successfully.\n", atomic.LoadInt32(&v.checked))
	}
}
