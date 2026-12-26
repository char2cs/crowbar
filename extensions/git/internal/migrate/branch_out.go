package migrate

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/thread"
)

const (
	cutAction     = "git.branch-out-cut"
	branchParam   = "branch"
	textBecoming  = "Becoming a branch after this turn"
	ownerBoundary = "/"

	noThreadReason      = "no thread id"
	noSourceReason      = "no source folder"
	notRepositoryReason = "source folder is not a repository"
)

func (s *service) carryMove(entry record.Entry) error {
	rest, found := strings.CutPrefix(entry.Key, movePrefix)
	if !found {
		return nil
	}
	move, err := decodeMove(entry)
	if err != nil {
		return err
	}
	if move.Branch == "" {
		return nil
	}
	root, err := s.sourceRoot(entry.Key, rest)
	if err != nil {
		return err
	}
	owner, known, err := s.deps.Threads.Get(move.ThreadID)
	if err != nil {
		return fmt.Errorf("migrate: read thread %s: %w", move.ThreadID, err)
	}
	if !known {
		return nil
	}
	if err = s.cutUnlessPending(move, owner, root); err != nil {
		return err
	}
	return s.announce(move, owner)
}

func decodeMove(entry record.Entry) (
	move thread.MoveRecord,
	err error,
) {
	if err = codec.DecodeJSON(entry.Value, &move); err != nil {
		return thread.MoveRecord{}, record.Error{Key: entry.Key, Reason: err.Error()}
	}
	if move.ThreadID == "" {
		return thread.MoveRecord{}, record.Error{Key: entry.Key, Reason: noThreadReason}
	}
	return move, nil
}

func (s *service) sourceRoot(
	key string,
	rest string,
) (
	root string,
	err error,
) {
	boundary := strings.LastIndex(rest, ownerBoundary)
	if boundary < 0 {
		return "", record.Error{Key: key, Reason: noSourceReason}
	}
	root, found := s.deps.Keys.Root(rest[:boundary])
	if !found {
		return "", record.Error{Key: key, Reason: notRepositoryReason}
	}
	return root, nil
}

func (s *service) cutUnlessPending(
	move thread.MoveRecord,
	owner thread.Thread,
	root string,
) error {
	if owner.PendingMove != "" {
		return nil
	}
	return s.requestCut(move, owner, root)
}

func branchSlug(branch string) string {
	const (
		branchSeparator = "/"
		slugSeparator   = "-"
	)
	return strings.ReplaceAll(branch, branchSeparator, slugSeparator)
}

func (s *service) requestCut(
	move thread.MoveRecord,
	owner thread.Thread,
	root string,
) error {
	path, err := s.deps.Allocator.AllocatePath(owner.SpaceID, branchSlug(move.Branch))
	if err != nil {
		return fmt.Errorf("migrate: allocate path for thread %s: %w", move.ThreadID, err)
	}
	values, err := codec.EncodeJSON(thread.CutValues{Branch: move.Branch})
	if err != nil {
		return fmt.Errorf("migrate: encode branch-out values: %w", err)
	}
	target := s.deps.Keys.Worktree(root, path)
	if err = s.deps.Threads.Move(move.ThreadID, target, cutAction, string(values)); err != nil {
		return fmt.Errorf("migrate: queue move of thread %s: %w", move.ThreadID, err)
	}
	return nil
}

func (s *service) announce(
	move thread.MoveRecord,
	owner thread.Thread,
) error {
	notice := report.Notice{
		Text:   textBecoming,
		Tone:   report.ToneNeutral,
		TurnID: owner.LastTurn,
		Params: []report.Param{{Key: branchParam, Value: move.Branch}},
	}
	if err := s.deps.Notices.Set(move.ThreadID, notice); err != nil {
		return fmt.Errorf("migrate: set notice on thread %s: %w", move.ThreadID, err)
	}
	return nil
}
