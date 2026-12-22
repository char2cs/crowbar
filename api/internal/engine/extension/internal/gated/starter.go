package gated

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	portoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

type starter struct {
	gate  gate.Gate
	start portoperation.Starter
}

func NewStarter(
	through gate.Gate,
	start portoperation.Starter,
) portoperation.Starter {
	return &starter{gate: through, start: start}
}

func (s *starter) Start(
	ctx context.Context,
	owner extension.ID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	threadID thread.ID,
	origin event.Origin,
) (
	id string,
	err error,
) {
	err = s.gate.Write(owner, func() error {
		id, err = s.start.Start(ctx, owner, space, kind, label, folder, threadID, origin)
		return err
	})
	return id, err
}
