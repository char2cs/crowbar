package split

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	splitScope = "split-view-db"
	listTables = "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name"
)

func Inventory(
	ctx context.Context,
	h home.Home,
) (
	copies []Copy,
	err error,
) {
	viewTargetOf, err := place.ViewTargets()
	if err != nil {
		return nil, fmt.Errorf("%s: routes: %w", splitScope, err)
	}
	for _, rel := range location.Sources() {
		found, err := inventoryOf(ctx, h, rel, viewTargetOf)
		if err != nil {
			return nil, err
		}
		copies = append(copies, found...)
	}
	return copies, nil
}

func inventoryOf(
	ctx context.Context,
	h home.Home,
	rel string,
	viewTargetOf map[string]string,
) (
	copies []Copy,
	err error,
) {
	tables, err := tablesOf(ctx, location.Source(h, rel))
	if err != nil {
		return nil, err
	}
	for _, table := range tables {
		c := Copy{Source: rel, Table: table, Target: location.AgentsFile}
		if c.fromViewDB() {
			c.Target = viewTargetOf[table]
		}
		if c.Target == "" || slices.Contains(place.OwnerWrittenTables(), table) {
			continue
		}
		copies = append(copies, c)
	}
	return copies, nil
}

func tablesOf(
	ctx context.Context,
	path string,
) (
	tables []string,
	err error,
) {
	db, ok, err := chatledger.OpenLegacy(path)
	if err != nil || !ok {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	rows, err := db.QueryContext(ctx, listTables)
	if err != nil {
		return nil, fmt.Errorf("%s: list tables of %s: %w", splitScope, path, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	return scanNames(rows, path)
}

func scanNames(
	rows *sql.Rows,
	path string,
) (
	names []string,
	err error,
) {
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("%s: list tables of %s: %w", splitScope, path, err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: list tables of %s: %w", splitScope, path, err)
	}
	return names, nil
}

func Quoted(
	name string,
) (
	identifier string,
) {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
