package confpath

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Resolve picks the config directory (Gin -e local|prod parity via -conf or -e).
// Always returns an absolute path — safe for kratos run which changes working directory.
func Resolve(confDir, env string) string {
	// Normalize legacy "config" → "configs"
	if confDir != "" {
		confDir = normalizeConfigDirName(confDir)
	}

	if env != "" {
		// If confDir was provided, join env with it
		if confDir != "" {
			return makeAbsolute(filepath.Join(confDir, env))
		}
		// Default: configs/{env} relative to project root
		return makeAbsolute(filepath.Join("configs", env))
	}
	if confDir == "" {
		return makeAbsolute("./configs")
	}
	return makeAbsolute(confDir)
}

// normalizeConfigDirName replaces legacy "config" with "configs".
func normalizeConfigDirName(dir string) string {
	base := filepath.Base(dir)
	if strings.EqualFold(base, "config") {
		return filepath.Join(filepath.Dir(dir), "configs")
	}
	return dir
}

// makeAbsolute converts a relative path to absolute by finding the project root (go.mod).
func makeAbsolute(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	// Try cwd first
	if _, err := os.Stat(path); err == nil {
		abs, err := filepath.Abs(path)
		if err == nil {
			return abs
		}
	}
	// Fallback: find project root by searching for go.mod
	root := findProjectRoot()
	if root != "" {
		candidate := filepath.Join(root, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	// Try from the source file location (this package is in internal/pkg/confpath)
	srcRoot := findProjectRootFromSource()
	if srcRoot != "" {
		candidate := filepath.Join(srcRoot, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	// Last resort: just make it absolute from cwd
	abs, _ := filepath.Abs(path)
	return abs
}

// findProjectRoot searches upward for go.mod (project root).
func findProjectRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return searchUpForGoMod(dir)
}

// searchUpForGoMod walks up the directory tree looking for go.mod.
func searchUpForGoMod(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir || strings.HasSuffix(dir, string(filepath.Separator)) {
			break
		}
		dir = parent
	}
	return ""
}

// findProjectRootFromSource uses the location of this source file to find project root.
// This works even when the working directory is completely different.
func findProjectRootFromSource() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	// This file is at internal/pkg/confpath/confpath.go
	// Go up 4 levels to project root
	dir := filepath.Dir(filename) // internal/pkg/confpath
	dir = filepath.Dir(dir)       // internal/pkg
	dir = filepath.Dir(dir)       // internal
	dir = filepath.Dir(dir)       // project root
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return dir
	}
	return ""
}
