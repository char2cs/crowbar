package thread

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func decodeThread(info types.ThreadInfo) Thread {
	return Thread{
		ID:          info.ID,
		SpaceID:     info.SpaceID,
		FolderID:    pointer(info.FolderID),
		Title:       info.Title,
		Provider:    info.Provider,
		State:       State(info.State.String()),
		LastTurn:    decodeTurn(info.LastTurn),
		PendingMove: keyPointer(info.PendingMove),
		MoveFailed:  pointer(info.MoveFailed),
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
	return &Turn{ID: held.ID, Status: TurnStatus(held.Status.String()), Text: pointer(held.Text)}
}

func pointer(option cm.Option[string]) *string {
	held := option.Some()
	if held == nil {
		return nil
	}
	copied := *held
	return &copied
}

func keyPointer(option cm.Option[types.FolderKey]) *string {
	held := option.Some()
	if held == nil {
		return nil
	}
	key := string(*held)
	return &key
}
