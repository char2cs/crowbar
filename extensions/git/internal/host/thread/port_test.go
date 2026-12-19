package thread_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"go.bytecodealliance.org/cm"

	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakethread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type (
	idResult     = cm.Result[witthreads.ErrorShape, string, types.Error]
	listResult   = cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]
	threadResult = cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]
	unitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func newPort(t *testing.T) (
	port *thread.Port,
	host *fake.Host,
) {
	t.Helper()
	host = fake.NewHost(t.TempDir())
	return thread.New(tableOver(host.Threads)), host
}

func tableOver(store *fakethread.Threads) thread.Imports {
	return thread.Imports{
		Create: func(spec types.ThreadSpec) idResult {
			id, err := store.Create(fakethread.ThreadSpec{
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

func toBindingInfo(info fakethread.ThreadInfo) (bound types.ThreadInfo) {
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

func text(value string) *string {
	return &value
}

func failureOf(
	t *testing.T,
	err error,
) guest.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return guest.AsError(err)
}

func requireKind(
	t *testing.T,
	err error,
	want guest.ErrorKind,
) {
	t.Helper()
	if got := failureOf(t, err).Kind; got != want {
		t.Fatalf("kind = %s, want %s (%v)", got, want, err)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type createCase struct {
	name         string
	spec         thread.Spec
	wantTitle    string
	wantProvider string
}

func (c createCase) run(t *testing.T) {
	port, _ := newPort(t)
	id, err := port.Create(c.spec)
	requireNoError(t, err)
	found, err := port.Get(id)
	requireNoError(t, err)
	got := thread.Thread{ID: found.ID, SpaceID: found.SpaceID, Title: found.Title, Provider: found.Provider, State: found.State}
	want := thread.Thread{ID: id, SpaceID: "s1", Title: c.wantTitle, Provider: c.wantProvider, State: thread.StatePending}
	if got != want {
		t.Fatalf("thread = %+v, want %+v", got, want)
	}
}

func TestCreateThenGet(t *testing.T) {
	cases := []createCase{
		{name: "bare", spec: thread.Spec{SpaceID: "s1", Folder: "wt:/b"}},
		{name: "prompt and provider", spec: thread.Spec{SpaceID: "s1", Folder: "wt:/b", Prompt: text("hello"), Provider: text("claude")}, wantTitle: "hello", wantProvider: "claude"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestGetRefusesUnknownThreads(t *testing.T) {
	port, _ := newPort(t)
	_, err := port.Get("thread-9")
	requireKind(t, err, guest.KindNotFound)
}

type listCase struct {
	name   string
	folder string
	want   []string
}

func (c listCase) run(t *testing.T) {
	port, host := newPort(t)
	host.Threads.Seed(fakethread.ThreadInfo{ID: "t1", SpaceID: "s1", State: "ready"}, "wt:/a")
	host.Threads.Seed(fakethread.ThreadInfo{ID: "t2", SpaceID: "s1", State: "ready"}, "wt:/b")
	listed, err := port.List(c.folder)
	requireNoError(t, err)
	ids := make([]string, 0, len(listed))
	for _, listedThread := range listed {
		ids = append(ids, listedThread.ID)
	}
	if !slices.Equal(ids, c.want) {
		t.Fatalf("ids = %v, want %v", ids, c.want)
	}
}

func TestListReturnsTheFolderThreads(t *testing.T) {
	cases := []listCase{
		{name: "one thread", folder: "wt:/a", want: []string{"t1"}},
		{name: "empty folder", folder: "wt:/c", want: []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type moveCase struct {
	name          string
	id            string
	prepare       *string
	prepareValues *string
	want          guest.ErrorKind
}

func (c moveCase) run(t *testing.T) {
	port, host := newPort(t)
	host.Threads.Seed(fakethread.ThreadInfo{ID: "t1", SpaceID: "s1"}, "wt:/a")
	err := port.Move(c.id, "wt:/b", c.prepare, c.prepareValues)
	if c.want != "" {
		requireKind(t, err, c.want)
		return
	}
	requireNoError(t, err)
	want := []fakethread.ThreadMove{{ID: c.id, Folder: "wt:/b", Prepare: c.prepare, PrepareValues: c.prepareValues}}
	if moves := host.Threads.Moves(); !reflect.DeepEqual(moves, want) {
		t.Fatalf("moves = %+v, want %+v", moves, want)
	}
}

func TestMove(t *testing.T) {
	cases := []moveCase{
		{name: "plain", id: "t1"},
		{name: "with prepare values", id: "t1", prepare: text("git.prepare"), prepareValues: text("{\"a\":1}")},
		{name: "unknown thread", id: "t9", want: guest.KindNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPostAndDelete(t *testing.T) {
	port, host := newPort(t)
	host.Threads.Seed(fakethread.ThreadInfo{ID: "t1", SpaceID: "s1"}, "wt:/a")
	requireNoError(t, port.Post("t1", "continue"))
	want := []fakethread.ThreadPost{{ID: "t1", Text: "continue"}}
	if posts := host.Threads.Posts(); !reflect.DeepEqual(posts, want) {
		t.Fatalf("posts = %+v", posts)
	}
	requireKind(t, port.Post("t9", "x"), guest.KindNotFound)
	requireNoError(t, port.Delete("t1"))
	requireKind(t, port.Delete("t1"), guest.KindNotFound)
	_, err := port.Get("t1")
	requireKind(t, err, guest.KindNotFound)
}
