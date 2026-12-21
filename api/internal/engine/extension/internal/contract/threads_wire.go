package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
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
		return outcome.BrokerFailed[O](err)
	}
	return outcome.Succeeded(ok)
}

func modelThreadSpec(
	wired wittypes.ThreadSpec,
) (
	spec threadview.ThreadSpec,
) {
	return threadview.ThreadSpec{
		SpaceID:  wired.SpaceId,
		Folder:   model.FolderKey(wired.Folder),
		Prompt:   text(wired.Prompt),
		Provider: text(wired.Provider),
	}
}

func wireThread(
	info threadview.ThreadInfo,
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
	infos []threadview.ThreadInfo,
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
	state threadview.ThreadState,
) (
	wired wittypes.ThreadState,
) {
	switch state {
	case threadview.ThreadPending:
		return wittypes.ThreadStatePending
	case threadview.ThreadReady:
		return wittypes.ThreadStateReady
	case threadview.ThreadRunning:
		return wittypes.ThreadStateRunning
	case threadview.ThreadFailed:
		return wittypes.ThreadStateFailed
	}
	return wittypes.ThreadStatePending
}

func wireTurn(
	turn *threadview.TurnInfo,
) (
	wired *wittypes.TurnInfo,
) {
	if turn == nil {
		return nil
	}
	return &wittypes.TurnInfo{Id: turn.ID, Status: wireTurnStatus(turn.Status), Text: optional(turn.Text)}
}

func wireTurnStatus(
	status threadview.TurnStatus,
) (
	wired wittypes.TurnStatus,
) {
	switch status {
	case threadview.TurnRunning:
		return wittypes.TurnStatusRunning
	case threadview.TurnDone:
		return wittypes.TurnStatusDone
	case threadview.TurnFailed:
		return wittypes.TurnStatusFailed
	case threadview.TurnCancelled:
		return wittypes.TurnStatusCancelled
	}
	return wittypes.TurnStatusRunning
}
