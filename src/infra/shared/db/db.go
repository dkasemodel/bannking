package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const DSN_URL_CONNECTION string = "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s"

// Initialize opens the PostgreSQL connection with the values from config,
// migrates the schema of the domain models and seeds the default data.
func Initialize() (*gorm.DB, error) {
	logging.Info("initializing database...")
	return InitializeWith(postgres.Open(dsn()))
}

// InitializeWith opens the connection through dialector, migrates the schema
// and seeds the default data. Tests pass a dialector backed by a mocked connection.
func InitializeWith(dialector gorm.Dialector) (*gorm.DB, error) {
	logLevel := gormlogger.Error
	if config.DEBUG {
		logLevel = gormlogger.Info // logs every SQL statement
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		// Same settings as gormlogger.Default, but a missing record is not an error:
		// the repositories turn ErrRecordNotFound into a domain result.
		Logger: gormlogger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			gormlogger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
	})
	if err != nil {
		return nil, fmt.Errorf("connecting to database %s:%d: %w", config.DB_HOST, config.DB_PORT, err)
	}

	logging.Info("running database migrations...")
	if err := db.AutoMigrate(&model.Account{}, &model.OperationType{}, &model.Transaction{}); err != nil {
		return nil, fmt.Errorf("migrating database schema: %w", err)
	}

	if err := seedOperationTypes(db); err != nil {
		return nil, fmt.Errorf("seeding operation types: %w", err)
	}

	logging.Info("connected to database %s on %s:%d", config.DB_NAME, config.DB_HOST, config.DB_PORT)
	return db, nil
}

func dsn() string {
	sslMode := "disable"
	if config.DB_SSL {
		sslMode = "require"
	}
	return fmt.Sprintf(DSN_URL_CONNECTION,
		config.DB_HOST,
		config.DB_PORT,
		config.DB_USER,
		config.DB_PASSWORD,
		config.DB_NAME,
		sslMode,
		config.DB_TIME_ZONE,
	)
}
