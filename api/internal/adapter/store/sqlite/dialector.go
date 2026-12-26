package sqlite

import (
	"database/sql"
	"fmt"

	glebarez "github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/internal/hook"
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
	connector := hook.NewConnector(probe.Driver(), dsn, cfg.commitHook)
	if err := probe.Close(); err != nil {
		return nil, fmt.Errorf("sqlite: driver: %w", err)
	}
	return &glebarez.Dialector{DSN: dsn, Conn: sql.OpenDB(connector)}, nil
}
