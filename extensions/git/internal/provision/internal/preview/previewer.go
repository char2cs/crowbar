package preview

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/panel"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

func (s *previewer) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	owner, found := setup.OwnerOf(s.keys, call.FolderKey)
	if !found || owner.Kind == lineage.KindPlaceholder {
		return nil, nil
	}
	branch, err := s.builder.BranchAt(setup.DirOf(owner))
	if err != nil {
		s.logger.Warn(err.Error())
	}
	return []slot.Item{{Footer: panel.FooterFor(branch, call.Params[panel.ModeParam])}}, nil
}

type previewer struct {
	keys    lineage.Keys
	logger  port.Logger
	builder craft.Builder
}

func New(
	keys lineage.Keys,
	logger port.Logger,
	builder craft.Builder,
) Slotter {
	return &previewer{keys: keys, logger: logger, builder: builder}
}
