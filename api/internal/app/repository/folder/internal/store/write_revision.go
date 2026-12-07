package store

import (
	"context"
	"database/sql"
)

const upsertRevision = "INSERT OR REPLACE INTO space_revs (space, rev) VALUES (?, ?)"

func writeRevision(
	ctx context.Context,
	conn *sql.Tx,
	space string,
	rev int64,
) error {
	return exec(ctx, conn, upsertRevision, space, rev)
}
