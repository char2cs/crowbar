package discard

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardplan "github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	discardrisk "github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/submission"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	domainanswer "github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *discarding) WorkAtRisk(req request.CountRequest) (
	total discardrisk.Risk,
	err error,
) {
	all, err := s.listAll(req.Space)
	if err != nil {
		return discardrisk.Risk{}, err
	}
	target, err := discardplan.Find(all, req.Key)
	if err != nil {
		return discardrisk.Risk{}, err
	}
	risks, err := s.risksOf(all, target, req)
	if err != nil {
		return discardrisk.Risk{}, err
	}
	return fault.WorkAtRiskError{Risks: risks}.Total(), nil
}

func (s *discarding) risksOf(
	all []tree.Folder,
	target tree.Folder,
	req request.CountRequest,
) (
	risks []discardrisk.BranchRisk,
	err error,
) {
	tds, err := s.countedTeardowns(all, target, req)
	if err != nil {
		return nil, err
	}
	return s.assess(tds)
}

func (s *discarding) countedTeardowns(
	all []tree.Folder,
	target tree.Folder,
	req request.CountRequest,
) (
	tds []discardplan.Teardown,
	err error,
) {
	if target.Kind == tree.KindRepo {
		_, tds, err = s.repoTeardowns(all, target)
		return tds, err
	}
	p, err := discardplan.DiscardPlan(all, req.Key)
	if err != nil {
		return nil, err
	}
	return s.teardowns(p.Doomed, request.Request{Key: req.Key, DropBranch: req.DropBranch}.DropKey())
}

func (s *discarding) Answer(req request.CountRequest) (
	answer discardrisk.Answer,
	err error,
) {
	all, err := s.listAll(req.Space)
	if err != nil {
		return discardrisk.Answer{}, err
	}
	target, err := discardplan.Find(all, req.Key)
	if err != nil {
		return discardrisk.Answer{}, err
	}
	tds, err := s.countedTeardowns(all, target, req)
	if err != nil {
		return discardrisk.Answer{}, err
	}
	risks, err := s.assess(tds)
	if err != nil {
		return discardrisk.Answer{}, err
	}
	threads, err := s.doomedThreads(target, tds)
	if err != nil {
		return discardrisk.Answer{}, err
	}
	isDefault, err := s.isDefaultBranch(target)
	if err != nil {
		return discardrisk.Answer{}, err
	}
	total := fault.WorkAtRiskError{Risks: risks}.Total()
	return discardrisk.Answer{
		Label:            target.Label,
		Branch:           target.Branch,
		DefaultBranch:    isDefault,
		UncommittedFiles: total.UncommittedFiles,
		UnmergedCommits:  total.UnmergedCommits,
		Branches:         risks,
		Threads:          threads,
	}, nil
}

func (s *discarding) doomedThreads(
	target tree.Folder,
	tds []discardplan.Teardown,
) (
	count int,
	err error,
) {
	if target.Kind != tree.KindRepo {
		return 0, nil
	}
	keys := []string{target.Key}
	for _, td := range tds {
		keys = append(keys, td.Folder.Key)
	}
	for _, key := range keys {
		threads, err := s.deps.Threads.List(key)
		if err != nil {
			return 0, fmt.Errorf("discard: list threads of %s: %w", key, err)
		}
		count += len(threads)
	}
	return count, nil
}

func (s *discarding) isDefaultBranch(folder tree.Folder) (
	isDefault bool,
	err error,
) {
	if folder.Branch == "" {
		return false, nil
	}
	defaultBranch, err := s.deps.Repos.DefaultBranch(folder.Root)
	if err != nil {
		return false, fmt.Errorf("discard: default branch of %s: %w", folder.Root, err)
	}
	return folder.Branch == defaultBranch, nil
}

func (s *discarding) assess(tds []discardplan.Teardown) (
	risks []discardrisk.BranchRisk,
	err error,
) {
	risks = []discardrisk.BranchRisk{}
	for _, td := range tds {
		risk, err := s.assessOne(td)
		if err != nil {
			return nil, err
		}
		if risk.Lost() {
			risks = append(risks, discardrisk.BranchRisk{Branch: td.Folder.Branch, Risk: risk})
		}
	}
	return risks, nil
}

func (s *discarding) assessOne(td discardplan.Teardown) (
	risk discardrisk.Risk,
	err error,
) {
	if !td.Checks() {
		return discardrisk.Risk{}, nil
	}
	risk, err = s.deps.Risks.Assess(discardrisk.Query{
		Repo:       td.Folder.Root,
		Worktree:   td.Owned,
		DropBranch: td.Drop,
	})
	if err != nil {
		return discardrisk.Risk{}, fmt.Errorf("discard: work at risk of %s: %w", td.Folder.Key, err)
	}
	return risk, nil
}

func (s *discarding) refuseLoss(tds []discardplan.Teardown) error {
	risks, err := s.assess(tds)
	if err != nil {
		return err
	}
	if len(risks) > 0 {
		return fault.WorkAtRiskError{Risks: risks}
	}
	return nil
}

func (s *discarding) workAtRiskAction(
	call invocation.Call,
	raw string,
) (
	result domainanswer.ActionResult,
	err error,
) {
	values, err := submission.DecodeValues[submission.FolderValues](raw)
	if err != nil {
		return domainanswer.ActionResult{}, err
	}
	answer, err := s.Answer(request.CountRequest{
		Space:      call.SpaceID,
		Key:        ownedKey(call),
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return domainanswer.ActionResult{}, fault.ActionError(err)
	}
	return encoded(answer)
}

func (s *discarding) folderLabelAction(
	call invocation.Call,
	_ string,
) (
	result domainanswer.ActionResult,
	err error,
) {
	label, err := s.Label(call.SpaceID, ownedKey(call))
	if err != nil {
		return domainanswer.ActionResult{}, fault.ActionError(err)
	}
	return encoded(label)
}

func encoded(value any) (
	result domainanswer.ActionResult,
	err error,
) {
	reply, err := submission.EncodeValue(value)
	if err != nil {
		return domainanswer.ActionResult{}, err
	}
	return domainanswer.ActionResult{Value: reply}, nil
}

func (s *discarding) Label(
	space string,
	key string,
) (
	label string,
	err error,
) {
	all, err := s.listAll(space)
	if err != nil {
		return "", err
	}
	folder, err := discardplan.Find(all, key)
	if err != nil {
		return "", err
	}
	return folder.Label, nil
}
