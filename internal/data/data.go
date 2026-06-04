package data

import (
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ProviderSet is the data providers for wire.
var ProviderSet = wire.NewSet(
	NewDB,
	NewRedis,
	NewKafkaProducer,
	NewRabbitMQProducer,
	NewCleanup,
	NewSiteRepo,
	NewKafkaRepo,
	NewRabbitMQRepo,
)

// NewCleanup closes infrastructure connections on shutdown.
func NewCleanup(db *gorm.DB, rdb *redis.Client, kp *KafkaProducer, rp *RabbitMQProducer) func() {
	return func() {
		CloseDB(db)
		CloseRedis(rdb)
		if kp != nil {
			_ = kp.Close()
		}
		if rp != nil {
			_ = rp.Close()
		}
	}
}
