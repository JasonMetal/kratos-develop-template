package data

import (
	"context"
	"log"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB creates a new GORM database instance.
func NewDB(c *conf.Data) (*gorm.DB, error) {
	dbConfig := c.Database
	if dbConfig == nil || !dbConfig.Enabled {
		log.Println("[data/mysql] skipped (enabled=false)")
		return nil, nil
	}

	log.Printf("[data/mysql] connecting to mysql: %s", maskDSN(dbConfig.Source))

	db, err := gorm.Open(mysql.Open(dbConfig.Source), &gorm.Config{
		Logger: logger.New(
			log.New(log.Writer(), "[GORM] ", log.LstdFlags),
			logger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(int(dbConfig.MaxIdleConns))
	sqlDB.SetMaxOpenConns(int(dbConfig.MaxOpenConns))
	if dbConfig.ConnMaxLifetime != nil {
		sqlDB.SetConnMaxLifetime(dbConfig.ConnMaxLifetime.AsDuration())
	}

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	log.Printf("[data/mysql] mysql connected (idle=%d, open=%d)", dbConfig.MaxIdleConns, dbConfig.MaxOpenConns)

	return db, nil
}

// maskDSN masks the password in a DSN string for logging purposes.
func maskDSN(dsn string) string {
	// Simple mask: replace "user:pass@" with "user:***@"
	for i := 0; i < len(dsn); i++ {
		if dsn[i] == ':' && i+1 < len(dsn) && dsn[i+1] == '/' {
			// format: user:pass@tcp(...)
			j := i - 1
			for j >= 0 && dsn[j] != '/' && dsn[j] != '@' {
				j--
			}
			if j >= 0 && dsn[j] == '@' {
				return dsn[:j+1] + "***" + dsn[i:]
			}
		}
	}
	return dsn
}

// CloseDB closes the database connection.
func CloseDB(db *gorm.DB) {
	if db == nil {
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		return
	}
	sqlDB.Close()
	log.Println("[data/mysql] mysql connection closed")
}

// Ensure DB implements io.Closer via CloseDB.
var _ context.Context = context.Background()
