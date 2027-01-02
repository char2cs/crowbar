package work

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func parts(
	r row.Row,
) bool {
	read, ok := borders()[r.Kind]
	return ok && r.Scope == "" && read(r)
}

func borders() map[row.Kind]func(row.Row) bool {
	return map[row.Kind]func(row.Row) bool{
		row.KindUserMessage:   promptStands,
		row.KindTurnStarted:   promptStarted,
		row.KindPromptSettled: promptStays,
		row.KindMarker:        lineDrawn,
	}
}

func promptStands(
	r row.Row,
) bool {
	body, err := row.DecodeBody[prompt.UserMessage](r)
	return err == nil && body.RequestID == ""
}

func promptStarted(
	r row.Row,
) bool {
	body, err := row.DecodeBody[prompt.Settled](r)
	return err == nil && body.RequestID != ""
}

func promptStays(
	r row.Row,
) bool {
	body, err := row.DecodeBody[prompt.Settled](r)
	return err == nil && (body.Consumed || body.Reason != prompt.ReasonRetracted)
}

func lineDrawn(
	r row.Row,
) bool {
	body, err := row.DecodeBody[marker.Marker](r)
	if err != nil || r.TurnID != "" {
		return false
	}
	switch body.Kind {
	case marker.CompactionEnded, marker.ProviderSwitched, marker.ModelChanged, marker.EffortChanged,
		marker.Unreadable, marker.FromRecord, marker.SessionConflict, marker.Warning:
		return true
	}
	return false
}
