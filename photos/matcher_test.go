package photos

import "testing"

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
			media: "takeout/album/photo.jpg",
			json:  "takeout/album/photo.jpg.supplemental-metadata.json",
		},
		{
			media: "takeout/album/photo-edited.jpg",
			json:  "takeout/album/photo.jpg.supplemental-metadata.json",
		},
		{
			media: "takeout/album/photo-edited(3).jpg",
			json:  "takeout/album/photo.jpg.supplemental-metadata(3).json",
		},
	}

	for _, tc := range testCases {
		derivedJson := deriveMetadataJsonPath(tc.media)
		if derivedJson != tc.json {
			t.Errorf("expected %s -> %s, got %s", tc.media, tc.json, derivedJson)
		}
	}
}
