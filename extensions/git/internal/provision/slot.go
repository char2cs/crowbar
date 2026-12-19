package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) Slot(call guest.Call) (
	items []guest.SlotItem,
	err error,
) {
	owner, found := s.owner(call.FolderKey)
	if !found || owner.Kind == KindPlaceholder {
		return nil, nil
	}
	branch, err := s.branchAt(dirOf(owner))
	if err != nil {
		s.deps.Logger.Warn(err.Error())
	}
	return []guest.SlotItem{{Footer: footerFor(branch, call.Params[modeParam])}}, nil
}

func (s *Service) owner(key string) (
	owner Owner,
	found bool,
) {
	if key == "" {
		return Owner{}, false
	}
	return s.deps.Keys.Parse(key)
}

func dirOf(owner Owner) string {
	if owner.Kind == KindRepo {
		return owner.Root
	}
	return owner.Path
}
