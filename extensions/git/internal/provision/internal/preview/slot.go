package preview

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/panel"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

func (s *slotter) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	owner, found := s.session.Owner(call.FolderKey)
	if !found || owner.Kind == lineage.KindPlaceholder {
		return nil, nil
	}
	branch, err := s.builder.BranchAt(setup.DirOf(owner))
	if err != nil {
		s.session.Deps.Logger.Warn(err.Error())
	}
	return []slot.Item{{Footer: panel.FooterFor(branch, call.Params[panel.ModeParam])}}, nil
}

type slotter struct {
	session *setup.Session
	builder craft.Builder
}

func New(
	session *setup.Session,
	builder craft.Builder,
) Slotter {
	return &slotter{session: session, builder: builder}
}
