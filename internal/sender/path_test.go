package sender

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestValidatePathAcceptsRegularFileInsideRoot(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "Music", "song.mp3")
	writeTestFile(t, file, "not really audio")

	got, err := ValidatePath(root, file)
	if err != nil {
		t.Fatalf("ValidatePath: %v", err)
	}
	want, err := filepath.EvalSymlinks(file)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("resolved path = %q, want %q", got, want)
	}
}

func TestValidatePathRejectsBadPaths(t *testing.T) {
	root := t.TempDir()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	writeTestFile(t, outsideFile, "nope")

	insideDir := filepath.Join(root, "folder")
	if err := os.MkdirAll(insideDir, 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
		want error
	}{
		{"empty", "", ErrNotAbsolute},
		{"relative", filepath.Join("Music", "song.mp3"), ErrNotAbsolute},
		{"outside", outsideFile, ErrOutsideRoot},
		{"traversal", filepath.Join(root, "..", filepath.Base(outsideDir), "secret.txt"), ErrOutsideRoot},
		{"missing", filepath.Join(root, "missing.wav"), ErrNotFound},
		{"directory", insideDir, ErrNotRegular},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ValidatePath(root, tc.path); !errors.Is(err, tc.want) {
				t.Fatalf("ValidatePath(%q) error = %v, want %v", tc.path, err, tc.want)
			}
		})
	}
}

func TestValidatePathHandlesSymlinks(t *testing.T) {
	root := t.TempDir()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	writeTestFile(t, outsideFile, "secret")

	escapeLink := filepath.Join(root, "escape.txt")
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	if _, err := ValidatePath(root, escapeLink); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("symlink outside root: error = %v, want %v", err, ErrOutsideRoot)
	}

	realFile := filepath.Join(root, "real.txt")
	writeTestFile(t, realFile, "ok")
	insideLink := filepath.Join(root, "link.txt")
	if err := os.Symlink(realFile, insideLink); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	got, err := ValidatePath(root, insideLink)
	if err != nil {
		t.Fatalf("symlink inside root: %v", err)
	}
	want, err := filepath.EvalSymlinks(realFile)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("resolved symlink = %q, want %q", got, want)
	}
}

func TestValidatePathSizeLimit(t *testing.T) {
	root := t.TempDir()

	atLimit := filepath.Join(root, "at-limit.bin")
	f, err := os.Create(atLimit)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(MaxFileSize); err != nil {
		f.Close()
		t.Skipf("cannot extend sparse file: %v", err)
	}
	f.Close()
	if _, err := ValidatePath(root, atLimit); err != nil {
		t.Errorf("file at the size limit was rejected: %v", err)
	}

	tooBig := filepath.Join(root, "too-big.bin")
	f, err = os.Create(tooBig)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(MaxFileSize + 1); err != nil {
		f.Close()
		t.Skipf("cannot extend sparse file: %v", err)
	}
	f.Close()
	if _, err := ValidatePath(root, tooBig); !errors.Is(err, ErrTooLarge) {
		t.Errorf("oversized file: error = %v, want %v", err, ErrTooLarge)
	}
}
