// Package sender validates sendable files and turns them into WhatsApp media
// messages.
package sender

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// Root is the only directory tree files may be sent from.
	Root = "/data/UserData"

	// MaxFileSize is the conservative size guard applied before uploading.
	MaxFileSize int64 = 100 * 1024 * 1024
)

var (
	ErrNotAbsolute = errors.New("path must be absolute")
	ErrOutsideRoot = errors.New("path is outside /data/UserData")
	ErrNotFound    = errors.New("file not found")
	ErrNotRegular  = errors.New("not a regular file")
	ErrTooLarge    = errors.New("file too large (max 100 MB)")
)

// ValidatePath checks that path resolves (following symlinks) to an existing,
// regular file of acceptable size inside root, and returns the resolved path.
func ValidatePath(root, path string) (string, error) {
	if path == "" || !filepath.IsAbs(path) {
		return "", ErrNotAbsolute
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("invalid root: %w", err)
	}
	clean := filepath.Clean(path)
	// Reject an obviously outside path before touching the filesystem, so a
	// missing file outside the root reports ErrOutsideRoot rather than "not found".
	if !within(filepath.Clean(root), clean) && !within(resolvedRoot, clean) {
		return "", ErrOutsideRoot
	}
	resolved, err := filepath.EvalSymlinks(clean)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("cannot resolve path: %w", err)
	}
	if !within(resolvedRoot, resolved) {
		return "", ErrOutsideRoot
	}
	info, err := os.Stat(resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("cannot stat file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", ErrNotRegular
	}
	if info.Size() > MaxFileSize {
		return "", ErrTooLarge
	}
	return resolved, nil
}

// within reports whether path is root or nested below it.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
