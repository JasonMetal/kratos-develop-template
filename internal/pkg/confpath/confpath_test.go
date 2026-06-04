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

	want := filepath.Join(projectRoot, "configs", "local")
	if got := Resolve("./configs", "local"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	// Absolute path should remain absolute
	got := Resolve("", "")
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute path, got %q", got)
	}

	// Empty inputs should return absolute configs path
	wantConfigs := filepath.Join(projectRoot, "configs")
	if got := Resolve("", ""); got != wantConfigs {
		t.Fatalf("got %q want %q", got, wantConfigs)
	}
}

func TestResolveEnv(t *testing.T) {
	projectRoot := findProjectRoot()
	if projectRoot == "" {
		t.Fatal("could not find project root")
	}

	// Test env-based resolution
	want := filepath.Join(projectRoot, "configs", "prod")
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
	got := makeAbsolute("./configs")
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute path, got %q", got)
	}
	if !strings.HasSuffix(got, "configs") {
		t.Fatalf("expected path to end with 'configs', got %q", got)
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
