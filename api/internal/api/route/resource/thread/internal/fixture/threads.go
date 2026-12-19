package fixture

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type Threads struct {
	Created   map[string]model.ThreadView
	Creates   int
	Records   map[string]model.ThreadView
	Snapshots map[string]model.ThreadView
	Renamed   [3]string
	Level     [2]string
	Selected  [3]string
	Moved     usecase.MoveRequest
	Cancelled [2]string
	Deleted   string
	Retried   string
	RetryErr  error
	Taken     []string
	Surface   string
	Err       error
	MutateErr error
}

func (f *Threads) Create(
	_ context.Context,
	req usecase.CreateRequest,
) (
	view model.ThreadView,
	err error,
) {
	if f.Err != nil {
		return model.ThreadView{}, f.Err
	}
	if existing, ok := f.Created[req.ID]; ok {
		return existing, nil
	}
	f.Creates++
	view = model.ThreadView{ID: req.ID, Space: req.Space, Surface: req.Surface}
	f.Created[req.ID] = view
	return view, nil
}

func (f *Threads) Retry(
	_ context.Context,
	id string,
) error {
	f.Retried = id
	return f.RetryErr
}

func (f *Threads) Get(
	_ context.Context,
	id string,
) (
	view model.ThreadView,
	err error,
) {
	if f.Err != nil {
		return model.ThreadView{}, f.Err
	}
	return f.Records[id], nil
}

func (f *Threads) List(
	_ context.Context,
	_ string,
) (
	views []model.ThreadView,
	err error,
) {
	if f.Err != nil {
		return nil, f.Err
	}
	for _, record := range f.Records {
		views = append(views, record)
	}
	return views, nil
}

func (f *Threads) Snapshot(
	_ context.Context,
	id string,
) (
	snapshot model.ThreadView,
	err error,
) {
	if f.Err != nil {
		return model.ThreadView{}, f.Err
	}
	return f.Snapshots[id], nil
}

func (f *Threads) Rename(
	_ context.Context,
	id string,
	title string,
	source string,
) error {
	f.Renamed = [3]string{id, title, source}
	return f.MutateErr
}

func (f *Threads) SetPermissionLevel(
	_ context.Context,
	id string,
	level string,
) error {
	f.Level = [2]string{id, level}
	return f.MutateErr
}

func (f *Threads) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	f.Selected = [3]string{id, model, effort}
	return f.MutateErr
}

func (f *Threads) SwitchToTerminal(
	_ context.Context,
	_ string,
) (
	terminalSessionID string,
	err error,
) {
	f.Surface = SurfaceTerminal
	return "term-1", f.MutateErr
}

func (f *Threads) SwitchToNative(
	_ context.Context,
	_ string,
) error {
	f.Surface = SurfaceChat
	return f.MutateErr
}

func (f *Threads) Move(
	_ context.Context,
	req usecase.MoveRequest,
) error {
	f.Moved = req
	return f.MutateErr
}

func (f *Threads) CancelMove(
	_ context.Context,
	id string,
	reason string,
) error {
	f.Cancelled = [2]string{id, reason}
	return f.MutateErr
}

func (f *Threads) Delete(
	_ context.Context,
	id string,
) (
	taken []string,
	err error,
) {
	f.Deleted = id
	return f.Taken, f.MutateErr
}
