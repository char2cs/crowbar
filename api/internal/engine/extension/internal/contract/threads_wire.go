package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func importResult[O any](
	ok O,
	err error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	if err != nil {
		return brokerFailed[O](err)
	}
	return succeeded(ok)
}

func modelThreadSpec(
	wired wittypes.ThreadSpec,
) (
	spec model.ThreadSpec,
) {
	return model.ThreadSpec{
		SpaceID:  wired.SpaceId,
		Folder:   model.FolderKey(wired.Folder),
		Prompt:   text(wired.Prompt),
		Provider: text(wired.Provider),
	}
}

func wireThread(
	info model.ThreadInfo,
) (
	wired wittypes.ThreadInfo,
) {
	return wittypes.ThreadInfo{
		Id:          info.ID.String(),
		SpaceId:     info.SpaceID,
		FolderId:    optional(info.FolderID),
		Title:       info.Title,
		Provider:    info.Provider,
		State:       wireThreadState(info.State),
		LastTurn:    wireTurn(info.LastTurn),
		PendingMove: optional(info.PendingMove),
		MoveFailed:  optional(info.MoveFailed),
	}
}

func wireThreads(
	infos []model.ThreadInfo,
) (
	wired []wittypes.ThreadInfo,
) {
	wired = make([]wittypes.ThreadInfo, 0, len(infos))
	for _, info := range infos {
		wired = append(wired, wireThread(info))
	}
	return wired
}

func wireThreadState(
	state model.ThreadState,
) (
	wired wittypes.ThreadState,
) {
	switch state {
	case model.ThreadPending:
		return wittypes.ThreadStatePending
	case model.ThreadReady:
		return wittypes.ThreadStateReady
	case model.ThreadRunning:
		return wittypes.ThreadStateRunning
	case model.ThreadFailed:
		return wittypes.ThreadStateFailed
	}
	return wittypes.ThreadStatePending
}

func wireTurn(
	turn *model.TurnInfo,
) (
	wired *wittypes.TurnInfo,
) {
	if turn == nil {
		return nil
	}
	return &wittypes.TurnInfo{Id: turn.ID, Status: wireTurnStatus(turn.Status), Text: optional(turn.Text)}
}

func wireTurnStatus(
	status model.TurnStatus,
) (
	wired wittypes.TurnStatus,
) {
	switch status {
	case model.TurnRunning:
		return wittypes.TurnStatusRunning
	case model.TurnDone:
		return wittypes.TurnStatusDone
	case model.TurnFailed:
		return wittypes.TurnStatusFailed
	case model.TurnCancelled:
		return wittypes.TurnStatusCancelled
	}
	return wittypes.TurnStatusRunning
}
