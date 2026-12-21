package recordtable

import (
	"context"
	"database/sql"
)

type execer interface {
	ExecContext(
		ctx context.Context,
		query string,
		args ...any,
	) (sql.Result, error)
}
