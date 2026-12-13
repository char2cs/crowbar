package migration

import (
	"context"
	"errors"
	"fmt"
	"strings"

	gormdb "gorm.io/gorm"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	attachSource = "ATTACH DATABASE ? AS src"
	detachSource = "DETACH DATABASE src"
)

var ErrRowsMissing = errors.New("migration: rows of a split source are missing from their target")

func copyTable(
	ctx context.Context,
	h home.Home,
	c splitCopy,
) (
	rows int64,
	err error,
) {
	db, err := storesqlite.OpenDB(targetPath(h, c.target))
	if err != nil {
		return 0, fmt.Errorf("%s: open %s: %w", splitScope, c.target, err)
	}
	defer func() { err = errors.Join(err, closeGorm(db, c.target)) }()
	attach := db.WithContext(ctx).Exec(attachSource, storesqlite.ReadOnlyDSN(sourcePath(h, c.source)))
	if attach.Error != nil {
		return 0, fmt.Errorf("%s: attach %s: %w", splitScope, c.source, attach.Error)
	}
	defer func() { err = errors.Join(err, db.Exec(detachSource).Error) }()
	err = db.WithContext(ctx).Transaction(func(tx *gormdb.DB) error {
		rows, err = moveRows(tx, c)
		return err
	})
	return rows, err
}

func moveRows(
	tx *gormdb.DB,
	c splitCopy,
) (
	rows int64,
	err error,
) {
	owned, err := ownedByTarget(tx, c.table)
	if err != nil || owned {
		return 0, err
	}
	if err := carrySchema(tx, c.table); err != nil {
		return 0, err
	}
	cols, err := sharedColumns(tx, c.table)
	if err != nil {
		return 0, err
	}
	list := columnList(cols)
	table := quoted(c.table)
	insert := "INSERT OR IGNORE INTO main." + table + " (" + list + ") SELECT " + list + " FROM src." + table
	if err := tx.Exec(insert).Error; err != nil {
		return 0, fmt.Errorf("%s: copy %s: %w", splitScope, c.key(), err)
	}
	if err := requireAllPresent(tx, table, list); err != nil {
		return 0, fmt.Errorf("%s: %s: %w", splitScope, c.key(), err)
	}
	if err := tx.Raw("SELECT COUNT(*) FROM src." + table).Scan(&rows).Error; err != nil {
		return 0, fmt.Errorf("%s: count %s: %w", splitScope, c.key(), err)
	}
	return rows, nil
}

func requireAllPresent(
	tx *gormdb.DB,
	table string,
	list string,
) (
	err error,
) {
	var missing int64
	query := "SELECT COUNT(*) FROM (SELECT " + list + " FROM src." + table + " EXCEPT SELECT " + list + " FROM main." + table + ")"
	if err := tx.Raw(query).Scan(&missing).Error; err != nil {
		return err
	}
	if missing > 0 {
		return fmt.Errorf("%w: %d rows", ErrRowsMissing, missing)
	}
	return nil
}

func columnList(
	cols []string,
) (
	list string,
) {
	names := make([]string, len(cols))
	for i, col := range cols {
		names[i] = quoted(col)
	}
	return strings.Join(names, ", ")
}

func closeGorm(
	db *gormdb.DB,
	what string,
) (
	err error,
) {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("%s: %s handle: %w", splitScope, what, err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("%s: close %s: %w", splitScope, what, err)
	}
	return nil
}
