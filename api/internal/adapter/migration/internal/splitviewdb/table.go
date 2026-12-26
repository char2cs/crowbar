package splitviewdb

import (
	"context"
	"errors"
	"fmt"
	"strings"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/dbfile"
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
	report func(detail string),
) (
	rows int64,
	err error,
) {
	db, err := storesqlite.OpenDB(location.Target(h, c.Target))
	if err != nil {
		return 0, fmt.Errorf("%s: open %s: %w", splitScope, c.Target, err)
	}
	defer func() { err = errors.Join(err, location.CloseGorm(db, c.Target)) }()
	attach := db.WithContext(ctx).Exec(attachSource, dbfile.ReadOnlyDSN(location.Source(h, c.Source)))
	if attach.Error != nil {
		return 0, fmt.Errorf("%s: attach %s: %w", splitScope, c.Source, attach.Error)
	}
	defer func() { err = errors.Join(err, db.Exec(detachSource).Error) }()
	err = db.WithContext(ctx).Transaction(func(tx *gormdb.DB) error {
		rows, err = moveRows(tx, c, report)
		if err == nil {
			report(fmt.Sprintf("saving %d rows", rows))
		}
		return err
	})
	return rows, err
}

func moveRows(
	tx *gormdb.DB,
	c Copy,
	report func(detail string),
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
	if err := tx.Raw("SELECT COUNT(*) FROM src." + table).Scan(&rows).Error; err != nil {
		return 0, fmt.Errorf("%s: count %s: %w", splitScope, c.Key(), err)
	}
	if err := copyInChunks(tx, c, list, rows, report); err != nil {
		return 0, err
	}
	report(fmt.Sprintf("checking %d rows", rows))
	if err := requireAllPresent(tx, table, list); err != nil {
		return 0, fmt.Errorf("%s: %s: %w", splitScope, c.Key(), err)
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
