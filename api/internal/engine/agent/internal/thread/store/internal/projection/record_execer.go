package projection

import (
	"context"
	"database/sql"
)

type recordExecer interface {
	ExecContext(
		ctx context.Context,
		query string,
		args ...any,
	) (sql.Result, error)
}
