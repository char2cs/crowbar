package folder

import (
	"errors"
	"fmt"
	"path"
	"strings"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	eventSpaceOpened       = "space.opened"
	eventExtensionActive   = "extension.activated"
	eventPermissionGranted = "permission.granted"
	eventFsChanged         = "fs.changed"
	eventSettingChanged    = "setting.changed"

	gitDir       = ".git/"
	headsDir     = "refs/heads/"
	worktreesDir = "worktrees/"
)

func (s *reconciliation) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		eventSpaceOpened:       s.reopened,
		eventExtensionActive:   s.reopened,
		eventPermissionGranted: s.reopened,
		eventFsChanged:         s.signalled,
		eventSettingChanged:    s.configured,
	}
}

func (s *reconciliation) reopened(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" {
		return problem.Invalid("event carries no space")
	}
	return errors.Join(s.Reconcile(call.SpaceID), s.refreshRepos(call.SpaceID))
}

func (s *reconciliation) configured(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" {
		return problem.Invalid("event carries no space")
	}
	return s.refreshRepos(call.SpaceID)
}

func (s *reconciliation) signalled(
	call invocation.Call,
	event invocation.Event,
) error {
	if call.SpaceID == "" || call.FolderKey == "" {
		return problem.Invalid("event carries no space or folder")
	}
	var signal struct {
		Path string `json:"path"`
	}
	if event.Payload != "" {
		if err := codec.DecodeJSON([]byte(event.Payload), &signal); err != nil {
			return fmt.Errorf("folder: %s payload: %w", eventFsChanged, err)
		}
	}
	if scratch(signal.Path) {
		return nil
	}
	return s.refresh(call.SpaceID, call.FolderKey, signal.Path)
}

func scratch(changed string) bool {
	inside, found := strings.CutPrefix(changed, gitDir)
	return found && (strings.HasSuffix(inside, ".lock") || path.Base(inside) == "FETCH_HEAD")
}

func (s *reconciliation) reached(
	changed string,
	targets []folderowner.Member,
	worktrees []repo.Worktree,
) []folderowner.Member {
	source := targets[0]
	if changed == "" || source.Owner.Kind != folderowner.KindRepo {
		return targets
	}
	inside, internal := strings.CutPrefix(changed, gitDir)
	switch {
	case !internal:
		return holding(targets, path.Join(source.Owner.Root, changed))
	case inside == "index":
		return targets[:1]
	case strings.HasPrefix(inside, headsDir):
		return onBranch(targets, worktrees, strings.TrimPrefix(inside, headsDir))
	case strings.HasPrefix(inside, worktreesDir):
		name, _, _ := strings.Cut(strings.TrimPrefix(inside, worktreesDir), "/")
		return s.checkedOut(targets, name)
	default:
		return targets
	}
}

func holding(
	targets []folderowner.Member,
	file string,
) []folderowner.Member {
	reached := targets[:1:1]
	for _, target := range targets[1:] {
		if root, placed := pathOf(target); placed && strings.HasPrefix(file, root+"/") {
			reached = append(reached, target)
		}
	}
	return reached
}

func (s *reconciliation) checkedOut(
	targets []folderowner.Member,
	name string,
) []folderowner.Member {
	link, err := s.deps.Files.ReadFile(path.Join(targets[0].Owner.Root, gitDir, worktreesDir, name, "gitdir"))
	if err != nil {
		return targets
	}
	checkout, found := strings.CutSuffix(strings.TrimSpace(string(link)), "/.git")
	if !found || !path.IsAbs(checkout) {
		return targets
	}
	moved := map[string]bool{}
	for _, target := range targets[1:] {
		if root, placed := pathOf(target); placed && root == checkout {
			moved[target.Spec.Key] = true
		}
	}
	reached := targets[:1:1]
	for _, target := range targets[1:] {
		below := target.Spec.Parent != nil && moved[*target.Spec.Parent]
		if moved[target.Spec.Key] || below {
			reached = append(reached, target)
		}
	}
	return reached
}

func onBranch(
	targets []folderowner.Member,
	worktrees []repo.Worktree,
	ref string,
) []folderowner.Member {
	branches := map[string]string{}
	for _, listed := range worktrees {
		branches[listed.Path] = listed.Branch
	}
	moved := func(member folderowner.Member) bool {
		branch, known := member.Owner.Branch, member.Owner.Kind == folderowner.KindPlaceholder
		if root, placed := pathOf(member); placed && !known {
			branch, known = branches[root]
		}
		return !known || branch == ref || strings.HasPrefix(branch, ref+"/")
	}
	held := map[string]folderowner.Member{}
	for _, target := range targets {
		held[target.Spec.Key] = target
	}
	reached := targets[:1:1]
	for _, target := range targets[1:] {
		below := false
		if target.Spec.Parent != nil {
			parent, found := held[*target.Spec.Parent]
			below = found && moved(parent)
		}
		if below || moved(target) {
			reached = append(reached, target)
		}
	}
	return reached
}

func (s *reconciliation) refreshRepos(space string) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	var failures []error
	for _, member := range membersOf(members, folderowner.KindRepo) {
		failures = append(failures, s.Refresh(space, member.Spec.Key))
	}
	return errors.Join(failures...)
}
