package confpath

import (
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	want := filepath.Join("config", "local")
	if got := Resolve("./config", "local"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := Resolve("/etc/app", ""); got != "/etc/app" {
		t.Fatalf("got %q", got)
	}
}
