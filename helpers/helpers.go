package helpers

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Contains checks if a slice of strings contains a target string, ignoring case.
func Contains(haystack []string, needle string) bool {
	for _, item := range haystack {
		if strings.EqualFold(item, needle) {
			return true
		}
	}
	return false
}

// ReadJsonFile reads a JSON file from the specified path and unmarshals it into the provided variable.
func ReadJsonFile(filePath string, v any) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}
	err = json.Unmarshal(data, v)
	if err != nil {
		return fmt.Errorf("error unmarshaling JSON: %w", err)
	}
	return nil
}

// CopyFile copies a file from src to dest.
// It creates the destination file and path if it does not exist, and overwrites it if it does.
// It also preserves the modification time and permissions of the source file on the destination file.
func CopyFile(src, dest string) error {
	// Prevent copying if source and destination are the same
	if src == dest {
		return fmt.Errorf("source and destination paths are the same: %s", src)
	}

	// Open the source file for reading
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("error opening source file: %w", err)
	}
	defer in.Close()

	// Ensure the destination directory exists
	if err := os.MkdirAll(filepath.Dir(dest), os.ModePerm); err != nil {
		return fmt.Errorf("error creating destination directories: %w", err)
	}

	// Create the destination file for writing
	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("error creating destination file: %w", err)
	}
	defer out.Close()

	// Copy the contents from the source file to the destination file
	_, err = io.Copy(out, in)
	if err != nil {
		return fmt.Errorf("error copying file: %w", err)
	}

	// Preserve the modification time from the source file on the destination.
	if stat, serr := os.Stat(src); serr == nil {
		modTime := stat.ModTime()
		// Use the same timestamp for access and modification times.
		if err := os.Chtimes(dest, modTime, modTime); err != nil {
			return fmt.Errorf("error setting destination times: %w", err)
		}
	}

	// Preserve file permissions from the source file on the destination
	if stat, serr := os.Stat(src); serr == nil {
		if err := os.Chmod(dest, stat.Mode()); err != nil {
			return fmt.Errorf("error setting destination permissions: %w", err)
		}
	}

	return nil
}

// MirrorPath takes an input file path and returns the corresponding output file path
// by mirroring the directory structure from the input directory to the output directory
// preserving the subdirectory structure relative to the input root.
// For example, if inputDir is "/input" and outputDir is "/output", then:
// - "/input/photo.jpg" -> "/output/photo.jpg"
// - "/input/album1/photo.jpg" -> "/output/album1/photo.jpg"
func MirrorPath(inputDir, outputDir, filePath string) (string, error) {
	relPath, err := filepath.Rel(inputDir, filePath)
	if err != nil {
		return "", fmt.Errorf("error calculating relative path: %w", err)
	}
	destPath := filepath.Join(outputDir, relPath)
	if err := os.MkdirAll(filepath.Dir(destPath), os.ModePerm); err != nil {
		return "", fmt.Errorf("error creating destination directories: %w", err)
	}
	return destPath, nil
}
