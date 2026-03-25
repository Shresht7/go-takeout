package photos

import "fmt"

// The expect subcommand is a utility to show the expected JSON metadata filepath for a given media file.
func Expect(arguments []string) {
	if len(arguments) == 0 {
		fmt.Println("Please provide a media file path as an argument.")
		return
	}
	mediaPath := arguments[0]
	expectedJsonPath := deriveMetadataJsonPath(mediaPath)
	if expectedJsonPath == "" {
		fmt.Println("Could not derive expected JSON path for media file:", mediaPath)
		return
	}
	fmt.Printf("%s -> %s\n", mediaPath, expectedJsonPath)
}
