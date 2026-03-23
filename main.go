package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Shresht7/go-takeout/cmd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-takeout <subcommand> [options]")
		os.Exit(1)
	}

	switch strings.ToLower(os.Args[1]) {
	case "photo", "photos":
		cmd.RunPhotos(os.Args[2:])
	default:
		fmt.Printf("Unknown subcommand: %s\n", os.Args[1])
		os.Exit(1)
	}
}
