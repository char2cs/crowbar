package corpus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"

	"gorm.io/gorm"
)

const (
	workspaceSchema = 2
	chatSchema      = 1
	treeSchema      = 1
	reviewSchema    = 1
)

func writeCorpusEvents(
	ctx context.Context,
	eventsDir string,
	storeDir string,
	world draft.World,
) error {
	steps := []func(context.Context, string, string, draft.World) error{
		writeWorkspaceStreams,
		writeChatStreams,
		writeTreeStreams,
		writeReviewStreams,
	}
	for _, step := range steps {
		if err := step(ctx, eventsDir, storeDir, world); err != nil {
			return err
		}
	}
	return nil
}

func writeEventsFile(
	ctx context.Context,
	path string,
	rows [][]any,
) error {
	return database.Write(ctx, path, func(db *gorm.DB) error {
		if err := database.Exec(db, eventLogTables()); err != nil {
			return err
		}
		return database.Insert(db, "events", eventColumns, rows)
	})
}

func writeSnapshotsFile(
	ctx context.Context,
	path string,
) error {
	return database.Write(ctx, path, func(db *gorm.DB) error {
		return database.Exec(db, snapshotTables())
	})
}

func writeReadFile(
	ctx context.Context,
	path string,
	table database.ReadTable,
	rows [][]any,
) error {
	return database.Write(ctx, path, func(db *gorm.DB) error {
		if err := database.Exec(db, table.DDL); err != nil {
			return err
		}
		return database.Insert(db, table.Name, table.Columns, rows)
	})
}

func eventRows[T any](
	items []T,
	build func(item T) (rows [][]any, err error),
) (
	rows [][]any,
	err error,
) {
	for _, item := range items {
		built, buildErr := build(item)
		if buildErr != nil {
			return nil, buildErr
		}
		rows = append(rows, built...)
	}
	return rows, nil
}

func jsonRows[T any](
	items []T,
	keys func(item T) []any,
) (
	rows [][]any,
	err error,
) {
	for _, item := range items {
		data, marshalErr := json.Marshal(item)
		if marshalErr != nil {
			return nil, fmt.Errorf("corpus: marshal %T: %w", item, marshalErr)
		}
		rows = append(rows, append(keys(item), data))
	}
	return rows, nil
}

func writeWorkspaceStreams(
	ctx context.Context,
	eventsDir string,
	storeDir string,
	world draft.World,
) error {
	read, err := jsonRows(world.Workspaces, func(ws legacy.Workspace) []any { return []any{ws.ID} })
	if err != nil {
		return err
	}
	events, err := eventRows(world.Workspaces, workspaceEvents)
	if err != nil {
		return err
	}
	return errors.Join(
		writeEventsFile(ctx, filepath.Join(eventsDir, "workspace.db"), events),
		writeSnapshotsFile(ctx, filepath.Join(eventsDir, "workspace_snapshots.db")),
		writeReadFile(ctx, filepath.Join(storeDir, "workspace.db"), database.Workspaces(), read),
	)
}

func workspaceEvents(
	ws legacy.Workspace,
) (
	rows [][]any,
	err error,
) {
	created := ws
	if ws.Status == legacy.StatusDeleted {
		created.Status = ""
	}
	first, err := createdRow(ws.ID, "workspace.created."+ws.ID, workspaceSchema, ws.CreatedAt, created)
	if err != nil || ws.Status != legacy.StatusDeleted {
		return [][]any{first}, err
	}
	ops := []map[string]any{{"op": "add", "path": "/status", "value": ws.Status}}
	second, err := eventRow(ws.ID, "workspace.deleted."+ws.ID, workspaceSchema, firstVersion+1, ws.LastActivity, ops)
	return [][]any{first, second}, err
}

func chatEvents(
	chat draft.Chat,
) (
	rows [][]any,
	err error,
) {
	row, err := createdRow(chat.ID, "agentchat.created."+chat.ID, chatSchema, chat.CreatedAt, chat)
	return [][]any{row}, err
}

func treeEvents(
	t tree.Tree,
) (
	rows [][]any,
	err error,
) {
	row, err := createdRow(t.ProjectID, "tree.seeded."+t.ProjectID, treeSchema, draft.Epoch(), t)
	return [][]any{row}, err
}

func reviewEvents(
	review thread.ReviewThread,
) (
	rows [][]any,
	err error,
) {
	row, err := createdRow(review.ID, "reviewthread.created."+review.ID, reviewSchema, review.CreatedAt, review)
	return [][]any{row}, err
}

func writeChatStreams(
	ctx context.Context,
	eventsDir string,
	storeDir string,
	world draft.World,
) error {
	read, err := jsonRows(world.Chats, func(chat draft.Chat) []any { return []any{chat.ID, chat.WorkspaceID} })
	if err != nil {
		return err
	}
	events, err := eventRows(world.Chats, chatEvents)
	if err != nil {
		return err
	}
	return errors.Join(
		writeEventsFile(ctx, filepath.Join(eventsDir, "agent_chat.db"), events),
		writeSnapshotsFile(ctx, filepath.Join(eventsDir, "agent_chat_snapshots.db")),
		writeReadFile(ctx, filepath.Join(storeDir, "agent_chat.db"), database.Chats(), read),
	)
}

func writeTreeStreams(
	ctx context.Context,
	eventsDir string,
	_ string,
	world draft.World,
) error {
	keys := slices.Sorted(maps.Keys(world.Trees))
	trees := make([]tree.Tree, 0, len(keys))
	for _, key := range keys {
		trees = append(trees, world.Trees[key])
	}
	events, err := eventRows(trees, treeEvents)
	if err != nil {
		return err
	}
	return errors.Join(
		writeEventsFile(ctx, filepath.Join(eventsDir, "tree.db"), events),
		writeSnapshotsFile(ctx, filepath.Join(eventsDir, "tree_snapshots.db")),
	)
}

func writeReviewStreams(
	ctx context.Context,
	eventsDir string,
	storeDir string,
	world draft.World,
) error {
	read, err := jsonRows(world.Reviews, func(review thread.ReviewThread) []any { return []any{review.ID} })
	if err != nil {
		return err
	}
	events, err := eventRows(world.Reviews, reviewEvents)
	if err != nil {
		return err
	}
	return errors.Join(
		writeEventsFile(ctx, filepath.Join(eventsDir, "review_thread.db"), events),
		writeSnapshotsFile(ctx, filepath.Join(eventsDir, "review_thread_snapshots.db")),
		writeReadFile(ctx, filepath.Join(storeDir, "review_thread.db"), database.Reviews(), read),
	)
}
