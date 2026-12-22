package thread

import (
	"errors"
	"fmt"
	"slices"

	"go.bytecodealliance.org/cm"

	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

const (
	threadIDPrefix = "thread-"
	missingThread  = "no thread with id "
)

type Fake struct {
	faults     *fault.Fake
	folders    *folder.Fake
	infos      map[string]Info
	placements map[string]string
	order      []string
	moves      []Move
	posts      []Post
	issued     int
}

func NewThreads(
	faults *fault.Fake,
	folders *folder.Fake,
) *Fake {
	return &Fake{
		faults:     faults,
		folders:    folders,
		infos:      map[string]Info{},
		placements: map[string]string{},
	}
}

func (t *Fake) Seed(
	info Info,
	placement string,
) {
	if _, known := t.infos[info.ID]; !known {
		t.order = append(t.order, info.ID)
	}
	t.infos[info.ID] = info
	t.placements[info.ID] = placement
}

func (t *Fake) Create(spec Spec) (
	id string,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsCreate); err != nil {
		return "", err
	}
	t.issued++
	id = fmt.Sprintf("%s%d", threadIDPrefix, t.issued)
	info := Info{ID: id, SpaceID: spec.SpaceID, State: "pending"}
	if spec.Prompt != nil {
		info.Title = *spec.Prompt
	}
	if spec.Provider != nil {
		info.Provider = *spec.Provider
	}
	t.Seed(info, spec.Folder)
	return id, nil
}

func (t *Fake) List(placement string) (
	listed []Info,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsList); err != nil {
		return nil, err
	}
	for _, id := range t.order {
		if t.placements[id] == placement {
			listed = append(listed, t.resolve(id))
		}
	}
	return listed, nil
}

func (t *Fake) Move(
	id string,
	placement string,
	prepare *string,
	prepareValues *string,
) error {
	if err := t.faults.Trip(fault.CallThreadsMove); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	t.placements[id] = placement
	t.moves = append(t.moves, Move{ID: id, Folder: placement, Prepare: prepare, PrepareValues: prepareValues})
	return nil
}

func (t *Fake) Get(id string) (
	info Info,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsGet); err != nil {
		return Info{}, err
	}
	if _, known := t.infos[id]; !known {
		return Info{}, fault.NewError(fault.KindNotFound, missingThread+id)
	}
	return t.resolve(id), nil
}

func (t *Fake) Post(
	id string,
	text string,
) error {
	if err := t.faults.Trip(fault.CallThreadsPost); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	t.posts = append(t.posts, Post{ID: id, Text: text})
	return nil
}

func (t *Fake) Delete(id string) error {
	if err := t.faults.Trip(fault.CallThreadsDelete); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	delete(t.infos, id)
	delete(t.placements, id)
	t.order = slices.DeleteFunc(t.order, func(known string) bool {
		return known == id
	})
	return nil
}

func (t *Fake) Moves() []Move {
	return slices.Clone(t.moves)
}

func (t *Fake) Posts() []Post {
	return slices.Clone(t.posts)
}

func (t *Fake) resolve(id string) (info Info) {
	info = t.infos[id]
	placement, found := t.folders.Find(info.SpaceID, t.placements[id])
	if found {
		info.FolderID = &placement.ID
	}
	return info
}

func Table(store *Fake) hostthread.Imports {
	return hostthread.Imports{
		Create: func(spec types.ThreadSpec) cm.Result[witthreads.ErrorShape, string, types.Error] {
			id, err := store.Create(Spec{
				SpaceID:  spec.SpaceID,
				Folder:   string(spec.Folder),
				Prompt:   spec.Prompt.Some(),
				Provider: spec.Provider.Some(),
			})
			if err != nil {
				return cm.Err[cm.Result[witthreads.ErrorShape, string, types.Error]](tthreadToBindingError(err))
			}
			return cm.OK[cm.Result[witthreads.ErrorShape, string, types.Error]](id)
		},
		List: func(placement types.FolderKey) cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error] {
			listed, err := store.List(string(placement))
			if err != nil {
				return cm.Err[cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]](tthreadToBindingError(err))
			}
			infos := make([]types.ThreadInfo, 0, len(listed))
			for _, info := range listed {
				infos = append(infos, tthreadToBindingInfo(info))
			}
			return cm.OK[cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]](cm.ToList(infos))
		},
		Move: func(
			id string,
			placement types.FolderKey,
			prepare cm.Option[string],
			prepareValues cm.Option[types.JSON],
		) cm.Result[types.Error, struct{}, types.Error] {
			var values *string
			if held := prepareValues.Some(); held != nil {
				tthreadText := string(*held)
				values = &tthreadText
			}
			return tthreadToUnit(store.Move(id, string(placement), prepare.Some(), values))
		},
		Get: func(id string) cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error] {
			info, err := store.Get(id)
			if err != nil {
				return cm.Err[cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]](tthreadToBindingError(err))
			}
			return cm.OK[cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]](tthreadToBindingInfo(info))
		},
		Post: func(
			id string,
			text string,
		) cm.Result[types.Error, struct{}, types.Error] {
			return tthreadToUnit(store.Post(id, text))
		},
		Delete: func(id string) cm.Result[types.Error, struct{}, types.Error] {
			return tthreadToUnit(store.Delete(id))
		},
	}
}

func tthreadToUnit(err error) cm.Result[types.Error, struct{}, types.Error] {
	if err != nil {
		return cm.Err[cm.Result[types.Error, struct{}, types.Error]](tthreadToBindingError(err))
	}
	return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
}

func tthreadToBindingError(err error) types.Error {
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

func tthreadToBindingInfo(info Info) (bound types.ThreadInfo) {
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
