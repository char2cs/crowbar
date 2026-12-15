package thread

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

func decodeThread(info types.ThreadInfo) Thread {
	return Thread{
		ID:          info.ID,
		SpaceID:     info.SpaceID,
		FolderID:    lift.Pointer(info.FolderID),
		Title:       info.Title,
		Provider:    info.Provider,
		State:       State(info.State.String()),
		LastTurn:    decodeTurn(info.LastTurn),
		PendingMove: lift.KeyPointer(info.PendingMove),
		MoveFailed:  lift.Pointer(info.MoveFailed),
	}
}

func decodeThreads(infos cm.List[types.ThreadInfo]) (decoded []Thread) {
	decoded = make([]Thread, 0, infos.Len())
	for _, info := range infos.Slice() {
		decoded = append(decoded, decodeThread(info))
	}
	return decoded
}

func decodeTurn(turn cm.Option[types.TurnInfo]) *Turn {
	held := turn.Some()
	if held == nil {
		return nil
	}
	return &Turn{ID: held.ID, Status: TurnStatus(held.Status.String()), Text: lift.Pointer(held.Text)}
}
