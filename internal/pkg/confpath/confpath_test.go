package confpath

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	// Resolve now returns absolute paths
	// Find project root (where go.mod is)
	projectRoot := findProjectRoot()
	if projectRoot == "" {
		t.Fatal("could not find project root")
	}

	want := filepath.Join(projectRoot, "config", "local")
	if got := Resolve("./config", "local"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	// Absolute path should remain absolute
	got := Resolve("", "")
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute path, got %q", got)
	}

	// Empty inputs should return absolute config path
	wantConfig := filepath.Join(projectRoot, "config")
	if got := Resolve("", ""); got != wantConfig {
		t.Fatalf("got %q want %q", got, wantConfig)
	}
}

func TestResolveEnv(t *testing.T) {
	projectRoot := findProjectRoot()
	if projectRoot == "" {
		t.Fatal("could not find project root")
	}

	// Test env-based resolution
	want := filepath.Join(projectRoot, "config", "prod")
	if got := Resolve("", "prod"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestMakeAbsolute(t *testing.T) {
	// Already absolute paths should be unchanged
	absPath := "D:\\etc\\app"
	if got := makeAbsolute(absPath); got != absPath {
		t.Fatalf("got %q want %s", got, absPath)
	}

	// Relative paths should become absolute
	got := makeAbsolute("./config")
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute path, got %q", got)
	}
	if !strings.HasSuffix(got, "config") {
		t.Fatalf("expected path to end with 'config', got %q", got)
	}
}

func TestFindProjectRoot(t *testing.T) {
	root := findProjectRoot()
	if root == "" {
		t.Fatal("expected to find project root")
	}

	// Verify go.mod exists in returned directory
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("go.mod not found in %s", root)
	}
}
