package photos

import (
	"os"
	"path/filepath"
)

func match(mediaPath string) (string, bool) {
	dir := filepath.Dir(mediaPath)
	base := filepath.Base(mediaPath)

	// Direct Match for name.ext.supplemental-metadata.json
	directMatch := filepath.Join(dir, base+".supplemental-metadata.json")
	if _, err := os.Stat(directMatch); err == nil {
		return directMatch, true
	}

	return "", false
}
