package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
)

type Detacher interface {
	OnDetach(
		ctx context.Context,
		ent *entry.Entry,
		s *session.Session,
	)
}
