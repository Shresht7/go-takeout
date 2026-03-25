package photos

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// FixFileTimeStamps updates the file system modification time to match the EXIF DateTimeOriginal tag.
func FixFileTimeStamps(arguments []string) {
	fs := flag.NewFlagSet("fix-times", flag.ExitOnError)
	input := fs.String("input", "", "Path to the media file or directory")
	fs.Parse(arguments)

	if *input == "" {
		fmt.Println("Error: --input is required")
		os.Exit(1)
	}

	target := *input
	stat, err := os.Stat(target)
	if os.IsNotExist(err) {
		fmt.Printf("File/Directory does not exist: %s\n", target)
		return
	}

	if stat.IsDir() {
		err := filepath.WalkDir(target, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && (isImage(filepath.Ext(path)) || isVideo(filepath.Ext(path))) {
				fixFileTimestamps(path)
			}
			return nil
		})
		if err != nil {
			fmt.Printf("Error walking directory: %v\n", err)
		}
	} else {
		fixFileTimestamps(target)
	}
}

func fixFileTimestamps(path string) {
	// exiftool -FileModifyDate<DateTimeOriginal <file>
	// Use -api QuickTimeUTC for videos to handle timezone correctly
	args := []string{"-overwrite_original", "-FileModifyDate<DateTimeOriginal"}
	if isVideo(filepath.Ext(path)) {
		args = append(args, "-api", "QuickTimeUTC")
	}
	args = append(args, path)

	cmd := exec.Command("exiftool", args...)
	if _, err := cmd.CombinedOutput(); err != nil {
		fmt.Printf("[FAIL] Could not fix time for %s: %v\n", path, err)
	} else {
		fmt.Printf("[INFO] Fixed time for %s\n", path)
	}
}
