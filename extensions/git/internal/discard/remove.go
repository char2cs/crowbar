package discard

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardplan "github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

func (s *discarding) Remove(req request.RepoRequest) error {
	all, repo, err := s.folderOf(req)
	if err != nil {
		return err
	}
	if repo.Kind != tree.KindRepo {
		return nil
	}
	if err = refuseBusy(all); err != nil {
		return err
	}
	if req.Consent != request.ConsentDiscard {
		if err = s.refuseSpaceLoss(req.Space, all); err != nil {
			return err
		}
	}
	_, tds, err := s.repoTeardowns(all, repo)
	if err != nil {
		return err
	}
	return s.removeRepo(req.Space, repo, tds)
}

func (s *discarding) refuseSpaceLoss(
	space string,
	all []tree.Folder,
) error {
	tds, err := s.spaceTeardowns(space, all)
	if err != nil {
		return err
	}
	return s.refuseLoss(tds)
}

func (s *discarding) removeAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	return removal(call, s.Remove)
}

func (s *discarding) removeDoneAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	return removal(call, s.RemoveDone)
}

func removal(
	call invocation.Call,
	run func(request.RepoRequest) error,
) (
	result answer.ActionResult,
	err error,
) {
	err = run(request.RepoRequest{
		Space:   call.SpaceID,
		Key:     ownedKey(call),
		Consent: request.Consent(call.Consent),
	})
	if err != nil {
		return answer.ActionResult{}, fault.ActionError(err)
	}
	return answer.ActionResult{}, nil
}

func (s *discarding) RemoveDone(req request.RepoRequest) error {
	all, repo, err := s.repoOf(req)
	if err != nil {
		return err
	}
	p, tds, err := s.repoTeardowns(all, repo)
	if err != nil {
		return err
	}
	if err = s.refuseWorking(p.Scope); err != nil {
		return err
	}
	if err = refuseBusy(p.Scope); err != nil {
		return err
	}
	if req.Consent != request.ConsentDiscard {
		if err = s.refuseRepoLoss(req.Space, repo, tds); err != nil {
			return err
		}
	}
	return s.removeRepo(req.Space, repo, tds)
}

func (s *discarding) refuseRepoLoss(
	space string,
	repo tree.Folder,
	tds []discardplan.Teardown,
) error {
	strays, err := s.strays(space, repo.Root)
	if err != nil {
		return err
	}
	return s.refuseLoss(slices.Concat(tds, strays))
}

func (s *discarding) removeRepo(
	space string,
	repo tree.Folder,
	tds []discardplan.Teardown,
) error {
	for _, td := range tds {
		if err := s.tearDown(space, td); err != nil {
			return err
		}
	}
	if err := s.dropStrays(space, repo.Root); err != nil {
		return err
	}
	if err := s.deleteThreads(repo.Key); err != nil {
		return err
	}
	if err := s.deps.Folders.Remove(space, repo.Key); err != nil {
		return fmt.Errorf("discard: remove %s: %w", repo.Key, err)
	}
	return nil
}

func (s *discarding) folderOf(req request.RepoRequest) (
	all []tree.Folder,
	held tree.Folder,
	err error,
) {
	all, err = s.listAll(req.Space)
	if err != nil {
		return nil, tree.Folder{}, err
	}
	held, err = discardplan.Find(all, req.Key)
	if err != nil {
		return nil, tree.Folder{}, err
	}
	return all, held, nil
}

func (s *discarding) repoOf(req request.RepoRequest) (
	all []tree.Folder,
	repo tree.Folder,
	err error,
) {
	all, repo, err = s.folderOf(req)
	if err != nil {
		return nil, tree.Folder{}, err
	}
	if repo.Kind != tree.KindRepo {
		return nil, tree.Folder{}, fault.RefusedError{Key: req.Key, Reason: "not a repository"}
	}
	return all, repo, nil
}

func (s *discarding) repoTeardowns(
	all []tree.Folder,
	repo tree.Folder,
) (
	p discardplan.Plan,
	tds []discardplan.Teardown,
	err error,
) {
	p = discardplan.RepoPlan(all, repo)
	tds, err = s.teardowns(p.Doomed, "")
	return p, tds, err
}

func (s *discarding) spaceTeardowns(
	space string,
	all []tree.Folder,
) (
	tds []discardplan.Teardown,
	err error,
) {
	for _, repo := range all {
		if repo.Kind != tree.KindRepo {
			continue
		}
		found, err := s.withStrays(space, all, repo)
		if err != nil {
			return nil, err
		}
		tds = slices.Concat(tds, found)
	}
	return tds, nil
}

func (s *discarding) withStrays(
	space string,
	all []tree.Folder,
	repo tree.Folder,
) (
	tds []discardplan.Teardown,
	err error,
) {
	_, found, err := s.repoTeardowns(all, repo)
	if err != nil {
		return nil, err
	}
	strays, err := s.strays(space, repo.Root)
	if err != nil {
		return nil, err
	}
	return slices.Concat(found, strays), nil
}

func (s *discarding) reparentSurvivors(
	space string,
	p discardplan.Plan,
) error {
	doomed := map[string]tree.Folder{}
	for _, folder := range p.Doomed {
		doomed[folder.Key] = folder
	}
	for _, survivor := range p.Survivors {
		if _, hit := doomed[survivor.Parent]; !hit {
			continue
		}
		parent := nearestKept(doomed, survivor.Parent)
		if err := s.deps.Folders.Reparent(space, survivor.Key, parent); err != nil {
			return fmt.Errorf("discard: reparent %s: %w", survivor.Key, err)
		}
	}
	return nil
}

func nearestKept(
	doomed map[string]tree.Folder,
	parent string,
) string {
	for {
		folder, gone := doomed[parent]
		if !gone {
			return parent
		}
		parent = folder.Parent
	}
}
