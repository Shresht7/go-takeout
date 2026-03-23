package photos

import (
	"os"
	"path/filepath"
	"strings"
)

func match(mediaPath string) (string, bool) {
	dir := filepath.Dir(mediaPath)
	base := filepath.Base(mediaPath)

	// Generate candidate JSON names based on the media file name
	candidates := generateCandidates(base)

	for _, candidate := range candidates {
		// Direct Match: name.ext -> name.ext.supplemental-metadata.json
		directMatch := filepath.Join(dir, candidate+".supplemental-metadata.json")
		if _, err := os.Stat(directMatch); err == nil {
			return directMatch, true
		}

		// TODO: Handle duplicate suffixes like (1), (2), etc.
	}

	return "", false
}

func generateCandidates(baseName string) []string {
	var candidates []string

	// The original base name
	candidates = append(candidates, baseName)

	// Handle -edited suffix
	baseNameWithoutExtension := strings.TrimSuffix(baseName, filepath.Ext(baseName))
	extension := filepath.Ext(baseName)
	if strings.HasSuffix(baseNameWithoutExtension, "-edited") {
		editedLen := len("-edited")
		actualName := baseNameWithoutExtension[:len(baseNameWithoutExtension)-editedLen] + extension
		candidates = append(candidates, actualName)
	}

	return candidates
}
