package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// siteRepo implements biz.SiteRepo.
type siteRepo struct {
	db    *gorm.DB
	rdb   *redis.Client
}

// NewSiteRepo creates a new SiteRepo implementation.
func NewSiteRepo(db *gorm.DB, rdb *redis.Client) biz.SiteRepo {
	return &siteRepo{db: db, rdb: rdb}
}

func (r *siteRepo) GetSite(ctx context.Context, name string) (*biz.Site, error) {
	if r.db == nil && r.rdb == nil {
		return &biz.Site{Name: name, URL: ""}, nil
	}

	// Try Redis cache first
	cacheKey := fmt.Sprintf("site:%s", name)
	if r.rdb != nil {
		cached, err := r.rdb.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			site := &biz.Site{}
			if jsonErr := json.Unmarshal([]byte(cached), site); jsonErr == nil {
				return site, nil
			}
		}
	}

	if r.db == nil {
		return &biz.Site{Name: name, URL: ""}, nil
	}

	// Fallback to database
	site := &biz.Site{}
	if dbErr := r.db.WithContext(ctx).Table("sites").Where("name = ?", name).First(site).Error; dbErr != nil {
		return nil, dbErr
	}

	if r.rdb != nil {
		if data, jsonErr := json.Marshal(site); jsonErr == nil {
			r.rdb.Set(ctx, cacheKey, data, 10*time.Minute)
		}
	}

	return site, nil
}

func (r *siteRepo) SaveSite(ctx context.Context, site *biz.Site) error {
	if r.db == nil {
		return nil
	}
	if err := r.db.WithContext(ctx).Table("sites").Save(site).Error; err != nil {
		return err
	}

	if r.rdb != nil {
		cacheKey := fmt.Sprintf("site:%s", site.Name)
		if data, err := json.Marshal(site); err == nil {
			r.rdb.Set(ctx, cacheKey, data, 10*time.Minute)
		}
	}
	return nil
}
