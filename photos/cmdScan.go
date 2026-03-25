package photos

import (
	"fmt"
)

// ScanConfig holds the configuration for the scan subcommand
type ScanConfig struct {
	InputDir string
}

// Scan performs the scanning of the directory.
func Scan(config ScanConfig) {
	scanner := newScanner()
	err := scanner.Scan(config.InputDir)
	if err != nil {
		fmt.Printf("Error scanning directory: %v\n", err)
		return
	}

	fmt.Printf("Scan: %s\n\n", config.InputDir)
	scanner.printSummary()
}
