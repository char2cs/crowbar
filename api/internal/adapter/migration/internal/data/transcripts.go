package data

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	ledgerTable   = "chat_ledger"
	rewriteRefs   = "UPDATE chat_ledger SET body = CAST(REPLACE(CAST(body AS TEXT), ?, ?) AS BLOB) WHERE chat_id = ? AND INSTR(CAST(body AS TEXT), ?) > 0"
	legacyRefRoot = "chats/"
	attachmentRef = "/attachments/"
)

type dataTranscripts struct {
	db *gormdb.DB
}

func openDataTranscripts(
	h home.Home,
) (
	transcripts dataTranscripts,
	err error,
) {
	path := place.Target(h, place.AgentsFile)
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return dataTranscripts{}, nil
	}
	if err != nil {
		return dataTranscripts{}, fmt.Errorf("%s: %s: %w", dataScope, place.AgentsFile, err)
	}
	db, err := storesqlite.OpenDB(path)
	if err != nil {
		return dataTranscripts{}, fmt.Errorf("%s: open %s: %w", dataScope, place.AgentsFile, err)
	}
	if !db.Migrator().HasTable(ledgerTable) {
		return dataTranscripts{}, split.CloseGorm(db, place.AgentsFile)
	}
	return dataTranscripts{db: db}, nil
}

func (t dataTranscripts) rewrite(
	ctx context.Context,
	thread string,
) (
	rewritten int64,
	err error,
) {
	if t.db == nil {
		return 0, nil
	}
	old := legacyRefRoot + thread + attachmentRef
	moved := threadKeyRoot + thread + attachmentRef
	result := t.db.WithContext(ctx).Exec(rewriteRefs, old, moved, thread, old)
	if result.Error != nil {
		return 0, fmt.Errorf("%s: rewrite refs of %s: %w", dataScope, thread, result.Error)
	}
	return result.RowsAffected, nil
}

func (t dataTranscripts) close() (
	err error,
) {
	if t.db == nil {
		return nil
	}
	return split.CloseGorm(t.db, place.AgentsFile)
}
