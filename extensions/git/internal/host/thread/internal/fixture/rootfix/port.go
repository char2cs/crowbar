package rootfix

import (
	"errors"
	"testing"

	"go.bytecodealliance.org/cm"

	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type (
	idResult     = cm.Result[witthreads.ErrorShape, string, types.Error]
	listResult   = cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]
	threadResult = cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]
	unitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func NewPort(t *testing.T) (
	port *thread.Port,
	host *fake.Host,
) {
	t.Helper()
	host = fake.NewHost(t.TempDir())
	return thread.New(tableOver(host.Threads)), host
}

func tableOver(store *domainthread.Threads) thread.Imports {
	return thread.Imports{
		Create: func(spec types.ThreadSpec) idResult {
			id, err := store.Create(domainthread.ThreadSpec{
				SpaceID:  spec.SpaceID,
				Folder:   string(spec.Folder),
				Prompt:   spec.Prompt.Some(),
				Provider: spec.Provider.Some(),
			})
			if err != nil {
				return cm.Err[idResult](toBindingError(err))
			}
			return cm.OK[idResult](id)
		},
		List: func(folder types.FolderKey) listResult {
			listed, err := store.List(string(folder))
			if err != nil {
				return cm.Err[listResult](toBindingError(err))
			}
			infos := make([]types.ThreadInfo, 0, len(listed))
			for _, info := range listed {
				infos = append(infos, toBindingInfo(info))
			}
			return cm.OK[listResult](cm.ToList(infos))
		},
		Move: func(
			id string,
			folder types.FolderKey,
			prepare cm.Option[string],
			prepareValues cm.Option[types.JSON],
		) unitResult {
			var values *string
			if held := prepareValues.Some(); held != nil {
				text := string(*held)
				values = &text
			}
			return toUnit(store.Move(id, string(folder), prepare.Some(), values))
		},
		Get: func(id string) threadResult {
			info, err := store.Get(id)
			if err != nil {
				return cm.Err[threadResult](toBindingError(err))
			}
			return cm.OK[threadResult](toBindingInfo(info))
		},
		Post: func(
			id string,
			text string,
		) unitResult {
			return toUnit(store.Post(id, text))
		},
		Delete: func(id string) unitResult {
			return toUnit(store.Delete(id))
		},
	}
}

func toUnit(err error) unitResult {
	if err != nil {
		return cm.Err[unitResult](toBindingError(err))
	}
	return cm.OK[unitResult](struct{}{})
}

func toBindingError(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func toBindingInfo(info domainthread.ThreadInfo) (bound types.ThreadInfo) {
	bound = types.ThreadInfo{
		ID:         info.ID,
		SpaceID:    info.SpaceID,
		FolderID:   toOption(info.FolderID),
		Title:      info.Title,
		Provider:   info.Provider,
		State:      toBindingState(info.State),
		LastTurn:   cm.None[types.TurnInfo](),
		MoveFailed: toOption(info.MoveFailed),
	}
	if info.PendingMove != nil {
		bound.PendingMove = cm.Some(types.FolderKey(*info.PendingMove))
	}
	if info.LastTurn != nil {
		bound.LastTurn = cm.Some(types.TurnInfo{ID: info.LastTurn.ID, Status: toBindingStatus(info.LastTurn.Status), Text: toOption(info.LastTurn.Text)})
	}
	return bound
}

func toOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func toBindingState(state string) types.ThreadState {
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

func toBindingStatus(status string) types.TurnStatus {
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

func Text(value string) *string {
	return &value
}

func RequireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
