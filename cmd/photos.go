package cmd

import (
	"fmt"

	"github.com/Shresht7/go-takeout/photos"
)

// RunPhotos is the entry point for the "photos" subcommand.
// It parses the subcommand arguments and dispatches to the appropriate function in the photos package.
func RunPhotos(arguments []string) {
	subcommand := arguments[0]
	if subcommand == "" {
		subcommand = "scan"
	}

	switch subcommand {
	case "scan":
		photos.Scan(arguments[1:])
	case "json", "expect":
		photos.Expect(arguments[1])
	default:
		fmt.Printf("Unknown subcommand: %s\n", subcommand)
		fmt.Println("Use --help for more information")
	}
}
