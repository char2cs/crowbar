package split

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/dbfile"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	attachSource = "ATTACH DATABASE ? AS src"
	detachSource = "DETACH DATABASE src"
)

var ErrRowsMissing = errors.New("migration: rows of a split source are missing from their target")

func CopyTable(
	ctx context.Context,
	h home.Home,
	c Copy,
) (
	rows int64,
	err error,
) {
	db, err := storesqlite.OpenDB(place.Target(h, c.Target))
	if err != nil {
		return 0, fmt.Errorf("%s: open %s: %w", splitScope, c.Target, err)
	}
	defer func() { err = errors.Join(err, CloseGorm(db, c.Target)) }()
	attach := db.WithContext(ctx).Exec(attachSource, dbfile.ReadOnlyDSN(place.Source(h, c.Source)))
	if attach.Error != nil {
		return 0, fmt.Errorf("%s: attach %s: %w", splitScope, c.Source, attach.Error)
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
	c Copy,
) (
	rows int64,
	err error,
) {
	owned, err := ownedByTarget(tx, c.Table)
	if err != nil || owned {
		return 0, err
	}
	if err := carrySchema(tx, c.Table); err != nil {
		return 0, err
	}
	cols, err := sharedColumns(tx, c.Table)
	if err != nil {
		return 0, err
	}
	list := columnList(cols)
	table := Quoted(c.Table)
	insert := "INSERT OR IGNORE INTO main." + table + " (" + list + ") SELECT " + list + " FROM src." + table
	if err := tx.Exec(insert).Error; err != nil {
		return 0, fmt.Errorf("%s: copy %s: %w", splitScope, c.Key(), err)
	}
	if err := requireAllPresent(tx, table, list); err != nil {
		return 0, fmt.Errorf("%s: %s: %w", splitScope, c.Key(), err)
	}
	if err := tx.Raw("SELECT COUNT(*) FROM src." + table).Scan(&rows).Error; err != nil {
		return 0, fmt.Errorf("%s: count %s: %w", splitScope, c.Key(), err)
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
		names[i] = Quoted(col)
	}
	return strings.Join(names, ", ")
}

func CloseGorm(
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
