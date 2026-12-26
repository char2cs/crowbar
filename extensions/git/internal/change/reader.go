package change

import (
	"cmp"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/change/blocker"
	changefolder "github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	changepayload "github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const (
	headRef           = "HEAD"
	prMerged          = "merged"
	noWorktreeRefusal = "This row has no worktree of its own."
)

func (s *reader) Read(req Request) (
	payload changepayload.Payload,
	err error,
) {
	folder, found, err := s.deps.Folders.Find(req.Space, req.Key)
	if err != nil {
		return changepayload.Payload{}, fmt.Errorf("changes: find %s: %w", req.Key, err)
	}
	if !found || !hasWorktree(folder) {
		return changepayload.Payload{}, problem.Refused(noWorktreeRefusal)
	}
	parent, err := s.parentOf(req, folder)
	if err != nil {
		return changepayload.Payload{}, err
	}
	payload, err = s.compose(folder, parent)
	if err != nil {
		return unreadable(folder, err), nil
	}
	return payload, nil
}

func (s *reader) parentOf(
	req Request,
	folder changefolder.Folder,
) (
	parent changefolder.Ancestor,
	err error,
) {
	if folder.Kind == changefolder.KindRepo {
		return changefolder.Ancestor{}, nil
	}
	found, ok, err := s.deps.Folders.OwnedParent(req.Space, req.Key)
	if err != nil {
		return changefolder.Ancestor{}, fmt.Errorf("changes: parent of %s: %w", req.Key, err)
	}
	return changefolder.Ancestor{Folder: found, Found: ok}, nil
}

func (s *reader) compose(
	folder changefolder.Folder,
	parent changefolder.Ancestor,
) (
	payload changepayload.Payload,
	err error,
) {
	read, err := s.gather(folder, parent)
	if err != nil {
		return changepayload.Payload{}, err
	}
	open := blocker.CountOpen(read.Threads)
	payload = changepayload.Payload{
		Branch:  read.Snap.Branch,
		Parent:  parent.Branch(),
		Files:   changepayload.ChangedFiles(read.Summaries),
		Threads: open.ByPath,
	}
	if folder.Kind == changefolder.KindRepo {
		return payload, nil
	}
	box, err := s.mergeBox(folder, parent, read, open)
	if err != nil {
		return changepayload.Payload{}, err
	}
	payload.Merge = &box
	return payload, nil
}

func (s *reader) gather(
	folder changefolder.Folder,
	parent changefolder.Ancestor,
) (
	read blocker.Facts,
	err error,
) {
	base := parent.Base()
	read.Snap, err = s.deps.Status.Read(folder.Path, base)
	if err != nil {
		return blocker.Facts{}, fmt.Errorf("changes: status %s: %w", folder.Key, err)
	}
	point, err := s.deps.Status.ForkPoint(folder.Path, base)
	if err != nil {
		return blocker.Facts{}, fmt.Errorf("changes: fork point %s: %w", folder.Key, err)
	}
	read.Summaries, err = s.deps.Diff.Files(folder.Path, cmp.Or(point.Commit, headRef))
	if err != nil {
		return blocker.Facts{}, fmt.Errorf("changes: files %s: %w", folder.Key, err)
	}
	read.Threads, err = s.deps.Threads.List(folder.Key)
	if err != nil {
		return blocker.Facts{}, fmt.Errorf("changes: threads %s: %w", folder.Key, err)
	}
	read.Committed = point.HasCommits
	return read, nil
}

func (s *reader) clashes(
	folder changefolder.Folder,
	parent changefolder.Ancestor,
	read blocker.Facts,
	strategy scope.Strategy,
) (
	clashes bool,
	err error,
) {
	if !parent.Found || !read.Committed {
		return false, nil
	}
	_, err = s.deps.Status.RevParse(folder.Path, parent.Base())
	if errors.Is(err, status.ErrRevisionNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("changes: parent of %s: %w", folder.Key, err)
	}
	ask := s.deps.Status.Conflicts
	if strategy == scope.StrategyRebase {
		ask = s.deps.Status.RebaseConflicts
	}
	clashes, err = ask(folder.Path, parent.Base())
	if err != nil {
		return false, fmt.Errorf("changes: conflicts %s: %w", folder.Key, err)
	}
	return clashes, nil
}

func (s *reader) mergeBox(
	folder changefolder.Folder,
	parent changefolder.Ancestor,
	read blocker.Facts,
	open blocker.OpenThreads,
) (
	box changepayload.MergeBox,
	err error,
) {
	strategy, err := s.deps.Strategies.Strategy(folder.Key)
	if err != nil {
		return changepayload.MergeBox{}, fmt.Errorf("changes: strategy %s: %w", folder.Key, err)
	}
	clashes, err := s.clashes(folder, parent, read, strategy)
	if err != nil {
		return changepayload.MergeBox{}, err
	}
	uncommitted := changepayload.UncommittedPaths(read.Summaries)
	blocked := blocker.Obstacles{
		Files:       len(read.Summaries),
		Uncommitted: len(uncommitted),
		OpenThreads: open.Total,
		Conflicted:  clashes || len(read.Snap.Conflicts) > 0,
		Parent:      parent,
	}
	return changepayload.MergeBox{
		Parent:      parent.Branch(),
		Merged:      s.merged(folder),
		Strategy:    strategy,
		Blocked:     blocked.Reason(),
		Uncommitted: uncommitted,
		Work:        workOf(folder),
	}, nil
}

func (s *reader) merged(folder changefolder.Folder) bool {
	state, err := s.deps.Pulls.PollOnView(folder.Path, folder.Branch)
	if err != nil {
		s.deps.Logger.Warn(fmt.Sprintf("changes: pull request of %s (continuing): %v", folder.Key, err))
		return false
	}
	return state.PR != nil && state.PR.Status == prMerged
}

func hasWorktree(folder changefolder.Folder) bool {
	return folder.Path != "" && folder.Kind != changefolder.KindPlaceholder
}

func workOf(folder changefolder.Folder) changepayload.Work {
	if folder.Merging {
		return changepayload.WorkMerging
	}
	return changepayload.WorkIdle
}

func unreadable(
	folder changefolder.Folder,
	cause error,
) changepayload.Payload {
	reason := cause.Error()
	return changepayload.Payload{
		Branch:  folder.Branch,
		Files:   []changepayload.File{},
		Threads: map[string]int{},
		Error:   &reason,
	}
}

type reader struct {
	deps Deps
}

func New(deps Deps) Service {
	return &reader{deps: deps}
}
