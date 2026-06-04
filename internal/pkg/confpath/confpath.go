package confpath

import (
	"os"
	"path/filepath"
	"strings"
)

// Resolve picks the config directory (Gin -e local|prod parity via -conf or -e).
// Always returns an absolute path — safe for kratos run which changes working directory.
func Resolve(confDir, env string) string {
	if env != "" {
		// If confDir was provided, join env with it
		if confDir != "" {
			return makeAbsolute(filepath.Join(confDir, env))
		}
		// Default: config/{env} relative to project root
		return makeAbsolute(filepath.Join("config", env))
	}
	if confDir == "" {
		return makeAbsolute("./config")
	}
	return makeAbsolute(confDir)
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
