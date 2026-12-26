package sidebar

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	activeWorktrees = 98
	activeRows      = 200
	branchFmt       = "budget/%03d"
	changedFile     = "file-1.txt"
	changedLine     = "budget\n"
	buildTimeout    = 15 * time.Minute
	addTimeout      = time.Minute
)

var errShortSidebar = errors.New("budget: the sidebar holds fewer rows than the budget names")

type worktree struct {
	folder string
	path   string
}

func (w worktree) change() (
	err error,
) {
	file, err := os.OpenFile(filepath.Join(w.path, changedFile), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("change worktree: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err = file.WriteString(changedLine); err != nil {
		return fmt.Errorf("change worktree: %w", err)
	}
	return nil
}

func build(
	ctx context.Context,
	open session.Session,
	where session.Target,
	count int,
) (
	trees []worktree,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()
	for index := range count {
		made, addErr := add(ctx, open, where, fmt.Sprintf(branchFmt, index))
		if addErr != nil {
			return nil, fmt.Errorf("build sidebar: worktree %d: %w", index, addErr)
		}
		trees = append(trees, made)
	}
	return trees, nil
}

func add(
	ctx context.Context,
	open session.Session,
	where session.Target,
	branch string,
) (
	made worktree,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, addTimeout)
	defer cancel()
	thread := session.Thread{ID: uuid.NewString(), Folder: where.Folder, Branch: branch}
	request, err := thread.Request(where.Space)
	if err != nil {
		return worktree{}, err
	}
	if _, err = open.Call(ctx, request); err != nil {
		return worktree{}, err
	}
	err = session.Until(ctx, "the worktree of "+branch, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		tree, readErr := session.ReadTree(ctx, open, where.Space)
		if readErr != nil {
			return false, readErr
		}
		folder, path, found := tree.WorktreeOf(thread.ID)
		if !found {
			return false, nil
		}
		made = worktree{folder: folder, path: path}
		held, readErr := session.ReadDecorations(ctx, open, where.Space)
		if readErr != nil {
			return false, readErr
		}
		return held.Subtitled(folder), nil
	})
	return made, err
}

func deadline(
	ctx context.Context,
) time.Time {
	at, bounded := ctx.Deadline()
	if !bounded {
		return time.Now().Add(buildTimeout)
	}
	return at
}
