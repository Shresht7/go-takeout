package photos

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/schollz/progressbar/v3"
)

// Command-line arguments for the reconcile subcommand
type argsReconcile struct {
	inputDir  string
	outputDir string
	simulate  bool
	force     bool
	workers   int
}

// Parse the command-line arguments for the reconcile subcommand and return an argsReconcile struct.
func parseReconcile(arguments []string) argsReconcile {
	var a argsReconcile
	fs := flag.NewFlagSet("reconcile", flag.ExitOnError)
	fs.StringVar(&a.inputDir, "input", "./", "Path to the input directory containing the photos and videos.")
	fs.StringVar(&a.outputDir, "output", "", "Path to the output directory where the reconciled files will be stored.")
	fs.BoolVar(&a.simulate, "simulate", false, "If set, the program will only simulate the reconciliation process without making any changes.")
	fs.BoolVar(&a.force, "force", false, "If set, the program will force the reconciliation process even if there are mismatches.")
	fs.IntVar(&a.workers, "workers", runtime.NumCPU(), "Number of concurrent workers to use for reconciliation.")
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

	// Create a Reconciler instance to keep track of the reconciliation process
	reconciler := Reconciler{
		inputDir:  args.inputDir,
		outputDir: args.outputDir,
		simulate:  args.simulate,
	}

	if args.simulate {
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

		return // Exit after simulation mode, since we don't want to proceed to actual reconciliation
	}

	// EXECUTION MODE: Concurrent worker pool with progress bar
	totalJobs := len(scanner.matchedJsonMap) + len(scanner.albumPaths)
	bar := progressbar.Default(int64(totalJobs))
	reconciler.bar = bar

	jobs := make(chan job, 100) // Buffered channel to hold reconciliation jobs
	var wg sync.WaitGroup

	// Start worker goroutines
	for range args.workers {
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

	// Print errors at the end (useful for execution mode, also shows if simulation analysis failed)
	if len(reconciler.errors) > 0 {
		fmt.Println("\nErrors encountered during reconciliation:")
		for _, e := range reconciler.errors {
			fmt.Println(e)
		}
	}

	fmt.Printf("\nReconciliation complete. Applied: %d, Skipped: %d, Failed: %d\n", reconciler.applied, reconciler.skipped, reconciler.failed)
}
