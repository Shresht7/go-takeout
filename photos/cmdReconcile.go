package photos

import (
	"fmt"
	"sync"

	"github.com/schollz/progressbar/v3"
)

// ReconcileConfig holds the configuration for the reconcile subcommand
type ReconcileConfig struct {
	InputDir  string
	OutputDir string
	Simulate  bool
	Force     bool
	Workers   int
}

// Reconcile the media files with their corresponding JSON metadata files by applying the metadata to the media files using exiftool.
func Reconcile(config ReconcileConfig) {
	// Check if exiftool is available
	if err := exifToolExists(); err != nil {
		fmt.Println("Error: exiftool is not available. Please install exiftool to use the reconcile command.")
		return
	}

	// Scan the input directory
	scanner := newScanner()
	if err := scanner.Scan(config.InputDir); err != nil {
		fmt.Printf("Error scanning input directory: %v\n", err)
		return
	}

	// Halt unless we have a perfect match of media files and JSON files, unless --force is specified
	if len(scanner.mediaFiles) != len(scanner.matchedJsonMap) && !config.Force {
		fmt.Printf("Error: Found %d media files but only %d matched JSON files. Please ensure that all media files have corresponding JSON metadata files.\n", len(scanner.mediaFiles), len(scanner.matchedJsonMap))
		return
	}

	// Create a Reconciler instance to keep track of the reconciliation process
	reconciler := Reconciler{
		inputDir:  config.InputDir,
		outputDir: config.OutputDir,
		simulate:  config.Simulate,
	}

	if config.Simulate {
		// SIMULATION MODE: Sequential execution with detailed logging
		for mediaPath, jsonPath := range scanner.matchedJsonMap {
			if err := reconciler.SimulateFile(mediaPath, jsonPath); err != nil {
				reconciler.addError(err)
			}
		}

		for _, albumPath := range scanner.albumPaths {
			if err := reconciler.SimulateAlbum(albumPath); err != nil {
				reconciler.addError(err)
			}
		}
	} else {
		// EXECUTION MODE: Concurrent worker pool with progress bar
		totalJobs := len(scanner.matchedJsonMap) + len(scanner.albumPaths)
		bar := progressbar.Default(int64(totalJobs))
		reconciler.bar = bar

		jobs := make(chan job, 100) // Buffered channel to hold reconciliation jobs
		var wg sync.WaitGroup

		for i := 0; i < config.Workers; i++ {
			wg.Add(1)
			go reconciler.worker(jobs, &wg)
		}

		// Reconcile each media file with its corresponding JSON metadata file
		for mediaPath, jsonPath := range scanner.matchedJsonMap {
			jobs <- job{mediaPath: mediaPath, jsonPath: jsonPath, isAlbum: false}
		}

		// Copy album metadata.json files
		for _, albumPath := range scanner.albumPaths {
			jobs <- job{albumPath: albumPath, isAlbum: true}
		}

		// Close the jobs channel and wait for all workers to finish
		close(jobs)
		wg.Wait()
		fmt.Println() // Print a newline after the progress bar finishes
	}

	// Print errors at the end (useful for execution mode, also shows if simulation analysis failed)
	if len(reconciler.errors) > 0 {
		fmt.Println("\nErrors encountered during reconciliation:")
		for _, e := range reconciler.errors {
			fmt.Println(e)
		}
	}

	fmt.Printf("\nReconciliation complete. Applied: %d, Skipped: %d, Failed: %d\n", reconciler.applied, reconciler.skipped, reconciler.failed)
}
