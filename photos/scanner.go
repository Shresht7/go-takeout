package photos

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
)

type scanner struct {
	counts         map[string]int
	images         int
	videos         int
	gifs           int
	json           int
	albums         int
	mediaFiles     []string
	matchedJsonMap map[string]string
}

func newScanner() *scanner {
	return &scanner{
		counts:         make(map[string]int),
		images:         0,
		videos:         0,
		gifs:           0,
		json:           0,
		albums:         0,
		mediaFiles:     []string{},
		matchedJsonMap: make(map[string]string),
	}
}

func (s *scanner) scan(inputDir string) error {
	return filepath.WalkDir(inputDir, s.scanDir)
}

func (s *scanner) scanDir(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}

	if !d.IsDir() {
		name := d.Name()
		ext := filepath.Ext(name)

		s.counts[ext]++
		isMedia := false
		if isImage(ext) {
			s.images++
			isMedia = true
		} else if isVideo(ext) {
			s.videos++
			isMedia = true
		} else if isGif(ext) {
			s.gifs++
			isMedia = true
		} else if isJson(ext) {
			if filepath.Base(name) == "metadata.json" {
				s.albums++
			} else {
				s.json++
			}
		}

		if isMedia {
			s.mediaFiles = append(s.mediaFiles, path)
			if matchPath := deriveMetadataJsonPath(path); matchPath != "" {
				if _, err := os.Stat(matchPath); err == nil {
					s.matchedJsonMap[path] = matchPath
				}
			}
		}
	}

	return nil
}

// totalMedia returns the total count of media files (images, videos, and GIFs) found during the scan.
func (s *scanner) totalMedia() int {
	return s.images + s.videos + s.gifs
}

// printCounts prints the counts of each file type found during the scan in a readable format.
func (s *scanner) printCounts() {
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "File Type\tCount\n")
	fmt.Fprintf(t, "---------\t-----\n")
	for ext, count := range s.counts {
		fmt.Fprintf(t, "%s\t%d\n", ext[1:], count)
	}
	t.Flush()
}

// printSummary prints a summary of the scanned media files in a tabular format,
// including total counts for albums, images, videos, GIFs, media, and JSON files.
func (s *scanner) printSummary() {
	fmt.Println("Summary:")
	fmt.Println("--------")
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Albums:\t%d\n", s.albums)
	fmt.Fprintf(t, "Images:\t%d\n", s.images)
	fmt.Fprintf(t, "Videos:\t%d\n", s.videos)
	fmt.Fprintf(t, "GIFs:\t%d\n", s.gifs)
	fmt.Fprintf(t, "Total Media:\t%d\n", s.totalMedia())
	fmt.Fprintf(t, "Total JSON:\t%d\n", s.json)
	t.Flush()

	fmt.Println("\nMatches:")
	fmt.Println("--------")
	matchCount := len(s.matchedJsonMap)
	mismatchCount := len(s.mediaFiles) - matchCount
	percentMatch := 0.0
	if len(s.mediaFiles) > 0 {
		percentMatch = (float64(matchCount) / float64(len(s.mediaFiles))) * 100
	}
	fmt.Fprintf(t, "Media Files with JSON Matches:\t%d\n", matchCount)
	fmt.Fprintf(t, "Media Files without JSON Matches:\t%d\n", mismatchCount)
	fmt.Fprintf(t, "Match Percentage:\t%.2f%%\n", percentMatch)
	t.Flush()

	if mismatchCount > 0 {
		fmt.Println("\nFailed to find JSON metadata file for:")
		for _, mediaPath := range s.mediaFiles {
			if _, matched := s.matchedJsonMap[mediaPath]; !matched {
				fmt.Printf("- %s\n", mediaPath)
			}
		}
	} else {
		fmt.Println("\nAll files accounted for!")
	}
}

// ----------------
// HELPER FUNCTIONS
// ----------------

// contains checks if a slice of strings contains a target string, ignoring case.
func contains(haystack []string, needle string) bool {
	for _, item := range haystack {
		if strings.EqualFold(item, needle) {
			return true
		}
	}
	return false
}

// isImage checks if a file extension corresponds to an image format.
func isImage(ext string) bool {
	extensions := []string{".jpg", ".jpeg", ".png", ".heic", ".webp"}
	return contains(extensions, ext)
}

// isVideo checks if a file extension corresponds to a video format.
func isVideo(ext string) bool {
	extensions := []string{".mp4", ".mov", ".avi", ".mkv"}
	return contains(extensions, ext)
}

// isGif checks if a file extension corresponds to a GIF format.
func isGif(ext string) bool {
	extensions := []string{".gif"}
	return contains(extensions, ext)
}

// isJson checks if a file extension corresponds to a JSON format.
func isJson(ext string) bool {
	extensions := []string{".json"}
	return contains(extensions, ext)
}
