package extkit

import "context"

const (
	PanelID         = "panel"
	PanelPingAction = "panel.ping"
)

func (s *HarnessSession) PagePing(
	ctx context.Context,
) (
	value string,
	err error,
) {
	return s.Act(ctx, PanelID, HarnessAction{ID: PanelPingAction, Origin: OriginPage})
}
