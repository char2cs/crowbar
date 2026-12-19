package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

type Detacher interface {
	OnDetach(
		ctx context.Context,
		ent *entry.Entry,
		s *session.Session,
	)
}
