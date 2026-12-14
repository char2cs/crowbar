package sqlite

import (
	"database/sql"
	"fmt"

	glebarez "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Dialector(
	dsn string,
	opts ...Option,
) (
	gorm.Dialector,
	error,
) {
	cfg := configOf(opts)
	if cfg.commitHook == nil {
		return glebarez.Open(dsn), nil
	}
	probe, err := sql.Open(glebarez.DriverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: driver: %w", err)
	}
	connector := hookConnector{driver: probe.Driver(), dsn: dsn, hook: cfg.commitHook}
	if err := probe.Close(); err != nil {
		return nil, fmt.Errorf("sqlite: driver: %w", err)
	}
	return &glebarez.Dialector{DSN: dsn, Conn: sql.OpenDB(connector)}, nil
}
