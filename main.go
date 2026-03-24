package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Shresht7/go-takeout/cmd"
)

const version = "v0.1.0"

func main() {
	// Parse the command-line arguments
	args := parse(os.Args)

	// Dispatch to the appropriate subcommand
	switch strings.ToLower(args.subcommand) {
	case "photo", "photos":
		cmd.RunPhotos(os.Args[2:])
	case "help", "--help", "-h":
		showHelp()
	case "version", "--version", "-v":
		showVersion()
	default:
		fmt.Printf("Unknown subcommand: %s\n", args.subcommand)
		os.Exit(1)
	}
}

// args struct holds the parsed command-line arguments for the main go-takeout command.
type args struct {
	subcommand string
	help       bool
	version    bool
}

// parse processes the command-line arguments for the main go-takeout command and returns an args struct with the parsed values.
func parse(arguments []string) args {
	// If no arguments are provided, show the help message and exit
	if len(arguments) < 2 {
		showHelp()
		os.Exit(1)
	}

	var a args // args struct holds the parsed command-line arguments for the main go-takeout command

	// Parse the command-line arguments for the main go-takeout command
	flagSet := flag.NewFlagSet("go-takeout", flag.ExitOnError)
	flagSet.BoolVar(&a.help, "help", false, "Show help message")
	flagSet.BoolVar(&a.version, "version", false, "Show version information")
	flagSet.Parse(arguments)

	// If the help flag is set, display the help message and exit
	if a.help {
		showHelp()
		os.Exit(0)
	}

	// If the version flag is set, display version information and exit
	if a.version {
		showVersion()
		os.Exit(0)
	}

	// The first non-flag argument is treated as the subcommand
	if flagSet.NArg() > 1 {
		a.subcommand = flagSet.Arg(1)
	}

	// If no subcommand is provided, show the help message and exit
	if a.subcommand == "" {
		showHelp()
		os.Exit(1)
	}

	return a
}

// Displays the help message for the go-takeout command-line utility,
func showHelp() {
	fmt.Println("Usage: go-takeout <subcommand> [options]")
	fmt.Println()
	fmt.Println("Subcommands:")
	fmt.Println("  photos   	Process Google Takeout Photos data")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --help   	Show this help message")
	fmt.Println("  --version	Show version information")
}

// Displays the version information for the go-takeout command-line utility.
func showVersion() {
	fmt.Println(version)
}
