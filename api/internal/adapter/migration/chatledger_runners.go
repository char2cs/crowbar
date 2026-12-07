package migration

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func LiveRunners(
	ctx context.Context,
	h home.Home,
) (
	out []ChatledgerLegacyRunner,
	err error,
) {
	err = queryLegacy(ctx, filepath.Join(h.Store(), RunnerDB), "agent_runners", func(rows *sql.Rows) error {
		c, err := scanCells(rows, runnerCellCount)
		if err != nil {
			return err
		}
		r := ChatledgerLegacyRunner{ID: c.str(), ChatID: c.str(), ProviderID: c.str(), StartedAt: c.time("started_at")}
		if c.err != nil {
			r.StartedAt = time.Time{}
		}
		out = append(out, r)
		return nil
	}, func(chatledgerColumnSet) string {
		return `SELECT COALESCE(id, ''), current_chat_id, provider_id, started_at FROM agent_runners
		WHERE current_chat_id != '' AND provider_id != '' ORDER BY started_at, id`
	})
	return out, err
}
