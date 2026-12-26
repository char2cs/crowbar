package codec

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"
)

func DecodeThread(
	release handover.Release,
	info types.ThreadInfo,
) state.Thread {
	return state.Thread{
		ID:          handover.Text(release, info.ID),
		SpaceID:     handover.Text(release, info.SpaceID),
		FolderID:    handover.Optional(release, info.FolderID),
		Title:       handover.Text(release, info.Title),
		Provider:    handover.Text(release, info.Provider),
		State:       state.State(info.State.String()),
		LastTurn:    decodeTurn(release, info.LastTurn),
		PendingMove: handover.Optional(release, info.PendingMove),
		MoveFailed:  handover.Optional(release, info.MoveFailed),
	}
}

func DecodeThreads(
	release handover.Release,
	infos cm.List[types.ThreadInfo],
) []state.Thread {
	return handover.Records(release, infos, DecodeThread)
}

func decodeTurn(
	release handover.Release,
	turnValue cm.Option[types.TurnInfo],
) *turn.Turn {
	held := turnValue.Some()
	if held == nil {
		return nil
	}
	return &turn.Turn{ID: handover.Text(release, held.ID), Status: turn.Status(held.Status.String()), Text: handover.Optional(release, held.Text)}
}
