package projection

import (
	"context"
	"database/sql"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Writer interface {
	Save(
		ctx context.Context,
		tx *sql.Tx,
		row record.Record,
	) error
	Remove(
		ctx context.Context,
		tx *sql.Tx,
		id string,
	) error
}
