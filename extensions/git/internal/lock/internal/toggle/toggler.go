package toggle

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type toggler struct {
	keeper  Switch
	folders store.Listing
}

func (s toggler) target(call invocation.Call) (
	target site.Folder,
	err error,
) {
	target, err = site.CallFolder(call)
	if err != nil || target.Kind == scope.KindRepo {
		return target, err
	}
	placed, err := s.placed(call)
	if err != nil {
		return site.Folder{}, err
	}
	target.Kind = scope.KindPlaceholder
	if placed {
		target.Kind = scope.KindWorktree
	}
	return target, nil
}

func (s toggler) placed(call invocation.Call) (
	placed bool,
	err error,
) {
	listed, err := s.folders.List(call.SpaceID)
	if err != nil {
		return false, fmt.Errorf("lock: list %s: %w", call.SpaceID, err)
	}
	return slices.ContainsFunc(listed, func(candidate store.Entry) bool {
		return candidate.Spec.Key == call.FolderKey && candidate.Spec.Path != nil
	}), nil
}
