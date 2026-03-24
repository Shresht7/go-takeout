package photos

import (
	"path/filepath"
)

func deriveMetadataJsonPath(mediaPath string) string {
	dir := filepath.Dir(mediaPath)
	base := filepath.Base(mediaPath)
	ext := filepath.Ext(base)
	name := base[:len(base)-len(ext)]

	// Check for duplicate markers like (1), (2), etc.
	var duplicateMarker string
	if idx := len(name) - 3; idx > 0 && name[idx] == '(' && name[len(name)-1] == ')' {
		duplicateMarker = name[idx:]
		name = name[:idx]
	}

	// Remove any "-edited" suffix from the name
	if len(name) > 7 && name[len(name)-7:] == "-edited" {
		name = name[:len(name)-7]
	}

	// Construct the expected JSON filename
	jsonName := name + ext + ".supplemental-metadata" + duplicateMarker + ".json"
	jsonPath := filepath.Join(dir, jsonName)

	return jsonPath
}
