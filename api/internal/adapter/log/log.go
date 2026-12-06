package log

import (
	"fmt"

	"gorm.io/gorm"
)

type Log struct {
	db *gorm.DB
}

func New(
	db *gorm.DB,
) (
	*Log,
	error,
) {
	if err := db.AutoMigrate(
		&logFact{},
		&logFloor{},
		&logCursor{},
		&logDeadLetter{},
	); err != nil {
		return nil, fmt.Errorf("log: migrate: %w", err)
	}
	return &Log{db: db}, nil
}
