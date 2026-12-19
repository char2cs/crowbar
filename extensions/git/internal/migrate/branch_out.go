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

	branchSeparator = "/"
	slugSeparator   = "-"

	noThreadReason      = "no thread id"
	noSourceReason      = "no source folder"
	notRepositoryReason = "source folder is not a repository"
)

func (s *service) carryMove(entry record.Entry) error {
	rest, found := strings.CutPrefix(entry.Key, movePrefix)
	if !found {
		return nil
	}
	record, err := decodeMove(entry)
	if err != nil {
		return err
	}
	if record.Branch == "" {
		return nil
	}
	root, err := s.sourceRoot(entry.Key, rest)
	if err != nil {
		return err
	}
	thread, known, err := s.deps.Threads.Get(record.ThreadID)
	if err != nil {
		return fmt.Errorf("migrate: read thread %s: %w", record.ThreadID, err)
	}
	if !known {
		return nil
	}
	if err = s.cutUnlessPending(record, thread, root); err != nil {
		return err
	}
	return s.announce(record, thread)
}

func decodeMove(entry record.Entry) (
	recordValue thread.MoveRecord,
	err error,
) {
	if err = codec.DecodeJSON(entry.Value, &recordValue); err != nil {
		return thread.MoveRecord{}, record.Error{Key: entry.Key, Reason: err.Error()}
	}
	if recordValue.ThreadID == "" {
		return thread.MoveRecord{}, record.Error{Key: entry.Key, Reason: noThreadReason}
	}
	return recordValue, nil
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
	record thread.MoveRecord,
	threadValue thread.Thread,
	root string,
) error {
	if threadValue.PendingMove != "" {
		return nil
	}
	return s.requestCut(record, threadValue, root)
}

func branchSlug(branch string) string {
	return strings.ReplaceAll(branch, branchSeparator, slugSeparator)
}

func (s *service) requestCut(
	record thread.MoveRecord,
	threadValue thread.Thread,
	root string,
) error {
	path, err := s.deps.Allocator.AllocatePath(threadValue.SpaceID, branchSlug(record.Branch))
	if err != nil {
		return fmt.Errorf("migrate: allocate path for thread %s: %w", record.ThreadID, err)
	}
	values, err := codec.EncodeJSON(thread.CutValues{Branch: record.Branch})
	if err != nil {
		return fmt.Errorf("migrate: encode branch-out values: %w", err)
	}
	target := s.deps.Keys.Worktree(root, path)
	if err = s.deps.Threads.Move(record.ThreadID, target, cutAction, string(values)); err != nil {
		return fmt.Errorf("migrate: queue move of thread %s: %w", record.ThreadID, err)
	}
	return nil
}

func (s *service) announce(
	record thread.MoveRecord,
	thread thread.Thread,
) error {
	notice := report.Notice{
		Text:   textBecoming,
		Tone:   report.ToneNeutral,
		TurnID: thread.LastTurn,
		Params: []report.Param{{Key: branchParam, Value: record.Branch}},
	}
	if err := s.deps.Notices.Set(record.ThreadID, notice); err != nil {
		return fmt.Errorf("migrate: set notice on thread %s: %w", record.ThreadID, err)
	}
	return nil
}
