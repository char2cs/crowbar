package splitviewdb

import (
	"fmt"
	"strings"

	gormdb "gorm.io/gorm"
)

const (
	listDefinitions = "SELECT sql FROM src.sqlite_master WHERE tbl_name = ? AND sql IS NOT NULL ORDER BY type = 'table' DESC, name"
	countHeld       = "SELECT COUNT(*) FROM pragma_table_info(?, 'main')"
	countUnheld     = "SELECT COUNT(*) FROM pragma_table_info(?, 'src') s WHERE s.name NOT IN (SELECT name FROM pragma_table_info(?, 'main'))"
	listColumns     = "SELECT s.name FROM pragma_table_info(?, 'src') s JOIN pragma_table_info(?, 'main') m ON m.name = s.name ORDER BY s.cid"
)

func carrySchema(
	tx *gormdb.DB,
	table string,
) (
	err error,
) {
	var definitions []string
	if err := tx.Raw(listDefinitions, table).Scan(&definitions).Error; err != nil {
		return fmt.Errorf("%s: read the schema of %s: %w", splitScope, table, err)
	}
	for _, definition := range definitions {
		if err := tx.Exec(guarded(definition)).Error; err != nil {
			return fmt.Errorf("%s: create %s: %w", splitScope, table, err)
		}
	}
	return nil
}

func guarded(
	definition string,
) (
	statement string,
) {
	for _, head := range []string{"CREATE TABLE ", "CREATE INDEX ", "CREATE UNIQUE INDEX "} {
		if rest, ok := strings.CutPrefix(definition, head); ok {
			return head + "IF NOT EXISTS " + rest
		}
	}
	return definition
}

func sharedColumns(
	tx *gormdb.DB,
	table string,
) (
	cols []string,
	err error,
) {
	if err := tx.Raw(listColumns, table, table).Scan(&cols).Error; err != nil {
		return nil, fmt.Errorf("%s: columns of %s: %w", splitScope, table, err)
	}
	return cols, nil
}

func ownedByTarget(
	tx *gormdb.DB,
	table string,
) (
	owned bool,
	err error,
) {
	var held, unheld int64
	if err := tx.Raw(countHeld, table).Scan(&held).Error; err != nil {
		return false, fmt.Errorf("%s: read the target of %s: %w", splitScope, table, err)
	}
	if err := tx.Raw(countUnheld, table, table).Scan(&unheld).Error; err != nil {
		return false, fmt.Errorf("%s: compare the columns of %s: %w", splitScope, table, err)
	}
	return held > 0 && unheld > 0, nil
}
