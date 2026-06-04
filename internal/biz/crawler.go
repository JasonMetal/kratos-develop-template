package biz

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"

	"github.com/robfig/cron/v3"
)

// CrawlerUsecase runs scheduled / on-demand crawler jobs (from gin crawlerLogic).
type CrawlerUsecase struct {
	shellScript string
	outputDir   string
	apiHost     string
}

// NewCrawlerUsecase creates a crawler use case from app config.
func NewCrawlerUsecase(app *conf.App) *CrawlerUsecase {
	uc := &CrawlerUsecase{outputDir: "output"}
	if app == nil || app.Crawler == nil {
		return uc
	}
	if app.Crawler.ShellScript != "" {
		uc.shellScript = app.Crawler.ShellScript
	}
	if app.Crawler.OutputDir != "" {
		uc.outputDir = app.Crawler.OutputDir
	}
	if app.Crawler.ApiHost != "" {
		uc.apiHost = app.Crawler.ApiHost
	}
	return uc
}

// RunSavePageData runs a single GetAllTagsData pass (gin cmd savePageData).
func (uc *CrawlerUsecase) RunSavePageData(ctx context.Context) error {
	_ = os.MkdirAll(uc.outputDir, 0o755)
	summary, err := uc.GetAllTagsData(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("\nRun getAllTagsData..., %s\n%s\n", summary, time.Now().Format(time.RFC3339))
	return nil
}

// GetAllTagsData writes marker file and fetches tags API (gin crawlerLogic.GetAllTagsData).
func (uc *CrawlerUsecase) GetAllTagsData(ctx context.Context) (string, error) {
	content := "complete the task GetAllTagsData at " + time.Now().Format(time.RFC3339)
	if err := uc.writeOutput("GetAllTagsData", content); err != nil {
		return "", err
	}
	if err := uc.fetchAllTagsAPI(ctx); err != nil {
		return "", err
	}
	return content, nil
}

// RunSavePageDataCron runs one pass (default CLI behaviour).
func (uc *CrawlerUsecase) RunSavePageDataCron(ctx context.Context) error {
	_ = os.MkdirAll(uc.outputDir, 0o755)
	_ = uc.writeOutput("GetAllTagsData", "complete GetAllTagsData at "+time.Now().Format(time.RFC3339))
	if err := uc.fetchCrawlAPIs(ctx); err != nil {
		return err
	}
	if err := uc.runShell(ctx); err != nil {
		return err
	}
	_ = uc.writeOutput("GetVodDetail", "complete GetVodDetail at "+time.Now().Format(time.RFC3339))
	fmt.Printf("savePageDataCron finished at %s\n", time.Now().Format(time.RFC3339))
	return nil
}

// RunSavePageDataCronDaemon starts cron scheduler like gin (blocks until ctx cancelled).
func (uc *CrawlerUsecase) RunSavePageDataCronDaemon(ctx context.Context) error {
	c := cron.New(cron.WithSeconds())
	_, _ = c.AddFunc("*/30 * * * * *", func() {
		_ = uc.writeOutput("GetAllTagsData", time.Now().Format(time.RFC3339))
		_ = uc.fetchCrawlAPIs(context.Background())
	})
	_, _ = c.AddFunc("*/3 * * * * *", func() {
		_ = uc.runShell(context.Background())
	})
	c.Start()
	fmt.Println("crawler cron started (Ctrl+C to stop)")
	<-ctx.Done()
	c.Stop()
	return ctx.Err()
}

func (uc *CrawlerUsecase) runShell(ctx context.Context) error {
	if uc.shellScript == "" {
		fmt.Println("crawler: no shell_script configured, skip")
		return nil
	}
	abs, err := filepath.Abs(uc.shellScript)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return fmt.Errorf("shell script not found: %s: %w", abs, err)
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "bash", abs)
	} else {
		cmd = exec.CommandContext(ctx, "/bin/bash", abs)
	}
	out, err := cmd.CombinedOutput()
	fmt.Printf("shell %s output:\n%s\n", abs, string(out))
	if err != nil {
		return fmt.Errorf("shell %s: %w", abs, err)
	}
	return nil
}

func (uc *CrawlerUsecase) writeOutput(name, content string) error {
	path := filepath.Join(uc.outputDir, "output"+name+".dat")
	return os.WriteFile(path, []byte(content+"\n"), 0o644)
}
