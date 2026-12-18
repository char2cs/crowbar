package store

import (
	"errors"

	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakethread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"go.bytecodealliance.org/cm"
)

type (
	tthreadIdResult     = cm.Result[witthreads.ErrorShape, string, types.Error]
	tthreadListResult   = cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]
	tthreadThreadResult = cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]
	tthreadUnitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func ThreadTable(store *fakethread.Threads) thread.Imports {
	return thread.Imports{
		Create: func(spec types.ThreadSpec) tthreadIdResult {
			id, err := store.Create(fakethread.ThreadSpec{
				SpaceID:  spec.SpaceID,
				Folder:   string(spec.Folder),
				Prompt:   spec.Prompt.Some(),
				Provider: spec.Provider.Some(),
			})
			if err != nil {
				return cm.Err[tthreadIdResult](tthreadToBindingError(err))
			}
			return cm.OK[tthreadIdResult](id)
		},
		List: func(folder types.FolderKey) tthreadListResult {
			listed, err := store.List(string(folder))
			if err != nil {
				return cm.Err[tthreadListResult](tthreadToBindingError(err))
			}
			infos := make([]types.ThreadInfo, 0, len(listed))
			for _, info := range listed {
				infos = append(infos, tthreadToBindingInfo(info))
			}
			return cm.OK[tthreadListResult](cm.ToList(infos))
		},
		Move: func(
			id string,
			folder types.FolderKey,
			prepare cm.Option[string],
			prepareValues cm.Option[types.JSON],
		) tthreadUnitResult {
			var values *string
			if held := prepareValues.Some(); held != nil {
				tthreadText := string(*held)
				values = &tthreadText
			}
			return tthreadToUnit(store.Move(id, string(folder), prepare.Some(), values))
		},
		Get: func(id string) tthreadThreadResult {
			info, err := store.Get(id)
			if err != nil {
				return cm.Err[tthreadThreadResult](tthreadToBindingError(err))
			}
			return cm.OK[tthreadThreadResult](tthreadToBindingInfo(info))
		},
		Post: func(
			id string,
			text string,
		) tthreadUnitResult {
			return tthreadToUnit(store.Post(id, text))
		},
		Delete: func(id string) tthreadUnitResult {
			return tthreadToUnit(store.Delete(id))
		},
	}
}

func tthreadToUnit(err error) tthreadUnitResult {
	if err != nil {
		return cm.Err[tthreadUnitResult](tthreadToBindingError(err))
	}
	return cm.OK[tthreadUnitResult](struct{}{})
}

func tthreadToBindingError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tthreadToBindingInfo(info fakethread.ThreadInfo) (bound types.ThreadInfo) {
	bound = types.ThreadInfo{
		ID:         info.ID,
		SpaceID:    info.SpaceID,
		FolderID:   tthreadToOption(info.FolderID),
		Title:      info.Title,
		Provider:   info.Provider,
		State:      tthreadToBindingState(info.State),
		LastTurn:   cm.None[types.TurnInfo](),
		MoveFailed: tthreadToOption(info.MoveFailed),
	}
	if info.PendingMove != nil {
		bound.PendingMove = cm.Some(types.FolderKey(*info.PendingMove))
	}
	if info.LastTurn != nil {
		bound.LastTurn = cm.Some(types.TurnInfo{ID: info.LastTurn.ID, Status: tthreadToBindingStatus(info.LastTurn.Status), Text: tthreadToOption(info.LastTurn.Text)})
	}
	return bound
}

func tthreadToOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func tthreadToBindingState(state string) types.ThreadState {
	switch state {
	case "ready":
		return types.ThreadStateReady
	case "running":
		return types.ThreadStateRunning
	case "failed":
		return types.ThreadStateFailed
	}
	return types.ThreadStatePending
}

func tthreadToBindingStatus(status string) types.TurnStatus {
	switch status {
	case "done":
		return types.TurnStatusDone
	case "failed":
		return types.TurnStatusFailed
	case "cancelled":
		return types.TurnStatusCancelled
	}
	return types.TurnStatusRunning
}
