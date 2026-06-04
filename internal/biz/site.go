package biz

import (
	"context"
)

// Site 代表一个站点配置
type Site struct {
	Name string
	URL  string
}

// SiteRepo is the interface for site data access.
type SiteRepo interface {
	GetSite(ctx context.Context, name string) (*Site, error)
	SaveSite(ctx context.Context, site *Site) error
}

// SiteUseCase handles business logic for sites.
type SiteUseCase struct {
	repo SiteRepo
}

// NewSiteUseCase creates a new SiteUseCase.
func NewSiteUseCase(repo SiteRepo) *SiteUseCase {
	return &SiteUseCase{repo: repo}
}

// GetSite retrieves a site by name.
func (uc *SiteUseCase) GetSite(ctx context.Context, name string) (*Site, error) {
	return uc.repo.GetSite(ctx, name)
}

// SaveSite saves a site.
func (uc *SiteUseCase) SaveSite(ctx context.Context, site *Site) error {
	return uc.repo.SaveSite(ctx, site)
}
