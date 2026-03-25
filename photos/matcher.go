package photos

import (
	"fmt"
	"path/filepath"
)

func deriveMetadataJsonPath(mediaPath string) string {
	dir := filepath.Dir(mediaPath)
	base := filepath.Base(mediaPath)
	ext := filepath.Ext(base)
	name := base[:len(base)-len(ext)]

	// Check for duplicate markers like (1), (2), etc.
	var duplicateMarker string
	if idx := len(name) - 3; idx > 1 && name[idx] == '(' && name[len(name)-1] == ')' && name[idx-1] != ' ' {
		duplicateMarker = name[idx:]
		name = name[:idx]
	}

	// Remove any "-edited" suffix from the name
	if len(name) > 7 && name[len(name)-7:] == "-edited" {
		name = name[:len(name)-7]
	}

	// Construct the expected JSON filename
	jsonName := name + ext + ".supplemental-metadata"

	// Truncate the JSON filename to 51 characters if it exceeds that length
	lenReduction := len(".json")
	if len(jsonName) > 51-lenReduction {
		jsonName = jsonName[:51-lenReduction]
	}
	jsonName += duplicateMarker + ".json" // Add the duplicate marker and .json extension

	// Construct the full path to the expected JSON file
	jsonPath := filepath.Join(dir, jsonName)
	return jsonPath
}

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
