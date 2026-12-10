package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func importResult[O any](
	ok O,
	err error,
) (
	result runtime.Result[O, runtime.Error],
) {
	if err != nil {
		return brokerFailed[O](err)
	}
	return succeeded(ok)
}

func modelThreadSpec(
	wired runtime.ThreadSpec,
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

func wireThreads(
	infos []model.ThreadInfo,
) (
	wired []runtime.ThreadInfo,
) {
	wired = make([]runtime.ThreadInfo, 0, len(infos))
	for _, info := range infos {
		wired = append(wired, wireThread(info))
	}
	return wired
}

func wireThreadState(
	state model.ThreadState,
) (
	wired runtime.ThreadState,
) {
	switch state {
	case model.ThreadPending:
		return runtime.ThreadStatePending
	case model.ThreadReady:
		return runtime.ThreadStateReady
	case model.ThreadRunning:
		return runtime.ThreadStateRunning
	case model.ThreadFailed:
		return runtime.ThreadStateFailed
	}
	return runtime.ThreadStatePending
}

func wireTurn(
	turn *model.TurnInfo,
) (
	wired *runtime.TurnInfo,
) {
	if turn == nil {
		return nil
	}
	return &runtime.TurnInfo{Id: turn.ID, Status: wireTurnStatus(turn.Status), Text: optional(turn.Text)}
}

func wireTurnStatus(
	status model.TurnStatus,
) (
	wired runtime.TurnStatus,
) {
	switch status {
	case model.TurnRunning:
		return runtime.TurnStatusRunning
	case model.TurnDone:
		return runtime.TurnStatusDone
	case model.TurnFailed:
		return runtime.TurnStatusFailed
	case model.TurnCancelled:
		return runtime.TurnStatusCancelled
	}
	return runtime.TurnStatusRunning
}
