package threadfake

import (
	"go.bytecodealliance.org/cm"

	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

func NewPort(dir string) (
	writer thread.Writer,
	reader thread.Reader,
	mover thread.Mover,
	host *fake.Host,
) {
	host = fake.NewHost(dir)
	writer, reader, mover = thread.New(tableOver(host.Threads))
	return writer, reader, mover, host
}

func tableOver(store *domainthread.Fake) thread.Imports {
	return thread.Imports{
		Create: func(spec types.ThreadSpec) cm.Result[witthreads.ErrorShape, string, types.Error] {
			id, err := store.Create(domainthread.Spec{
				SpaceID:  spec.SpaceID,
				Folder:   string(spec.Folder),
				Prompt:   spec.Prompt.Some(),
				Provider: spec.Provider.Some(),
			})
			if err != nil {
				return cm.Err[cm.Result[witthreads.ErrorShape, string, types.Error]](fault.Wire(err))
			}
			return cm.OK[cm.Result[witthreads.ErrorShape, string, types.Error]](id)
		},
		List: func(folder types.FolderKey) cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error] {
			listed, err := store.List(string(folder))
			if err != nil {
				return cm.Err[cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]](fault.Wire(err))
			}
			infos := make([]types.ThreadInfo, 0, len(listed))
			for _, info := range listed {
				infos = append(infos, toBindingInfo(info))
			}
			return cm.OK[cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]](cm.ToList(infos))
		},
		Move: func(
			id string,
			folder types.FolderKey,
			prepare cm.Option[string],
			prepareValues cm.Option[types.JSON],
		) cm.Result[types.Error, struct{}, types.Error] {
			var values *string
			if held := prepareValues.Some(); held != nil {
				text := string(*held)
				values = &text
			}
			return toUnit(store.Move(id, string(folder), prepare.Some(), values))
		},
		Get: func(id string) cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error] {
			info, err := store.Get(id)
			if err != nil {
				return cm.Err[cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]](fault.Wire(err))
			}
			return cm.OK[cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]](toBindingInfo(info))
		},
		Post: func(
			id string,
			text string,
		) cm.Result[types.Error, struct{}, types.Error] {
			return toUnit(store.Post(id, text))
		},
		Delete: func(id string) cm.Result[types.Error, struct{}, types.Error] {
			return toUnit(store.Delete(id))
		},
	}
}

func toUnit(err error) cm.Result[types.Error, struct{}, types.Error] {
	if err != nil {
		return cm.Err[cm.Result[types.Error, struct{}, types.Error]](fault.Wire(err))
	}
	return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
}

func toBindingInfo(info domainthread.Info) (bound types.ThreadInfo) {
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
