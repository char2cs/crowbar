package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func importResult[O any](
	ok O,
	err error,
) (
	result wit.Result[O, wit.Error],
) {
	if err != nil {
		return brokerFailed[O](err)
	}
	return succeeded(ok)
}

func modelThreadSpec(
	wired wit.ThreadSpec,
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
	wired wit.ThreadInfo,
) {
	return wit.ThreadInfo{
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
	wired []wit.ThreadInfo,
) {
	wired = make([]wit.ThreadInfo, 0, len(infos))
	for _, info := range infos {
		wired = append(wired, wireThread(info))
	}
	return wired
}

func wireThreadState(
	state model.ThreadState,
) (
	wired wit.ThreadState,
) {
	switch state {
	case model.ThreadPending:
		return wit.ThreadStatePending
	case model.ThreadReady:
		return wit.ThreadStateReady
	case model.ThreadRunning:
		return wit.ThreadStateRunning
	case model.ThreadFailed:
		return wit.ThreadStateFailed
	}
	return wit.ThreadStatePending
}

func wireTurn(
	turn *model.TurnInfo,
) (
	wired *wit.TurnInfo,
) {
	if turn == nil {
		return nil
	}
	return &wit.TurnInfo{Id: turn.ID, Status: wireTurnStatus(turn.Status), Text: optional(turn.Text)}
}

func wireTurnStatus(
	status model.TurnStatus,
) (
	wired wit.TurnStatus,
) {
	switch status {
	case model.TurnRunning:
		return wit.TurnStatusRunning
	case model.TurnDone:
		return wit.TurnStatusDone
	case model.TurnFailed:
		return wit.TurnStatusFailed
	case model.TurnCancelled:
		return wit.TurnStatusCancelled
	}
	return wit.TurnStatusRunning
}
