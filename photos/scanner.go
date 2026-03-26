package photos

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/Shresht7/go-takeout/helpers"
)

// Scanner is responsible for scanning a directory for media files and their corresponding JSON metadata files.
// It keeps track of counts of different file types, media files found, and matches between media files and JSON metadata files.
type Scanner struct {
	counts         map[string]int
	images         int
	videos         int
	gifs           int
	json           int
	albums         int
	mediaFiles     []string
	matchedJsonMap map[string]string
	albumPaths     []string
}

// newScanner creates and returns a new instance of Scanner with initialized fields.
func newScanner() *Scanner {
	return &Scanner{
		counts:         make(map[string]int),
		images:         0,
		videos:         0,
		gifs:           0,
		json:           0,
		albums:         0,
		mediaFiles:     []string{},
		matchedJsonMap: make(map[string]string),
		albumPaths:     []string{},
	}
}

// Scan walks through the specified input directory and its subdirectories, counting media files and JSON files,
// and identifying matches between media files and their corresponding JSON metadata files.
func (s *Scanner) Scan(inputDir string) error {
	return filepath.WalkDir(inputDir, s.scanDir)
}

// scanDir is a helper function used by Scan to process each file and directory encountered during the walk.
func (s *Scanner) scanDir(path string, d fs.DirEntry, err error) error {
	// Propagate any errors encountered while walking the directory
	if err != nil {
		return err
	}

	if !d.IsDir() {
		name := d.Name()
		ext := filepath.Ext(name)

		// Take count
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
				s.albumPaths = append(s.albumPaths, path)
			} else {
				s.json++
			}
		}

		// If it's a media file, add it to the list of media files and check for a matching JSON metadata file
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
func (s *Scanner) totalMedia() int {
	return s.images + s.videos + s.gifs
}

// printSummary prints a summary of the scanned media files in a tabular format,
// including total counts for albums, images, videos, GIFs, media, and JSON files.
func (s *Scanner) printSummary() {
	// default formatting writer for tabular sections
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "File Type\tCount\n")
	fmt.Fprintf(t, "---------\t-----\n")
	for ext, count := range s.counts {
		display := ext
		if len(display) == 0 {
			display = "(none)"
		} else if display[0] == '.' {
			display = display[1:]
		}
		fmt.Fprintf(t, "%s\t%d\n", display, count)
	}
	t.Flush()

	fmt.Println("\nSummary:")
	fmt.Println("--------")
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

// isImage checks if a file extension corresponds to an image format.
func isImage(ext string) bool {
	extensions := []string{".jpg", ".jpeg", ".png", ".heic", ".webp", ".tif", ".tiff", ".dng", ".raw", ".bmp", ".svg"}
	return helpers.Contains(extensions, ext)
}

// isVideo checks if a file extension corresponds to a video format.
func isVideo(ext string) bool {
	extensions := []string{".mp4", ".mov", ".avi", ".mkv", ".3gp", ".m4v", ".mpg", ".mpeg", ".wmv", ".flv", ".ts"}
	return helpers.Contains(extensions, ext)
}

// isGif checks if a file extension corresponds to a GIF format.
func isGif(ext string) bool {
	extensions := []string{".gif"}
	return helpers.Contains(extensions, ext)
}

// isJson checks if a file extension corresponds to a JSON format.
func isJson(ext string) bool {
	extensions := []string{".json"}
	return helpers.Contains(extensions, ext)
}
