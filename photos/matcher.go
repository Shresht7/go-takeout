package photos

import (
	"path/filepath"
	"regexp"
	"strings"
)

// duplicateMarkerRe matches trailing duplicate markers like (1), (2), (10), etc.
var duplicateMarkerRe = regexp.MustCompile(`\(\d+\)$`)

// splitDuplicateMarker splits a filename stem into the base name and any trailing
// duplicate marker (e.g. "(1)", "(10)"). Returns ("photo", "(1)") for "photo(1)".
func splitDuplicateMarker(name string) (base string, marker string) {
	loc := duplicateMarkerRe.FindStringIndex(name)
	if loc == nil || loc[0] == 0 {
		return name, ""
	}
	// Only treat it as a marker if there's no space before the '('
	if name[loc[0]-1] == ' ' {
		return name, ""
	}
	return name[:loc[0]], name[loc[0]:]
}

// splitEditedSuffix removes a trailing "-edited" suffix, returning the base and whether it was present.
func splitEditedSuffix(name string) (base string, edited bool) {
	if strings.HasSuffix(name, "-edited") {
		return name[:len(name)-7], true
	}
	return name, false
}

func deriveMetadataJsonPath(mediaPath string) string {
	dir := filepath.Dir(mediaPath)
	base := filepath.Base(mediaPath)
	ext := filepath.Ext(base)
	name := base[:len(base)-len(ext)]

	// Check for duplicate markers like (1), (2), (10), etc.
	name, duplicateMarker := splitDuplicateMarker(name)

	// Remove any "-edited" suffix from the name
	name, _ = splitEditedSuffix(name)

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
