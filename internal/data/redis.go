package data

import (
	"context"
	"log"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"

	redis "github.com/redis/go-redis/v9"
)

// NewRedis creates a new Redis client.
func NewRedis(c *conf.Data) (*redis.Client, error) {
	rc := c.Redis
	if rc == nil || !rc.Enabled {
		log.Println("[data/redis] skipped (enabled=false)")
		return nil, nil
	}

	log.Printf("[data/redis] connecting to redis: %s (db=%d)", rc.Addr, rc.Db)

	rdb := redis.NewClient(&redis.Options{
		Network:      rc.Network,
		Addr:         rc.Addr,
		Password:     rc.Password,
		DB:           int(rc.Db),
		DialTimeout:  time.Duration(rc.DialTimeoutSeconds) * time.Second,
		ReadTimeout:  time.Duration(rc.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(rc.WriteTimeoutSeconds) * time.Second,
		PoolSize:     int(rc.PoolSize),
		MinIdleConns: int(rc.MinIdleConns),
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(rc.DialTimeoutSeconds)*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Printf("[data/redis] redis connected (pool_size=%d, min_idle=%d)", rc.PoolSize, rc.MinIdleConns)

	return rdb, nil
}

// CloseRedis closes the Redis client.
func CloseRedis(rdb *redis.Client) {
	if rdb == nil {
		return
	}
	rdb.Close()
	log.Println("[data/redis] redis connection closed")
}
