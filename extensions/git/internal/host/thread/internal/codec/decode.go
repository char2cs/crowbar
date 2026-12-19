package codec

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func DecodeThread(info types.ThreadInfo) state.Thread {
	return state.Thread{
		ID:          info.ID,
		SpaceID:     info.SpaceID,
		FolderID:    wit.Pointer(info.FolderID),
		Title:       info.Title,
		Provider:    info.Provider,
		State:       state.State(info.State.String()),
		LastTurn:    decodeTurn(info.LastTurn),
		PendingMove: wit.TextPointer(info.PendingMove),
		MoveFailed:  wit.Pointer(info.MoveFailed),
	}
}

func DecodeThreads(infos cm.List[types.ThreadInfo]) (decoded []state.Thread) {
	decoded = make([]state.Thread, 0, infos.Len())
	for _, info := range infos.Slice() {
		decoded = append(decoded, DecodeThread(info))
	}
	return decoded
}

func decodeTurn(turnValue cm.Option[types.TurnInfo]) *turn.Turn {
	held := turnValue.Some()
	if held == nil {
		return nil
	}
	return &turn.Turn{ID: held.ID, Status: turn.Status(held.Status.String()), Text: wit.Pointer(held.Text)}
}
