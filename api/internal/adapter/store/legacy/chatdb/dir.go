package chatdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func ReadDir(dir string) (
	[]os.DirEntry,
	error,
) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("chatledger: read %s: %w", dir, err)
	}
	return entries, nil
}

func LegacyStamp(
	h home.Home,
	version int,
) (
	string,
	error,
) {
	paths := []string{
		filepath.Join(h.Store(), ActivityDB), filepath.Join(h.Store(), ActivityDB+"-wal"),
		filepath.Join(h.Store(), RunnerDB), filepath.Join(h.Store(), RunnerDB+"-wal"),
	}
	journals, err := filepath.Glob(filepath.Join(h.Root(), "chats", "*", PromptsDir))
	if err != nil {
		return "", fmt.Errorf("chatledger: plan: %w", err)
	}
	var b strings.Builder
	found := false
	fmt.Fprintf(&b, "converter %d\n", version)
	for _, path := range append(paths, journals...) {
		info, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("chatledger: plan: %w", err)
		}
		rel, err := filepath.Rel(h.Root(), path)
		if err != nil {
			return "", fmt.Errorf("chatledger: plan: %w", err)
		}
		fmt.Fprintf(&b, "%s %d %d\n", rel, info.Size(), info.ModTime().UnixNano())
		found = true
	}
	if !found {
		return "", nil
	}
	return b.String(), nil
}

func Census(
	ctx context.Context,
	open func(path string) (*sql.DB, bool, error),
	h home.Home,
) (
	out map[string]int64,
	err error,
) {
	out = map[string]int64{}
	count := func(rows *sql.Rows) error {
		var chatID string
		var n int64
		if err := rows.Scan(&chatID, &n); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
		out[chatID] += n
		return nil
	}
	for _, q := range []struct{ db, table string }{
		{RunnerDB, "agent_chat_conversations"},
		{ActivityDB, "agent_turns"},
		{ActivityDB, "agent_tool_calls"},
		{ActivityDB, "agent_subagents"},
		{ActivityDB, "agent_interruptions"},
		{ActivityDB, "agent_choices"},
	} {
		query := func(ColumnSet) string {
			return "SELECT chat_id, count(*) FROM " + q.table + " WHERE chat_id != '' GROUP BY chat_id"
		}
		if err := QueryLegacy(ctx, open, filepath.Join(h.Store(), q.db), q.table, count, query); err != nil {
			return nil, err
		}
	}
	journals, err := filepath.Glob(filepath.Join(h.Root(), "chats", "*", PromptsDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("chatledger: census: %w", err)
	}
	for _, path := range journals {
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			out[filepath.Base(filepath.Dir(filepath.Dir(path)))]++
		}
	}
	return out, nil
}
