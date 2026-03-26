package photos

import (
	"path/filepath"
	"testing"
)

func TestSplitDuplicateMarker(t *testing.T) {
	tests := []struct {
		input      string
		wantBase   string
		wantMarker string
	}{
		{"photo", "photo", ""},
		{"photo(1)", "photo", "(1)"},
		{"photo(10)", "photo", "(10)"},
		{"photo(123)", "photo", "(123)"},
		{"photo (1)", "photo (1)", ""},  // space before ( means not a marker
		{"photo-edited(3)", "photo-edited", "(3)"},
		{"(1)", "(1)", ""},              // marker at position 0 with nothing before
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			base, marker := splitDuplicateMarker(tt.input)
			if base != tt.wantBase || marker != tt.wantMarker {
				t.Errorf("splitDuplicateMarker(%q) = (%q, %q), want (%q, %q)", tt.input, base, marker, tt.wantBase, tt.wantMarker)
			}
		})
	}
}

func TestSplitEditedSuffix(t *testing.T) {
	tests := []struct {
		input      string
		wantBase   string
		wantEdited bool
	}{
		{"photo", "photo", false},
		{"photo-edited", "photo", true},
		{"photo-long-name-edited", "photo-long-name", true},
		{"-edited", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			base, edited := splitEditedSuffix(tt.input)
			if base != tt.wantBase || edited != tt.wantEdited {
				t.Errorf("splitEditedSuffix(%q) = (%q, %v), want (%q, %v)", tt.input, base, edited, tt.wantBase, tt.wantEdited)
			}
		})
	}
}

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
		// Multi-digit duplicate markers
		{
			media: "photo(10).jpg",
			json:  "photo.jpg.supplemental-metadata(10).json",
		},
		{
			media: "photo-edited(12).jpg",
			json:  "photo.jpg.supplemental-metadata(12).json",
		},
	}

	for _, tc := range testCases {
		derivedJson := deriveMetadataJsonPath(tc.media)
		if derivedJson != tc.json {
			t.Errorf("expected %s -> %s, got %s", tc.media, tc.json, derivedJson)
		}
	}
}
