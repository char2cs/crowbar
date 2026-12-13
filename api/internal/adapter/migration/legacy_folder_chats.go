package migration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	chatStoreFile = "agent_chat.db"
	chatsTable    = "agent_chats_read"
)

type LegacyFolderChats struct {
	chats []domain.Chat
	read  bool
}

func NewLegacyFolderChats() *LegacyFolderChats {
	return &LegacyFolderChats{}
}

func (c *LegacyFolderChats) Chats(
	ctx context.Context,
	h home.Home,
) (
	chats []domain.Chat,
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
	chats []domain.Chat,
	err error,
) {
	db, err := openExistingDB(filepath.Join(h.Store(), chatStoreFile))
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, closeExistingDB(db)) }()
	rows, err := readRows[legacyChatRow](ctx, db, chatsTable, "chats")
	if err != nil {
		return nil, err
	}
	chats = make([]domain.Chat, len(rows))
	for i, row := range rows {
		if err = json.Unmarshal(row.Data, &chats[i]); err != nil {
			return nil, fmt.Errorf("migration: read chats: row %s: %w", row.ID, err)
		}
	}
	return chats, nil
}
