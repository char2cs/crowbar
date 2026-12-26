package legacyhome

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	chatStoreFile = "agent_chat.db"
	chatsTable    = "agent_chats_read"
)

type chats struct {
	chats []legacy.ChatRecord
	read  bool
}

func NewFolderChats() ownership.Chats {
	return &chats{}
}

func (c *chats) Chats(
	ctx context.Context,
	h home.Home,
) (
	chats []legacy.ChatRecord,
	err error,
) {
	if c.read {
		return c.chats, nil
	}
	chats, err = readLegacyChats(ctx, h)
	if err != nil {
		return nil, err
	}
	c.chats, c.read = chats, true
	return chats, nil
}

func readLegacyChats(
	ctx context.Context,
	h home.Home,
) (
	chats []legacy.ChatRecord,
	err error,
) {
	db, err := sqlite.OpenExisting(filepath.Join(h.Store(), chatStoreFile))
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, location.CloseExisting(db)) }()
	rows, err := readRows[Row](ctx, db, chatsTable, "chats")
	if err != nil {
		return nil, err
	}
	chats = make([]legacy.ChatRecord, len(rows))
	for i, row := range rows {
		if err = json.Unmarshal(row.Data, &chats[i]); err != nil {
			return nil, fmt.Errorf("migration: read chats: row %s: %w", row.ID, err)
		}
	}
	return chats, nil
}
