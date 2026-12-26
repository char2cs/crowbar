package toggle

import (
	"fmt"
	"slices"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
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
	placed, _ := folderowner.ParsePlaced(call.FolderKey, record.PathText(stored.Spec.Path))
	target.Kind = scope.Kind(placed.Kind)
	if !listed {
		target.Kind = scope.KindPlaceholder
	}
	err = change(target)
	if listed {
		s.rows.Offer(call.SpaceID, stored)
	}
	return err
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
