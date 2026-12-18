package read

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/cells"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

func LiveRunners(
	ctx context.Context,
	h home.Home,
) (
	out []dialogue.Runner,
	err error,
) {
	err = legacydb.QueryLegacy(ctx, filepath.Join(h.Store(), legacydb.RunnerDB), "agent_runners", func(rows *sql.Rows) error {
		c, err := cells.ScanCells(rows, cells.RunnerCellCount)
		if err != nil {
			return err
		}
		r := dialogue.Runner{ID: c.Str(), ChatID: c.Str(), ProviderID: c.Str(), StartedAt: c.Time("started_at")}
		if c.Err != nil {
			r.StartedAt = time.Time{}
		}
		out = append(out, r)
		return nil
	}, func(legacydb.ColumnSet) string {
		return `SELECT COALESCE(id, ''), current_chat_id, provider_id, started_at FROM agent_runners
		WHERE current_chat_id != '' AND provider_id != '' ORDER BY started_at, id`
	})
	return out, err
}
