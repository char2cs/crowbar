package migration

import (
	"context"
	"database/sql"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func legacySources() []chatledgerLegacySource {
	return []chatledgerLegacySource{
		{RunnerDB, "agent_chat_conversations", columns(text("chat_id"), text("provider_id"), added(bare("last_active_at"))), "", nil},
		{ActivityDB, "agent_interruptions", columns(text("chat_id"), text("detail"), bare("at")), "WHERE kind = ?", []any{providerSwitched}},
		{RunnerDB, "agent_chat_placements", columns(text("chat_id"), text("provider_id"), bare("last_placed_at")), "", nil},
	}
}

func columns(cols ...chatledgerLegacyCol) chatledgerLegacyTable {
	return chatledgerLegacyTable{cols: cols}
}

func (src chatledgerLegacySource) query(has chatledgerColumnSet) string {
	return "SELECT " + src.cols.selectList(has) + " FROM " + src.table + " " + src.where + " ORDER BY 3, 2"
}

func NewestProviders(
	ctx context.Context,
	h home.Home,
) (
	providers map[string]string,
	err error,
) {
	newest := map[string]chatledgerPlaced{}
	for _, src := range legacySources() {
		path := filepath.Join(h.Store(), src.db)
		if err := queryLegacy(ctx, path, src.table, src.keepNewest(newest), src.query, src.args...); err != nil {
			return nil, err
		}
	}
	providers = make(map[string]string, len(newest))
	for chatID, p := range newest {
		providers[chatID] = p.ProviderID
	}
	return providers, nil
}

func (src chatledgerLegacySource) keepNewest(newest map[string]chatledgerPlaced) func(*sql.Rows) error {
	return func(rows *sql.Rows) error {
		c, err := scanCells(rows, providerCellCount)
		if err != nil {
			return err
		}
		p := chatledgerPlaced{ChatID: c.str(), ProviderID: c.str(), At: c.time(src.cols.cols[2].name)}
		if c.err != nil {
			return c.err
		}
		if seen, ok := newest[p.ChatID]; !ok || p.newerThan(seen) {
			newest[p.ChatID] = p
		}
		return nil
	}
}

func (p chatledgerPlaced) newerThan(seen chatledgerPlaced) bool {
	return p.At.After(seen.At) || p.At.Equal(seen.At) && p.ProviderID < seen.ProviderID
}
