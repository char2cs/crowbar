package sqlite

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	readPoolConns = 4
	writerConns   = 1
	busyTimeoutMS = 5000
	pragmaJournal = "PRAGMA journal_mode=WAL"
	pragmaBusyFmt = "PRAGMA busy_timeout=%d"
)

func OpenDB(
	path string,
	opts ...Option,
) (
	*gorm.DB,
	error,
) {
	return openWithMaxConns(path, writerConns, opts)
}

func OpenReadPoolDB(
	path string,
	opts ...Option,
) (
	*gorm.DB,
	error,
) {
	return openWithMaxConns(path, readPoolConns, opts)
}

func openWithMaxConns(
	path string,
	maxConns int,
	opts []Option,
) (
	*gorm.DB,
	error,
) {
	if err := OwnerOnly(path); err != nil {
		return nil, err
	}
	dialector, err := Dialector(DSN(path), opts...)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("sqlite: db: %w", err)
	}
	sqlDB.SetMaxOpenConns(maxConns)
	if err := db.Exec(pragmaJournal).Error; err != nil {
		return nil, fmt.Errorf("sqlite: journal_mode: %w", err)
	}
	if err := db.Exec(fmt.Sprintf(pragmaBusyFmt, busyTimeoutMS)).Error; err != nil {
		return nil, fmt.Errorf("sqlite: busy_timeout: %w", err)
	}
	return db, nil
}
