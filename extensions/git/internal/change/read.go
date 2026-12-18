package change

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	headRef           = "HEAD"
	prMerged          = "merged"
	noWorktreeRefusal = "This row has no worktree of its own."
)

func (s *Service) Read(req Request) (
	payload Payload,
	err error,
) {
	folder, found, err := s.deps.Folders.Find(req.Space, req.Key)
	if err != nil {
		return Payload{}, fmt.Errorf("changes: find %s: %w", req.Key, err)
	}
	if !found || !hasWorktree(folder) {
		return Payload{}, problem.Refused(noWorktreeRefusal)
	}
	parent, err := s.parentOf(req, folder)
	if err != nil {
		return Payload{}, err
	}
	payload, err = s.compose(folder, parent)
	if err != nil {
		return unreadable(folder, err), nil
	}
	return payload, nil
}

func (s *Service) parentOf(
	req Request,
	folder Folder,
) (
	parent ancestor,
	err error,
) {
	if folder.Kind == KindRepo {
		return ancestor{}, nil
	}
	found, ok, err := s.deps.Folders.OwnedParent(req.Space, req.Key)
	if err != nil {
		return ancestor{}, fmt.Errorf("changes: parent of %s: %w", req.Key, err)
	}
	return ancestor{folder: found, found: ok}, nil
}

func (s *Service) compose(
	folder Folder,
	parent ancestor,
) (
	payload Payload,
	err error,
) {
	read, err := s.gather(folder, parent)
	if err != nil {
		return Payload{}, err
	}
	open := countOpen(read.threads)
	payload = Payload{
		Branch:  read.snap.Branch,
		Parent:  parent.branch(),
		Files:   changedFiles(read.summaries),
		Threads: open.byPath,
	}
	if folder.Kind == KindRepo {
		return payload, nil
	}
	box, err := s.mergeBox(folder, parent, read, open)
	if err != nil {
		return Payload{}, err
	}
	payload.Merge = &box
	return payload, nil
}

func (s *Service) gather(
	folder Folder,
	parent ancestor,
) (
	read facts,
	err error,
) {
	base := parent.base()
	read.snap, err = s.deps.Status.Read(folder.Path, base)
	if err != nil {
		return facts{}, fmt.Errorf("changes: status %s: %w", folder.Key, err)
	}
	point, err := s.deps.Status.ForkPoint(folder.Path, base)
	if err != nil {
		return facts{}, fmt.Errorf("changes: fork point %s: %w", folder.Key, err)
	}
	read.summaries, err = s.deps.Diff.Files(folder.Path, cmp.Or(point.Commit, headRef))
	if err != nil {
		return facts{}, fmt.Errorf("changes: files %s: %w", folder.Key, err)
	}
	read.threads, err = s.deps.Threads.List(folder.Key)
	if err != nil {
		return facts{}, fmt.Errorf("changes: threads %s: %w", folder.Key, err)
	}
	return read, nil
}

func (s *Service) mergeBox(
	folder Folder,
	parent ancestor,
	read facts,
	open openThreads,
) (
	box MergeBox,
	err error,
) {
	strategy, err := s.deps.Strategies.Strategy(folder.Key)
	if err != nil {
		return MergeBox{}, fmt.Errorf("changes: strategy %s: %w", folder.Key, err)
	}
	uncommitted := uncommittedPaths(read.summaries)
	blocked := obstacles{
		files:       len(read.summaries),
		uncommitted: len(uncommitted),
		openThreads: open.total,
		conflicted:  len(read.snap.Conflicts) > 0,
		parent:      parent,
	}
	return MergeBox{
		Parent:      parent.branch(),
		Merged:      s.merged(folder),
		Strategy:    strategy,
		Blocked:     blocked.reason(),
		Uncommitted: uncommitted,
		Work:        workOf(folder),
	}, nil
}

func (s *Service) merged(folder Folder) bool {
	state, err := s.deps.Pulls.PollOnView(folder.Path, folder.Branch)
	if err != nil {
		s.deps.Logger.Warn(fmt.Sprintf("changes: pull request of %s (continuing): %v", folder.Key, err))
		return false
	}
	return state.PR != nil && state.PR.Status == prMerged
}

func hasWorktree(folder Folder) bool {
	return folder.Path != "" && folder.Kind != KindPlaceholder
}

func workOf(folder Folder) Work {
	if folder.Merging {
		return WorkMerging
	}
	return WorkIdle
}

func unreadable(
	folder Folder,
	cause error,
) Payload {
	reason := cause.Error()
	return Payload{
		Branch:  folder.Branch,
		Files:   []File{},
		Threads: map[string]int{},
		Error:   &reason,
	}
}
