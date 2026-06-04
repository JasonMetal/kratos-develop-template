package biz

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
)

func TestCrawlerUsecase_fetchCrawlAPIs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("code") != "xx" {
			t.Fatalf("expected code=xx, got %q", r.URL.Query().Get("code"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	uc := NewCrawlerUsecase(&conf.App{Crawler: &conf.Crawler{ApiHost: srv.URL}})
	if err := uc.fetchCrawlAPIs(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCrawlerUsecase_RunSavePageData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dir := t.TempDir()
	uc := NewCrawlerUsecase(&conf.App{
		Crawler: &conf.Crawler{OutputDir: dir, ApiHost: srv.URL},
	})
	if err := uc.RunSavePageData(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCrawlerUsecase_RunSavePageDataCron_NoShell(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dir := t.TempDir()
	uc := NewCrawlerUsecase(&conf.App{
		Crawler: &conf.Crawler{OutputDir: dir, ApiHost: srv.URL},
	})
	if err := uc.RunSavePageDataCron(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "outputGetAllTagsData.dat")); err != nil {
		t.Fatalf("expected output file: %v", err)
	}
}
