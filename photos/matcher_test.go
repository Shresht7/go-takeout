package photos

import (
	"path/filepath"
	"testing"
)

func TestDeriveMetadataJsonPath(t *testing.T) {
	testCases := []struct {
		media string
		json  string
	}{
		{
			media: "photo.jpg",
			json:  "photo.jpg.supplemental-metadata.json",
		},
		{
			media: "photo-edited.jpg",
			json:  "photo.jpg.supplemental-metadata.json",
		},
		{
			media: "photo(1).jpg",
			json:  "photo.jpg.supplemental-metadata(1).json",
		},
		{
			media: "photo(2).jpg",
			json:  "photo.jpg.supplemental-metadata(2).json",
		},
		{
			media: "photo-edited(1).jpg",
			json:  "photo.jpg.supplemental-metadata(1).json",
		},
		{
			media: "photo-long-name-over-limit.jpg",
			json:  "photo-long-name-over-limit.jpg.supplemental-me.json",
		},
		{
			media: "photo-long-name-over-limit-edited.jpg",
			json:  "photo-long-name-over-limit.jpg.supplemental-me.json",
		},
		{
			media: "photo-long-name-over-limit(1).jpg",
			json:  "photo-long-name-over-limit.jpg.supplemental-me(1).json",
		},
		{
			media: "photo-very-long-name-that-exceeds-limit.jpg",
			json:  "photo-very-long-name-that-exceeds-limit.jpg.su.json",
		},
		{
			media: filepath.Join("takeout", "album", "photo.jpg"),
			json:  filepath.Join("takeout", "album", "photo.jpg.supplemental-metadata.json"),
		},
		{
			media: filepath.Join("takeout", "album", "photo-edited.jpg"),
			json:  filepath.Join("takeout", "album", "photo.jpg.supplemental-metadata.json"),
		},
		{
			media: filepath.Join("takeout", "album", "photo-edited(3).jpg"),
			json:  filepath.Join("takeout", "album", "photo.jpg.supplemental-metadata(3).json"),
		},
	}

	for _, tc := range testCases {
		derivedJson := deriveMetadataJsonPath(tc.media)
		if derivedJson != tc.json {
			t.Errorf("expected %s -> %s, got %s", tc.media, tc.json, derivedJson)
		}
	}
}
