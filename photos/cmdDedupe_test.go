package photos

import (
	"path/filepath"
	"testing"
)

func Test_isPhotosFromYearDir(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{filepath.Join("Takeout", "Photos from 2021", "photo.jpg"), true},
		{filepath.Join("Takeout", "Photos from 2021", "subdir", "photo.jpg"), true},
		{filepath.Join("Takeout", "ISDC 2011 - Huntsville", "photo.jpg"), false},
		{filepath.Join("Takeout", "Photos from 2021(1)", "photo.jpg"), false},
		{filepath.Join("Photos from 2021", "photo.jpg"), true},
		{"photo.jpg", false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := isPhotosFromYearDir(tt.path); got != tt.want {
				t.Errorf("isPhotosFromYearDir(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func Test_pickWinner(t *testing.T) {
	t.Run("prefers Photos from Year", func(t *testing.T) {
		paths := []string{
			filepath.Join("Takeout", "ISDC 2021", "photo.jpg"),
			filepath.Join("Takeout", "Photos from 2021", "photo.jpg"),
			filepath.Join("Takeout", "Album", "photo.jpg"),
		}
		winner, dupes := pickWinner(paths)
		wantWinner := filepath.Join("Takeout", "Photos from 2021", "photo.jpg")
		if winner != wantWinner {
			t.Errorf("pickWinner winner = %q, want %q", winner, wantWinner)
		}
		if len(dupes) != 2 {
			t.Errorf("pickWinner expected 2 dupes, got %d", len(dupes))
		}
		for _, d := range dupes {
			if d == wantWinner {
				t.Errorf("winner should not appear in duplicates list")
			}
		}
	})

	t.Run("falls back to first when no Photos from Year", func(t *testing.T) {
		paths := []string{
			filepath.Join("Takeout", "Album A", "photo.jpg"),
			filepath.Join("Takeout", "Album B", "photo.jpg"),
		}
		winner, dupes := pickWinner(paths)
		if winner != paths[0] {
			t.Errorf("pickWinner winner = %q, want %q", winner, paths[0])
		}
		if len(dupes) != 1 || dupes[0] != paths[1] {
			t.Errorf("pickWinner dupes = %v, want [%q]", dupes, paths[1])
		}
	})

	t.Run("single file returns no duplicates", func(t *testing.T) {
		paths := []string{filepath.Join("Photos from 2021", "photo.jpg")}
		winner, dupes := pickWinner(paths)
		if winner != paths[0] {
			t.Errorf("expected winner = %q", paths[0])
		}
		if len(dupes) != 0 {
			t.Errorf("expected no dupes, got %v", dupes)
		}
	})
}
