package photos

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
)

type args struct {
	inputDir string
}

func parse(arguments []string) args {
	var a args

	// Parse the command-line arguments for the photos subcommand
	photosCmd := flag.NewFlagSet("photos", flag.ExitOnError)
	photosCmd.StringVar(&a.inputDir, "input", "./", "Path to the Google Takeout Photos directory")
	photosCmd.Parse(arguments)

	// Resolve absolute paths for input directory
	inputDir, err := filepath.Abs(a.inputDir)
	if err != nil {
		fmt.Printf("Error resolving input directory: %v\n", err)
		return a
	}
	a.inputDir = inputDir

	return a
}

func Scan(arguments []string) {
	args := parse(arguments)

	scanner := newScanner()

	if err := filepath.WalkDir(args.inputDir, scanner.scanDir); err != nil {
		fmt.Printf("Error scanning directory: %v\n", err)
	}

	fmt.Printf("File type counts in %s:\n", args.inputDir)
	for ext, count := range scanner.counts {
		fmt.Printf("%s: %d\n", ext, count)
	}

	fmt.Println() // Empty line separator

	// Print summary of results
	scanner.summary()
}

type scanner struct {
	counts map[string]int
	images int
	videos int
	gifs   int
	json   int
	albums int
}

func newScanner() *scanner {
	return &scanner{
		counts: make(map[string]int),
		images: 0,
		videos: 0,
		gifs:   0,
		json:   0,
		albums: 0,
	}
}

func (s *scanner) scanDir(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}

	if !d.IsDir() {
		name := d.Name()
		ext := filepath.Ext(name)

		s.counts[ext]++
		if isImage(ext) {
			s.images++
		} else if isVideo(ext) {
			s.videos++
		} else if isGif(ext) {
			s.gifs++
		} else if isJson(ext) {
			if filepath.Base(name) == "metadata.json" {
				s.albums++
			} else {
				s.json++
			}
		}
	}

	return nil
}

// totalMedia returns the total count of media files (images, videos, and GIFs) found during the scan.
func (s *scanner) totalMedia() int {
	return s.images + s.videos + s.gifs
}

// summary prints a summary of the scanned media files in a tabular format,
// including total counts for albums, images, videos, GIFs, media, and JSON files.
func (s *scanner) summary() {
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Albums:\t%d\n", s.albums)
	fmt.Fprintf(t, "Images:\t%d\n", s.images)
	fmt.Fprintf(t, "Videos:\t%d\n", s.videos)
	fmt.Fprintf(t, "GIFs:\t%d\n", s.gifs)
	fmt.Fprintf(t, "Total Media:\t%d\n", s.totalMedia())
	fmt.Fprintf(t, "Total JSON:\t%d\n", s.json)
	t.Flush()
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
