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
	rows    Rows
}

func New(
	held Switch,
	folders store.Listing,
	rows Rows,
) Locker {
	return toggler{keeper: held, folders: folders, rows: rows}
}

func (s toggler) switched(
	call invocation.Call,
	change func(site.Folder) error,
) error {
	target, err := site.CallFolder(call)
	if err != nil {
		return err
	}
	if target.Kind == scope.KindRepo {
		return change(target)
	}
	stored, listed, err := s.listed(call)
	if err != nil {
		return err
	}
	target.Kind = scope.KindPlaceholder
	if stored.Spec.Path != nil {
		target.Kind = scope.KindWorktree
	}
	if err = change(target); err != nil || !listed {
		return err
	}
	s.rows.Offer(call.SpaceID, stored)
	return nil
}

func (s toggler) listed(call invocation.Call) (
	stored store.Entry,
	found bool,
	err error,
) {
	all, err := s.folders.List(call.SpaceID)
	if err != nil {
		return store.Entry{}, false, fmt.Errorf("lock: list %s: %w", call.SpaceID, err)
	}
	index := slices.IndexFunc(all, func(candidate store.Entry) bool {
		return candidate.Spec.Key == call.FolderKey
	})
	if index < 0 {
		return store.Entry{}, false, nil
	}
	return all[index], true, nil
}
