package preview

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
)

func (s *previewer) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	owner, found, err := s.rows.OwnerAt(call.SpaceID, call.FolderKey)
	if err != nil {
		return nil, err
	}
	if !found || owner.Kind == lineage.KindPlaceholder {
		return nil, nil
	}
	branch, err := s.builder.BranchAt(setup.DirOf(owner))
	if err != nil {
		s.logger.Warn(err.Error())
	}
	return []slot.Item{{Footer: FooterFor(branch, call.Params[ModeParam])}}, nil
}

type previewer struct {
	rows    setup.Rows
	logger  port.Logger
	builder craft.Builder
}

func New(
	rows setup.Rows,
	logger port.Logger,
	builder craft.Builder,
) Slotter {
	return &previewer{rows: rows, logger: logger, builder: builder}
}
