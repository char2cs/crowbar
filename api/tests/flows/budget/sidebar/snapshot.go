package sidebar

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	snapshotRows   = 2000
	reads          = 50
	snapshotDetail = "%d rows, %d decoration entries"
)

var errUndecorated = errors.New("budget: a worktree row lost its subtitle")

func snapshots(
	ctx context.Context,
	held sidebar,
) (
	verdict limit.Verdict,
	err error,
) {
	rows, err := grow(ctx, held.open, held.where)
	if err != nil {
		return verdict, fmt.Errorf("snapshot: %w", err)
	}
	var samples limit.Samples
	entries := 0
	for range reads {
		elapsed, read, readErr := snapshot(ctx, held.open, held.where)
		if readErr != nil {
			return verdict, fmt.Errorf("snapshot: %w", readErr)
		}
		if !decorated(read, held.trees) {
			return verdict, fmt.Errorf("snapshot: %d decoration entries: %w", len(read.Entries), errUndecorated)
		}
		samples, entries = append(samples, elapsed), len(read.Entries)
	}
	verdict = limit.Timed(limit.SidebarSnapshot(), samples, nil)
	verdict.Detail = fmt.Sprintf(snapshotDetail, rows, entries)
	return verdict, nil
}

func decorated(
	read session.Decorations,
	trees []worktree,
) bool {
	return !slices.ContainsFunc(trees, func(tree worktree) bool {
		return !read.Subtitled(tree.folder)
	})
}

func grow(
	ctx context.Context,
	open session.Session,
	where session.Target,
) (
	rows int,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()
	tree, err := session.ReadTree(ctx, open, where.Space)
	if err != nil {
		return 0, err
	}
	for range snapshotRows - tree.Rows() {
		thread := session.Thread{ID: uuid.NewString(), Folder: where.Folder}
		request, requestErr := thread.Request(where.Space)
		if requestErr != nil {
			return 0, requestErr
		}
		if _, err = open.Call(ctx, request); err != nil {
			return 0, err
		}
	}
	if tree, err = session.ReadTree(ctx, open, where.Space); err != nil {
		return 0, err
	}
	if tree.Rows() < snapshotRows {
		return 0, fmt.Errorf("%d rows: %w", tree.Rows(), errShortSidebar)
	}
	return tree.Rows(), nil
}

func snapshot(
	ctx context.Context,
	open session.Session,
	where session.Target,
) (
	elapsed time.Duration,
	held session.Decorations,
	err error,
) {
	start := time.Now()
	_, treeErr := open.Call(ctx, session.TreeRequest(where.Space))
	read, decorationErr := open.Call(ctx, session.DecorationsRequest(where.Space))
	elapsed = time.Since(start)
	if err = errors.Join(treeErr, decorationErr); err != nil {
		return 0, session.Decorations{}, err
	}
	return elapsed, held, read.Data(&held)
}
