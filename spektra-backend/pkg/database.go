package pkg

import (
	"fmt"
	"log"
	"spektra-backend/src/config"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDatabase(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
		cfg.Database.Timezone,
	)

	var logLevel logger.LogLevel
	if cfg.App.Debug {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			loc, _ := time.LoadLocation(cfg.Database.Timezone)
			return time.Now().In(loc)
		},
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("✓ Database connected successfully")

	return db
}

// AutoMigrate runs database migrations
func AutoMigrate(db *gorm.DB, models ...interface{}) {
	if len(models) == 0 {
		log.Println("⚠ No models to migrate")
		return
	}

	err := db.AutoMigrate(models...)
	if err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}
	log.Println("✓ Database migrated successfully")
}
