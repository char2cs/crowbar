package subtree

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree/port"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type remover struct {
	rows    port.Rows
	edits   port.Edits
	chats   port.Chats
	deleter port.Deleter
	spaces  port.Spaces
}

func New(
	rows port.Rows,
	edits port.Edits,
	chats port.Chats,
	deleter port.Deleter,
	spaces port.Spaces,
) Remover {
	return &remover{rows: rows, edits: edits, chats: chats, deleter: deleter, spaces: spaces}
}

func (r *remover) RemoveWithThreads(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key folder.Key,
) error {
	held, err := r.rows.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("structure: remove %s with its chats: tree: %w", key, err)
	}
	stored, found := held.Tree.Owned(folder.ExtensionOwner(owner), key)
	if !found {
		return nil
	}
	if err = r.requireIdle(ctx, held.Tree, stored.ID); err != nil {
		return fmt.Errorf("structure: remove %s with its chats: %w", key, err)
	}
	if _, err = r.edits.MarkRemoving(ctx, spaceID, stored.ID); err != nil {
		return fmt.Errorf("structure: remove %s with its chats: mark: %w", key, err)
	}
	return r.finish(ctx, spaceID, stored.ID)
}

func (r *remover) requireIdle(
	ctx context.Context,
	layout tree.Tree,
	id string,
) error {
	for _, member := range layout.ThreadsUnder(id) {
		working, err := r.chats.Working(ctx, member.String())
		if err != nil {
			return fmt.Errorf("chat %s: %w", member, err)
		}
		if working {
			return row.SubtreeWorking("remove folder " + id)
		}
	}
	return nil
}

func (r *remover) finish(
	ctx context.Context,
	spaceID string,
	id string,
) error {
	held, err := r.rows.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("structure: finish removing %s: tree: %w", id, err)
	}
	under := held.Tree.ThreadsUnder(id)
	kept, err := r.writtenIn(ctx, under)
	if err != nil {
		return fmt.Errorf("structure: finish removing %s: %w", id, err)
	}
	if _, err = r.edits.Lift(ctx, spaceID, id, kept); err != nil {
		return fmt.Errorf("structure: finish removing %s: lift: %w", id, err)
	}
	doomed := slices.DeleteFunc(under, func(member thread.ID) bool { return slices.Contains(kept, member) })
	if err = r.delete(ctx, doomed); err != nil {
		return fmt.Errorf("structure: finish removing %s: %w", id, err)
	}
	if _, err = r.edits.RemoveSubtree(ctx, spaceID, id, doomed); err != nil {
		return fmt.Errorf("structure: finish removing %s: rows: %w", id, err)
	}
	return nil
}

func (r *remover) writtenIn(
	ctx context.Context,
	chats []thread.ID,
) (
	written []thread.ID,
	err error,
) {
	for _, member := range chats {
		wrote, err := r.chats.PersonWrote(ctx, member.String())
		if err != nil {
			return nil, fmt.Errorf("chat %s: %w", member, err)
		}
		if wrote {
			written = append(written, member)
		}
	}
	return written, nil
}

func (r *remover) delete(
	ctx context.Context,
	chats []thread.ID,
) error {
	for _, member := range chats {
		_, err := r.deleter.Delete(ctx, member.String())
		if err != nil && problem.CodeOf(err) != problem.NotFound {
			return fmt.Errorf("delete chat %s: %w", member, err)
		}
	}
	return nil
}

func (r *remover) Resume(
	ctx context.Context,
) error {
	spaces, err := r.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf("structure: resume removals: spaces: %w", err)
	}
	for _, held := range spaces {
		r.resumeIn(ctx, held.ID)
	}
	return nil
}

func (r *remover) resumeIn(
	ctx context.Context,
	spaceID string,
) {
	held, err := r.rows.Tree(ctx, spaceID)
	if err != nil {
		slog.WarnContext(ctx, "structure: resume removals: tree", "space", spaceID, "err", err)
		return
	}
	for _, id := range interrupted(held.Tree) {
		if err := r.finish(ctx, spaceID, id); err != nil {
			slog.WarnContext(ctx, "structure: resume removals", "space", spaceID, "folder", id, "err", err)
		}
	}
}

func interrupted(
	layout tree.Tree,
) (
	roots []string,
) {
	for _, stored := range layout.Folders() {
		parent, _ := layout.Folder(stored.Parent)
		if stored.Removing && !parent.Removing {
			roots = append(roots, stored.ID)
		}
	}
	return roots
}
