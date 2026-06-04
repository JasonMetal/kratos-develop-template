package biz

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultCrawlerAPIHost = "http://127.0.0.1:8888"

func (uc *CrawlerUsecase) crawlHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // matches curl -k in shell
		},
	}
}

func (uc *CrawlerUsecase) apiHostBase() string {
	host := strings.TrimRight(uc.apiHost, "/")
	if host == "" {
		return defaultCrawlerAPIHost
	}
	return host
}

// fetchAllTagsAPI calls GET /baidu/getAllTags (gin savePageData / GetAllTagsData).
func (uc *CrawlerUsecase) fetchAllTagsAPI(ctx context.Context) error {
	return uc.getCrawlEndpoint(ctx, uc.crawlHTTPClient(), uc.apiHostBase()+"/baidu/getAllTags")
}

// fetchCrawlAPIs calls the same endpoints as scripts/crawler.sh (gin crawler shell).
func (uc *CrawlerUsecase) fetchCrawlAPIs(ctx context.Context) error {
	host := uc.apiHostBase()
	client := uc.crawlHTTPClient()
	for _, path := range []string{"/baidu/getAllTags", "/baidu/getDetail"} {
		if err := uc.getCrawlEndpoint(ctx, client, host+path); err != nil {
			return err
		}
	}
	return nil
}

func (uc *CrawlerUsecase) getCrawlEndpoint(ctx context.Context, client *http.Client, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	q := u.Query()
	q.Set("code", "xx")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("crawler GET %s: %w", u.String(), err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	fmt.Printf("crawler GET %s status=%d body=%q\n", u.String(), resp.StatusCode, string(body))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("crawler GET %s: http %d", u.String(), resp.StatusCode)
	}
	return nil
}
