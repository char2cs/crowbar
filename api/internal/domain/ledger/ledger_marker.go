package ledger

import "slices"

const (
	MarkerSessionChanged    = "session_changed"
	MarkerSessionConflict   = "session_conflict"
	MarkerDeadLetter        = "dead_letter"
	MarkerCompactionStarted = "compaction_started"
	MarkerCompactionEnded   = "compaction_ended"
	MarkerStopped           = "stopped"
	MarkerProviderSwitched  = "provider_switched"
	MarkerModelChanged      = "model_changed"
	MarkerEffortChanged     = "effort_changed"
	MarkerNotification      = "notification"
	MarkerWarning           = "warning"
	MarkerUnreadable        = "legacy_unreadable"
	MarkerFromRecord        = "from_record"
)

func isMarkerKind(kind string) bool {
	return slices.Contains([]string{
		MarkerSessionChanged, MarkerSessionConflict, MarkerDeadLetter, MarkerCompactionStarted, MarkerCompactionEnded,
		MarkerStopped, MarkerProviderSwitched, MarkerModelChanged, MarkerEffortChanged, MarkerNotification, MarkerWarning,
		MarkerUnreadable, MarkerFromRecord,
	}, kind)
}

func (s State) CompactionIn(turnID string) bool {
	return s.keys.compaction.open && turnID != "" && s.keys.compaction.turnID == turnID
}

func (s State) Compaction() (
	open bool,
	providerTurnID string,
) {
	return s.keys.compaction.open, s.keys.compaction.providerTurnID
}

func (s *State) applyMarker(r Row) {
	body, err := DecodeBody[Marker](r)
	if err != nil {
		return
	}
	switch body.Kind {
	case MarkerCompactionStarted:
		s.keys.compaction = compaction{
			open: true, providerTurnID: body.ProviderTurnID, turnID: r.TurnID, runnerID: s.live.RunnerID, detail: body.Detail,
		}
	case MarkerCompactionEnded:
		s.keys.compaction.open = false
		if body.ProviderTurnID != "" && body.ProviderTurnID == s.keys.compaction.providerTurnID {
			s.keys.compaction.providerTurnID = ""
		}
	}
}

func (s State) CompactionEndedBefore(next Row) (
	[]Row,
	error,
) {
	if !s.keys.compaction.outlivedBy(next) {
		return nil, nil
	}
	return EndCompaction(s)
}

func EndCompaction(st State) (
	[]Row,
	error,
) {
	if !st.keys.compaction.open {
		return nil, nil
	}
	r, err := NewRow(KindMarker, "", "", Marker{Kind: MarkerCompactionEnded, Detail: st.keys.compaction.detail})
	return []Row{r}, err
}

func (c compaction) outlivedBy(next Row) bool {
	switch {
	case next.Kind == KindRunnerStarted:
		return true
	case next.Kind == KindRunnerExited:
		body, err := DecodeBody[RunnerExited](next)
		return err == nil && body.RunnerID == c.runnerID
	case next.Kind == KindTurnStarted && next.Scope == "":
		body, err := DecodeBody[TurnStarted](next)
		return err == nil && (c.providerTurnID == "" || body.ProviderTurnID != c.providerTurnID)
	}
	return false
}
