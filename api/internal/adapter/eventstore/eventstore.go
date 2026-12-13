package eventstore

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/char2cs/asynx/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

const (
	eventStoreConns    = 4
	singleConnection   = 1
	inMemoryPath       = ":memory:"
	eventStoreDSNExtra = "&_pragma=busy_timeout(5000)&_txlock=immediate"
)

func NewEventStore(
	path string,
	opts ...storesqlite.Option,
) (
	store models.Store,
	err error,
) {
	if err = storesqlite.OwnerOnly(path); err != nil {
		return nil, fmt.Errorf("eventstore: %w", err)
	}
	dialector, err := storesqlite.Dialector(eventStoreDSN(path), opts...)
	if err != nil {
		return nil, fmt.Errorf("eventstore: dialector: %w", err)
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("eventstore: open: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("eventstore: db: %w", err)
	}
	sqlDB.SetMaxOpenConns(maxConns(path))
	if err = migrateEventStore(db); err != nil {
		return nil, errors.Join(err, sqlDB.Close())
	}
	return &eventStore{db: sqlDB}, nil
}

func OpenReadOnly(
	path string,
) (
	store models.Store,
	err error,
) {
	db, err := sql.Open(sqlite.DriverName, storesqlite.ReadOnlyDSN(path))
	if err != nil {
		return nil, fmt.Errorf("eventstore: open read-only: %w", err)
	}
	return &eventStore{db: db}, nil
}

func migrateEventStore(
	db *gorm.DB,
) error {
	if err := db.Exec("PRAGMA journal_mode=WAL").Error; err != nil {
		return fmt.Errorf("eventstore: journal_mode: %w", err)
	}
	if err := db.AutoMigrate(&eventEntry{}); err != nil {
		return fmt.Errorf("eventstore: migrate: %w", err)
	}
	for _, ddl := range v1Tables() {
		if err := db.Exec(ddl).Error; err != nil {
			return fmt.Errorf("eventstore: migrate: %w", err)
		}
	}
	return nil
}

func v1Tables() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS receipts (
		command_id TEXT PRIMARY KEY,
		accepted INTEGER NOT NULL,
		aggregate_id TEXT NOT NULL,
		event_id TEXT NOT NULL,
		version INTEGER NOT NULL,
		rejection TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS deliveries (
		seq INTEGER PRIMARY KEY AUTOINCREMENT,
		aggregate_id TEXT NOT NULL,
		version INTEGER NOT NULL,
		UNIQUE(aggregate_id, version)
	)`,
	}
}

func eventStoreDSN(
	path string,
) string {
	return storesqlite.DSN(path) + eventStoreDSNExtra
}

func maxConns(
	path string,
) int {
	if path == inMemoryPath {
		return singleConnection
	}
	return eventStoreConns
}
