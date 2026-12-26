package read

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

func LiveRunners(
	ctx context.Context,
	h home.Home,
) (
	out []dialogue.Runner,
	err error,
) {
	err = chatdb.QueryLegacy(ctx, storesqlite.OpenReadOnly, filepath.Join(h.Store(), chatdb.RunnerDB), "agent_runners", func(rows *sql.Rows) error {
		c, err := chat.ScanCells(rows, chat.RunnerCellCount, clipValue)
		if err != nil {
			return err
		}
		r := dialogue.Runner{ID: c.Str(), ChatID: c.Str(), ProviderID: c.Str(), StartedAt: c.Time("started_at")}
		if c.Err != nil {
			r.StartedAt = time.Time{}
		}
		out = append(out, r)
		return nil
	}, func(chatdb.ColumnSet) string {
		return `SELECT COALESCE(id, ''), current_chat_id, provider_id, started_at FROM agent_runners
		WHERE current_chat_id != '' AND provider_id != '' ORDER BY started_at, id`
	})
	return out, err
}
