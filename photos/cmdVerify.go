package photos

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Shresht7/go-takeout/helpers"
	"github.com/schollz/progressbar/v3"
)

type VerifyConfig struct {
	InputDir string
	Workers  int
}

type verifier struct {
	inputDir string
	bar      *progressbar.ProgressBar
	mu       sync.Mutex
	errors   []string
	checked  int32
}

func (v *verifier) addError(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.errors = append(v.errors, err.Error())
}

func (v *verifier) verifyFile(mediaPath, jsonPath string) error {
	// 1. Read JSON
	var metadata ImageMetadata
	if err := helpers.ReadJsonFile(jsonPath, &metadata); err != nil {
		return fmt.Errorf("[FAIL] Could not read JSON for %s: %v", mediaPath, err)
	}

	// 2. Read EXIF
	existing, err := readExistingTags(mediaPath)
	if err != nil {
		return fmt.Errorf("[FAIL] Could not read EXIF for %s: %v", mediaPath, err)
	}

	// 3. Logic verification
	
	// Date Check
	if metadata.PhotoTakenTime.Timestamp > 0 {
		expectedDate := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC().Format("2006:01:02 15:04:05")
		if existing.DateTimeOriginal != expectedDate && !isUnsetDate(existing.DateTimeOriginal) {
			return fmt.Errorf("[MISMATCH] Date mismatch for %s: EXIF='%s', JSON='%s'", mediaPath, existing.DateTimeOriginal, expectedDate)
		}
	}

	// GPS Check
	if !metadata.GeoData.IsZero() {
		// Tolerate small floating point differences
		if abs(existing.GPSLatitude-metadata.GeoData.Latitude) > 0.0001 || 
		   abs(existing.GPSLongitude-metadata.GeoData.Longitude) > 0.0001 {
			return fmt.Errorf("[MISMATCH] GPS mismatch for %s: EXIF='%f,%f', JSON='%f,%f'", 
				mediaPath, existing.GPSLatitude, existing.GPSLongitude, metadata.GeoData.Latitude, metadata.GeoData.Longitude)
		}
	}

	// Title/Description Check
	if metadata.Title != "" && sanitizeExifString(metadata.Title) != existing.Title {
		return fmt.Errorf("[MISMATCH] Title mismatch for %s: EXIF='%s', JSON='%s'", mediaPath, existing.Title, metadata.Title)
	}
	if metadata.Description != "" && sanitizeExifString(metadata.Description) != existing.Description {
		return fmt.Errorf("[MISMATCH] Description mismatch for %s: EXIF='%s', JSON='%s'", mediaPath, existing.Description, metadata.Description)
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
			return fmt.Errorf("[MISMATCH] Person '%s' not found in EXIF tags for %s", person.Name, mediaPath)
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

func Verify(config VerifyConfig) {
	scanner := newScanner()
	if err := scanner.Scan(config.InputDir); err != nil {
		fmt.Printf("Error scanning: %v\n", err)
		return
	}

	totalJobs := len(scanner.matchedJsonMap)
	bar := progressbar.Default(int64(totalJobs))

	v := &verifier{
		inputDir: config.InputDir,
		bar:      bar,
	}

	type job struct {
		media string
		json  string
	}

	jobs := make(chan job, 100)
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
		jobs <- job{m, j}
	}
	close(jobs)
	wg.Wait()

	if len(v.errors) > 0 {
		fmt.Printf("\nFound %d issues:\n", len(v.errors))
		for _, e := range v.errors {
			fmt.Println(e)
		}
	} else {
		fmt.Println("\nAll files verified successfully.")
	}
}
