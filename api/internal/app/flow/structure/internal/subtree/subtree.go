package subtree

import (
	"cmp"
	"context"
	"errors"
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

type subtree struct {
	marks   port.Marks
	edits   port.Edits
	chats   port.Chats
	seals   port.Seals
	deleter port.Deleter
	spaces  port.Spaces
}

func New(
	marks port.Marks,
	edits port.Edits,
	chats port.Chats,
	seals port.Seals,
	deleter port.Deleter,
	spaces port.Spaces,
) Remover {
	return &subtree{marks: marks, edits: edits, chats: chats, seals: seals, deleter: deleter, spaces: spaces}
}

func (r *subtree) RemoveWithThreads(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key folder.Key,
) error {
	held, err := r.marks.Tree(ctx, spaceID)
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
	if _, err = r.marks.MarkRemoving(ctx, spaceID, stored.ID); err != nil {
		return fmt.Errorf("structure: remove %s with its chats: mark: %w", key, err)
	}
	return r.finish(ctx, spaceID, stored.ID)
}

func (r *subtree) requireIdle(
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

func (r *subtree) finish(
	ctx context.Context,
	spaceID string,
	id string,
) error {
	err := r.remove(ctx, spaceID, id)
	if err == nil {
		return nil
	}
	if _, unmarkErr := r.marks.UnmarkRemoving(context.WithoutCancel(ctx), spaceID, id); unmarkErr != nil {
		return errors.Join(err, fmt.Errorf("structure: abandon removing %s: %w", id, unmarkErr))
	}
	return err
}

func (r *subtree) remove(
	ctx context.Context,
	spaceID string,
	id string,
) error {
	held, err := r.marks.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("structure: finish removing %s: tree: %w", id, err)
	}
	under := held.Tree.ThreadsUnder(id)
	kept, err := r.writtenIn(ctx, under)
	if err != nil {
		return fmt.Errorf("structure: finish removing %s: %w", id, err)
	}
	if err = r.anchor(ctx, held.Tree, id, kept); err != nil {
		return fmt.Errorf("structure: finish removing %s: %w", id, err)
	}
	if _, err = r.edits.Lift(ctx, spaceID, id, kept, held.Tree); err != nil {
		return fmt.Errorf("structure: finish removing %s: lift: %w", id, err)
	}
	doomed := slices.DeleteFunc(under, func(member thread.ID) bool { return slices.Contains(kept, member) })
	gone, err := r.dispose(ctx, held.Tree, id, kept, doomed)
	if err != nil {
		return fmt.Errorf("structure: finish removing %s: %w", id, err)
	}
	if _, err = r.edits.RemoveSubtree(ctx, spaceID, id, gone); err != nil {
		return fmt.Errorf("structure: finish removing %s: rows: %w", id, err)
	}
	return nil
}

func (r *subtree) writtenIn(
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

func (r *subtree) anchor(
	ctx context.Context,
	layout tree.Tree,
	id string,
	kept []thread.ID,
) error {
	for _, member := range kept {
		placed, _ := layout.Placement(member)
		dir := layout.PathOf(cmp.Or(placed.Folder, id))
		if dir == "" {
			continue
		}
		if err := r.chats.Keep(ctx, member.String(), dir); err != nil {
			return fmt.Errorf("keep the directory of chat %s: %w", member, err)
		}
	}
	return nil
}

func (r *subtree) dispose(
	ctx context.Context,
	layout tree.Tree,
	id string,
	kept []thread.ID,
	doomed []thread.ID,
) (
	gone []thread.ID,
	err error,
) {
	for _, member := range slices.Backward(doomed) {
		written, err := r.deleteUnlessWritten(ctx, member.String())
		if err != nil {
			return nil, fmt.Errorf("chat %s: %w", member, err)
		}
		if !written {
			gone = append(gone, member)
			continue
		}
		if err = r.anchor(ctx, layout, id, []thread.ID{member}); err != nil {
			return nil, err
		}
		kept = append(kept, member)
		if _, err = r.edits.Lift(ctx, layout.Space(), id, kept, layout); err != nil {
			return nil, fmt.Errorf("lift chat %s: %w", member, err)
		}
	}
	return gone, nil
}

func (r *subtree) deleteUnlessWritten(
	ctx context.Context,
	id string,
) (
	written bool,
	err error,
) {
	written, err = r.seals.Seal(ctx, id)
	if err != nil {
		return false, err
	}
	if err = r.requireStill(ctx, id); err != nil {
		r.seals.Unseal(id)
		return false, err
	}
	if written {
		return true, nil
	}
	written, err = r.delete(ctx, id)
	if written || err != nil {
		r.seals.Unseal(id)
	}
	return written, err
}

func (r *subtree) requireStill(
	ctx context.Context,
	id string,
) error {
	working, err := r.chats.Working(ctx, id)
	if err != nil {
		return err
	}
	if working {
		return row.SubtreeWorking("delete chat " + id)
	}
	return nil
}

func (r *subtree) delete(
	ctx context.Context,
	id string,
) (
	written bool,
	err error,
) {
	written, err = r.deleter.DeleteUnless(ctx, id, r.chats.PersonWrote)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return false, fmt.Errorf("delete: %w", err)
	}
	return written, nil
}

func (r *subtree) Resume(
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

func (r *subtree) resumeIn(
	ctx context.Context,
	spaceID string,
) {
	held, err := r.marks.Tree(ctx, spaceID)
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
