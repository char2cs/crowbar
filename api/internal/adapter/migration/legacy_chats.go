package migration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type LegacyChats struct {
	rows []legacyChatRecord
}

func ReadLegacyChats(
	ctx context.Context,
	db *sql.DB,
) (
	chats LegacyChats,
	err error,
) {
	found, err := db.QueryContext(ctx, "SELECT id, data FROM agent_chats_read ORDER BY id")
	if err != nil {
		return LegacyChats{}, fmt.Errorf("migration: read chats: %w", err)
	}
	defer func() { err = errors.Join(err, found.Close()) }()
	for found.Next() {
		var id string
		var data []byte
		if err = found.Scan(&id, &data); err != nil {
			return LegacyChats{}, fmt.Errorf("migration: read chats: %w", err)
		}
		var row legacyChatRecord
		if err = json.Unmarshal(data, &row); err != nil {
			return LegacyChats{}, fmt.Errorf("migration: read chats: row %s: %w", id, err)
		}
		chats.rows = append(chats.rows, row)
	}
	if err = found.Err(); err != nil {
		return LegacyChats{}, fmt.Errorf("migration: read chats: %w", err)
	}
	return chats, nil
}

func (c LegacyChats) Chats(
	context.Context,
	home.Home,
) (
	[]legacyChatRecord,
	error,
) {
	return c.rows, nil
}
