package photos

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/schollz/progressbar/v3"
	"github.com/zeebo/blake3"
)

// DedupeConfig holds the configuration for the dedupe subcommand
type DedupeConfig struct {
	TargetDir  string
	Simulate   bool
	DeleteMode bool
	Workers    int
}

// Dedupe handles the deduplication of photo files.
func Dedupe(config DedupeConfig) {
	absDir, err := filepath.Abs(config.TargetDir)
	if err != nil {
		fmt.Printf("Error: could not determine absolute path for %s: %v\n", config.TargetDir, err)
		os.Exit(1)
	}

	fmt.Printf("Scanning for duplicates in: %s\n", absDir)

	// Pass 1: Group by size
	sizeGroups := make(map[int64][]string)
	err = filepath.WalkDir(absDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		size := info.Size()
		if size > 0 {
			sizeGroups[size] = append(sizeGroups[size], path)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error scanning directory: %v\n", err)
		os.Exit(1)
	}

	// Filter out unique sizes
	var candidates [][]string
	for _, paths := range sizeGroups {
		if len(paths) > 1 {
			candidates = append(candidates, paths)
		}
	}

	if len(candidates) == 0 {
		fmt.Println("No duplicate candidates found by file size.")
		return
	}

	// Count total candidate files for the progress bar
	var totalFiles int64
	for _, paths := range candidates {
		totalFiles += int64(len(paths))
	}

	fmt.Printf("Found %d candidate groups. Calculating hashes for %d files...\n", len(candidates), totalFiles)
	bar := progressbar.Default(totalFiles)

	// Pass 2: Hashing (concurrently)
	hashGroups := make(map[string][]string)
	var mu sync.Mutex
	var wg sync.WaitGroup

	jobs := make(chan string, 100)
	for i := 0; i < config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				hash, err := hashFile(path)
				if err != nil {
					_ = bar.Add(1)
					continue
				}
				mu.Lock()
				hashGroups[hash] = append(hashGroups[hash], path)
				mu.Unlock()
				_ = bar.Add(1)
			}
		}()
	}

	for _, paths := range candidates {
		for _, path := range paths {
			jobs <- path
		}
	}
	close(jobs)
	wg.Wait()
	fmt.Println()

	// Process actual duplicates
	var duplicatesFound int
	var spaceSaved int64

	for _, paths := range hashGroups {
		if len(paths) <= 1 {
			continue
		}

		duplicatesFound += len(paths) - 1
		winner := paths[0]
		winnerInfo, _ := os.Stat(winner)
		size := winnerInfo.Size()

		for i := 1; i < len(paths); i++ {
			duplicate := paths[i]
			spaceSaved += size

			if config.Simulate {
				action := "Link"
				if config.DeleteMode {
					action = "Delete"
				}
				fmt.Printf("[SIMULATE] %s duplicate: %s (matches %s)\n", action, duplicate, winner)
				continue
			}

			if config.DeleteMode {
				// Pure delete mode
				if err := os.Remove(duplicate); err != nil {
					fmt.Printf("[FAIL] Error deleting duplicate %s: %v\n", duplicate, err)
					continue
				}
				fmt.Printf("[DELETE] %s\n", duplicate)
			} else {
				// Default: Hard link mode
				if err := os.Remove(duplicate); err != nil {
					fmt.Printf("[FAIL] Error removing duplicate %s for linking: %v\n", duplicate, err)
					continue
				}
				if err := os.Link(winner, duplicate); err != nil {
					fmt.Printf("[FAIL] Error creating hard link for %s: %v\n", duplicate, err)
					continue
				}
				fmt.Printf("[LINK] %s -> %s\n", duplicate, winner)
			}
		}
	}

	fmt.Printf("\nSummary:\n")
	fmt.Printf("  Duplicates found: %d\n", duplicatesFound)
	fmt.Printf("  Space to reclaim: %.2f MB\n", float64(spaceSaved)/1024/1024)
	if config.Simulate {
		fmt.Printf("  (Simulation only, no changes made)\n")
	} else if config.DeleteMode {
		fmt.Printf("  Space reclaimed by deleting duplicates.\n")
	} else {
		fmt.Printf("  Space reclaimed by using hard links.\n")
	}
}

// hashFile calculates the BLAKE3 hash of a file.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := blake3.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}
