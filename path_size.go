package code

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type options struct {
	Recursive bool
	All       bool
}

// size sums regular files without following symbolic links.
func size(path string, opts options) (int64, error) {
	root, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	if root.Mode().IsRegular() {
		return root.Size(), nil
	}
	if !root.IsDir() {
		return 0, fmt.Errorf("%s: expected file or directory", path)
	}
	return directorySize(path, opts)
}

func directorySize(path string, opts options) (int64, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, entry := range entries {
		if !opts.All && strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if entry.IsDir() {
			if opts.Recursive {
				n, err := directorySize(filepath.Join(path, entry.Name()), opts)
				if err != nil {
					return 0, err
				}
				total += n
			}
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return 0, err
		}
		if info.Mode().IsRegular() {
			total += info.Size()
		}
	}
	return total, nil
}

func humanSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%dB", n)
	}
	size := float64(n)
	for _, unit := range []string{"KB", "MB", "GB", "TB", "PB", "EB"} {
		size /= 1024
		if size < 1024 {
			return fmt.Sprintf("%.1f%s", size, unit)
		}
	}
	return fmt.Sprint(n)
}

// GetPathSize returns the formatted size of a file or directory.
func GetPathSize(path string, recursive, human, all bool) (string, error) {
	n, err := size(path, options{Recursive: recursive, All: all})
	if err != nil {
		return "", err
	}
	if human {
		return humanSize(n), nil
	}
	return fmt.Sprintf("%dB", n), nil
}
