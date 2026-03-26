package photos

import (
	"path/filepath"
	"testing"
)

func TestTargetPath(t *testing.T) {
	r := &Reconciler{
		inputDir:  "input",
		outputDir: "output",
	}

	tests := []struct {
		name          string
		mediaPath     string
		metadataTitle string
		want          string
	}{
		{
			name:          "simple restoration",
			mediaPath:     filepath.Join("input", "album", "photo.jpg"),
			metadataTitle: "photo.jpg",
			want:          filepath.Join("output", "album", "photo.jpg"),
		},
		{
			name:          "truncated name restoration",
			mediaPath:     filepath.Join("input", "album", "very-long-filename-that-g.jpg"),
			metadataTitle: "very-long-filename-that-google-truncated.jpg",
			want:          filepath.Join("output", "album", "very-long-filename-that-google-truncated.jpg"),
		},
		{
			name:          "edited suffix preservation",
			mediaPath:     filepath.Join("input", "album", "photo-edited.jpg"),
			metadataTitle: "photo.jpg",
			want:          filepath.Join("output", "album", "photo-edited.jpg"),
		},
		{
			name:          "duplicate marker preservation",
			mediaPath:     filepath.Join("input", "album", "photo(1).jpg"),
			metadataTitle: "photo.jpg",
			want:          filepath.Join("output", "album", "photo(1).jpg"),
		},
		{
			name:          "both edited and duplicate preservation",
			mediaPath:     filepath.Join("input", "album", "photo-edited(1).jpg"),
			metadataTitle: "photo.jpg",
			want:          filepath.Join("output", "album", "photo-edited(1).jpg"),
		},
		{
			name:          "truncated name with duplicate marker",
			mediaPath:     filepath.Join("input", "album", "long-filename-truncated(2).jpg"),
			metadataTitle: "long-filename-that-was-truncated.jpg",
			want:          filepath.Join("output", "album", "long-filename-that-was-truncated(2).jpg"),
		},
		{
			name:          "different extension in metadata",
			mediaPath:     filepath.Join("input", "photo.jpg"),
			metadataTitle: "photo.jpeg",
			want:          filepath.Join("output", "photo.jpeg"),
		},
		{
			name:          "metadata title with markers already in it",
			mediaPath:     filepath.Join("input", "photo(1).jpg"),
			metadataTitle: "photo(1).jpg",
			want:          filepath.Join("output", "photo(1)(1).jpg"), // Current logic re-appends markers found on disk
		},
		{
			name:          "multi-digit duplicate marker",
			mediaPath:     filepath.Join("input", "album", "photo(10).jpg"),
			metadataTitle: "photo.jpg",
			want:          filepath.Join("output", "album", "photo(10).jpg"),
		},
		{
			name:          "edited with multi-digit duplicate marker",
			mediaPath:     filepath.Join("input", "album", "photo-edited(12).jpg"),
			metadataTitle: "photo.jpg",
			want:          filepath.Join("output", "album", "photo-edited(12).jpg"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.targetPath(tt.mediaPath, tt.metadataTitle)
			if err != nil {
				t.Fatalf("targetPath() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("targetPath() = %v, want %v", got, tt.want)
			}
		})
	}
}
