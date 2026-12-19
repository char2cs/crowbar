package preview

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/panel"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

func (s *Slotter) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	owner, found := s.Owner(call.FolderKey)
	if !found || owner.Kind == lineage.KindPlaceholder {
		return nil, nil
	}
	branch, err := s.BranchAt(setup.DirOf(owner))
	if err != nil {
		s.Deps.Logger.Warn(err.Error())
	}
	return []slot.Item{{Footer: panel.FooterFor(branch, call.Params[panel.ModeParam])}}, nil
}
