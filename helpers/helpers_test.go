package helpers

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestContains(t *testing.T) {
	cases := []struct {
		hay    []string
		needle string
		want   bool
	}{
		{[]string{"a", "B"}, "b", true},
		{[]string{"x"}, "y", false},
	}
	for _, c := range cases {
		if got := Contains(c.hay, c.needle); got != c.want {
			t.Fatalf("Contains(%v,%q)=%v want=%v", c.hay, c.needle, got, c.want)
		}
	}
}

func TestReadJsonFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "data.json")
	if err := os.WriteFile(f, []byte(`{"name":"alice"}`), 0644); err != nil {
		t.Fatal(err)
	}

	var out map[string]string
	if err := ReadJsonFile(f, &out); err != nil {
		t.Fatal(err)
	}
	if out["name"] != "alice" {
		t.Fatalf("unexpected name: %v", out)
	}
}

func TestMirrorPath(t *testing.T) {
	in := t.TempDir()
	out := t.TempDir()
	file := filepath.Join(in, "album", "photo.jpg")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	dest, err := MirrorPath(in, out, file)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(out, "album", "photo.jpg")
	if dest != want {
		t.Fatalf("want %s got %s", want, dest)
	}
	if _, err := os.Stat(filepath.Dir(dest)); err != nil {
		t.Fatal(err)
	}
}

func TestCopyFile(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src.txt")
	content := []byte("hello")
	srcMode := os.FileMode(0640)
	if err := os.WriteFile(src, content, srcMode); err != nil {
		t.Fatal(err)
	}

	// set a deterministic mtime
	mtime := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(src, mtime, mtime); err != nil {
		t.Fatal(err)
	}

	destDir := filepath.Join(tmp, "out", "sub")
	dest := filepath.Join(destDir, "src.txt")
	if err := CopyFile(src, dest); err != nil {
		t.Fatal(err)
	}

	// content
	b, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(content) {
		t.Fatalf("content mismatch: %s", string(b))
	}

	// mtime check
	st, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !st.ModTime().Equal(mtime) {
		t.Fatalf("mtime mismatch: want %v got %v", mtime, st.ModTime())
	}

	// permissions: skip strict check on Windows
	if runtime.GOOS != "windows" {
		if st.Mode().Perm() != srcMode {
			t.Fatalf("perms mismatch: want %v got %v", srcMode, st.Mode().Perm())
		}
	}

	// src == dest should error
	if err := CopyFile(src, src); err == nil {
		t.Fatalf("expected error when src==dest")
	}
}
