package migration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	glebarez "github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	corpusDirMode  os.FileMode = 0o700
	corpusFileMode os.FileMode = 0o600
	insertChunk                = 500
)

func withCorpusDB(
	ctx context.Context,
	path string,
	write func(db *gorm.DB) error,
) (err error) {
	if err = os.MkdirAll(filepath.Dir(path), corpusDirMode); err != nil {
		return fmt.Errorf("corpus: create %s: %w", filepath.Dir(path), err)
	}
	db, err := gorm.Open(glebarez.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return fmt.Errorf("corpus: open %s: %w", path, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("corpus: handle %s: %w", path, err)
	}
	defer func() { err = errors.Join(err, sqlDB.Close(), os.Chmod(path, corpusFileMode)) }()
	sqlDB.SetMaxOpenConns(1)
	if err = execAll(db, []string{"PRAGMA synchronous=OFF", "PRAGMA journal_mode=MEMORY"}); err != nil {
		return err
	}
	if err = db.WithContext(ctx).Transaction(write); err != nil {
		return fmt.Errorf("corpus: write %s: %w", path, err)
	}
	return nil
}

func execAll(
	db *gorm.DB,
	statements []string,
) error {
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("corpus: %w", err)
		}
	}
	return nil
}

func insertRows(
	db *gorm.DB,
	table string,
	columns string,
	rows [][]any,
) error {
	width := strings.Count(columns, ",") + 1
	group := "(" + strings.TrimSuffix(strings.Repeat("?,", width), ",") + ")"
	for start := 0; start < len(rows); start += insertChunk {
		chunk := rows[start:min(start+insertChunk, len(rows))]
		statement := "INSERT INTO " + table + " (" + columns + ") VALUES " +
			strings.TrimSuffix(strings.Repeat(group+",", len(chunk)), ",")
		args := make([]any, 0, len(chunk)*width)
		for _, row := range chunk {
			args = append(args, row...)
		}
		if _, err := db.Statement.ConnPool.ExecContext(db.Statement.Context, statement, args...); err != nil {
			return fmt.Errorf("corpus: insert into %s: %w", table, err)
		}
	}
	return nil
}
