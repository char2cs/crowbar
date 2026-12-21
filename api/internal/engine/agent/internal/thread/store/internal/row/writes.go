package row

import (
	"context"
	"database/sql"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Writes interface {
	Save(
		ctx context.Context,
		tx *sql.Tx,
		record modelrecord.Record,
	) error
	Remove(
		ctx context.Context,
		tx *sql.Tx,
		id string,
	) error
	Put(
		ctx context.Context,
		record modelrecord.Record,
	) error
}
