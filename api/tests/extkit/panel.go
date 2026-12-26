package extkit

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

const (
	PanelID         = "panel"
	PanelPingAction = "panel.ping"
)

func PagePing(
	ctx context.Context,
	s *session.Session,
) (
	value string,
	err error,
) {
	return s.Act(ctx, PanelID, session.Action{ID: PanelPingAction, Origin: session.OriginPage})
}
