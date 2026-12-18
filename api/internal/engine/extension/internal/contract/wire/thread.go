package wire

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func ImportResult[O any](
	ok O,
	err error,
) (
	result runtime.Result[O, runtime.Error],
) {
	if err != nil {
		return outcome.BrokerFailed[O](err)
	}
	return outcome.Succeeded(ok)
}

func ModelThreadSpec(
	wired runtime.ThreadSpec,
) (
	spec threadview.ThreadSpec,
) {
	return threadview.ThreadSpec{
		SpaceID:  wired.SpaceId,
		Folder:   model.FolderKey(wired.Folder),
		Prompt:   Text(wired.Prompt),
		Provider: Text(wired.Provider),
	}
}

func Thread(
	info threadview.ThreadInfo,
) (
	wired runtime.ThreadInfo,
) {
	return runtime.ThreadInfo{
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

func Threads(
	infos []threadview.ThreadInfo,
) (
	wired []runtime.ThreadInfo,
) {
	wired = make([]runtime.ThreadInfo, 0, len(infos))
	for _, info := range infos {
		wired = append(wired, Thread(info))
	}
	return wired
}

func wireThreadState(
	state threadview.ThreadState,
) (
	wired runtime.ThreadState,
) {
	switch state {
	case threadview.ThreadPending:
		return runtime.ThreadStatePending
	case threadview.ThreadReady:
		return runtime.ThreadStateReady
	case threadview.ThreadRunning:
		return runtime.ThreadStateRunning
	case threadview.ThreadFailed:
		return runtime.ThreadStateFailed
	}
	return runtime.ThreadStatePending
}

func wireTurn(
	turn *threadview.TurnInfo,
) (
	wired *runtime.TurnInfo,
) {
	if turn == nil {
		return nil
	}
	return &runtime.TurnInfo{Id: turn.ID, Status: wireTurnStatus(turn.Status), Text: optional(turn.Text)}
}

func wireTurnStatus(
	status threadview.TurnStatus,
) (
	wired runtime.TurnStatus,
) {
	switch status {
	case threadview.TurnRunning:
		return runtime.TurnStatusRunning
	case threadview.TurnDone:
		return runtime.TurnStatusDone
	case threadview.TurnFailed:
		return runtime.TurnStatusFailed
	case threadview.TurnCancelled:
		return runtime.TurnStatusCancelled
	}
	return runtime.TurnStatusRunning
}
