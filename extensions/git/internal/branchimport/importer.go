package branchimport

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
)

const (
	reasonNoRepository    = "this row is not in a repository"
	reasonNoPendingThread = "an import needs a pending thread"
	reasonDefaultBranch   = "%s is the repository's default branch"
	reasonImported        = "%s is already imported"
)

func (s *importer) Import(
	call invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	t, err := s.targetOf(call, request.Branch)
	if err != nil {
		return "", err
	}
	stored, buildErr := s.settle(t)
	lockErr := s.lockRequested(call.SpaceID, request, stored)
	if buildErr != nil {
		s.warn(lockErr)
		return "", buildErr
	}
	if lockErr != nil {
		return "", lockErr
	}
	return t.Key, nil
}

func (s *importer) targetOf(
	call invocation.Call,
	branch string,
) (
	t plan.Target,
	err error,
) {
	owner, owned := folderowner.ParseKey(call.FolderKey)
	if !owned {
		return plan.Target{}, problem.Invalid(reasonNoRepository)
	}
	if call.PendingThreadID == "" {
		return plan.Target{}, problem.Invalid(reasonNoPendingThread)
	}
	defaultBranch := s.deps.Defaults.DefaultBranch(owner.Root)
	if branch == defaultBranch {
		return plan.Target{}, problem.Invalid(fmt.Sprintf(reasonDefaultBranch, branch))
	}
	known, err := s.rosterOf(call.SpaceID, owner.Root)
	if err != nil {
		return plan.Target{}, err
	}
	if known.Unplaced(owner, call.FolderKey) {
		return plan.Target{}, problem.Invalid(reasonNoRepository)
	}
	path, err := s.allocate(call.SpaceID, branch)
	if err != nil {
		return plan.Target{}, err
	}
	t = plan.Target{
		Call:          call,
		Repo:          owner.Root,
		Branch:        branch,
		Path:          path,
		Key:           folderowner.WorktreeKey(owner.Root, path),
		DefaultBranch: defaultBranch,
		Roster:        known,
	}
	if holder, taken := known.ByBranch[branch]; taken && holder != t.Key {
		return plan.Target{}, problem.Refused(fmt.Sprintf(reasonImported, branch))
	}
	return t, nil
}

func (s *importer) settle(t plan.Target) (
	stored store.Entry,
	err error,
) {
	prior := t.Roster.ByKey[t.Key]
	if prior.Spec.State.Phase == record.PhaseReady {
		return prior, nil
	}
	nested := s.nest(t)
	thread := t.Call.PendingThreadID
	return s.provisionBranch(t.Attempt(t.Branch, t.Path, nested.ParentOf(t.Branch), &thread))
}

func (s *importer) lockRequested(
	space string,
	request intake.ImportRequest,
	stored store.Entry,
) error {
	if !request.Lock || stored.ID == "" {
		return nil
	}
	err := s.deps.Locks.Lock(site.Folder{ID: stored.ID, Owner: stored.Spec.Key, Kind: scope.KindWorktree})
	s.deps.Rows.Offer(space, stored)
	if err != nil {
		return fmt.Errorf("branchimport: lock %s: %w", stored.Spec.Key, err)
	}
	return nil
}

func (s *importer) allocate(
	space string,
	branch string,
) (
	path string,
	err error,
) {
	path, err = s.deps.Allocator.AllocatePath(space, hintOf(branch))
	if err != nil {
		return "", fmt.Errorf("branchimport: allocate path: %w", err)
	}
	return path, nil
}

func hintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}

func (s *importer) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("branchimport: " + err.Error())
}

func (s *importer) rosterOf(
	space string,
	repo string,
) (
	found plan.Roster,
	err error,
) {
	listed, err := s.deps.Listing.List(space)
	if err != nil {
		return plan.Roster{}, fmt.Errorf("branchimport: list %s: %w", space, err)
	}
	found = plan.Roster{ByBranch: map[string]string{}, ByKey: map[string]store.Entry{}}
	for _, stored := range listed {
		owner, owned := folderowner.ParsePlaced(stored.Spec.Key, pathText(stored.Spec.Path))
		if owned && owner.Root == repo {
			found.Add(owner, stored)
		}
	}
	return found, nil
}

func pathText(path *string) string {
	if path == nil {
		return ""
	}
	return *path
}

func (s *importer) nest(t plan.Target) (nested plan.Nesting) {
	nested = plan.Nesting{
		Base:     s.pullBases(t.Repo),
		Roster:   t.Roster,
		Created:  map[string]string{},
		Fallback: t.Call.FolderKey,
	}
	imported := func(branch string) bool {
		_, found := t.Roster.ByBranch[branch]
		return found
	}
	for _, ancestor := range plan.AncestorsOf(t.Branch, t.DefaultBranch, nested.Base, imported) {
		if key := s.importAncestor(t, nested, ancestor); key != "" {
			nested.Created[ancestor] = key
		}
	}
	return nested
}

func (s *importer) importAncestor(
	t plan.Target,
	nested plan.Nesting,
	branch string,
) string {
	path, err := s.allocate(t.Call.SpaceID, branch)
	if err != nil {
		s.warn(err)
		return ""
	}
	stored, err := s.provisionBranch(t.Attempt(branch, path, nested.ParentOf(branch), nil))
	s.warn(err)
	if stored.ID == "" {
		return ""
	}
	s.warn(s.mint(t.Call.SpaceID, stored))
	return stored.Spec.Key
}

func (s *importer) pullBases(repo string) (base map[string]string) {
	base = map[string]string{}
	for _, link := range s.deps.Forge.OpenPullRequests(repo) {
		if link.Head != "" && link.Base != "" {
			base[link.Head] = link.Base
		}
	}
	return base
}

type importer struct {
	deps Deps
}

func New(deps Deps) Service {
	return &importer{deps: deps}
}
