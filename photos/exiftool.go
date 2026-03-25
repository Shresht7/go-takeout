package photos

import (
	"fmt"
	"os/exec"
)

// Verifies that exiftool is installed and available in the system's PATH.
func checkExifToolExists() error {
	_, err := exec.LookPath("exiftool")
	if err != nil {
		return fmt.Errorf("exiftool not found in PATH: %w", err)
	}
	return nil
}
