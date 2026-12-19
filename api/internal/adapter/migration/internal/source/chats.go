package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	chatStoreFile = "agent_chat.db"
	chatsTable    = "agent_chats_read"
)

type FolderChats struct {
	chats []chat.Record
	read  bool
}

func NewFolderChats() *FolderChats {
	return &FolderChats{}
}

func (c *FolderChats) Chats(
	ctx context.Context,
	h home.Home,
) (
	chats []chat.Record,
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
	chats []chat.Record,
	err error,
) {
	db, err := viewdb.OpenExisting(filepath.Join(h.Store(), chatStoreFile))
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, viewdb.CloseExisting(db)) }()
	rows, err := readRows[chat.Row](ctx, db, chatsTable, "chats")
	if err != nil {
		return nil, err
	}
	chats = make([]chat.Record, len(rows))
	for i, row := range rows {
		if err = json.Unmarshal(row.Data, &chats[i]); err != nil {
			return nil, fmt.Errorf("migration: read chats: row %s: %w", row.ID, err)
		}
	}
	return chats, nil
}
