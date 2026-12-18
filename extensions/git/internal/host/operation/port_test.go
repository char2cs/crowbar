package operation_test

import (
	"errors"
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type (
	startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	unitResult  = cm.Result[types.Error, struct{}, types.Error]
)

type harness struct {
	host  *fake.Host
	drops map[witoperations.Operation]int
	port  *operation.Port
}

func newHarness(t *testing.T) (h *harness) {
	t.Helper()
	h = &harness{host: fake.NewHost(t.TempDir()), drops: map[witoperations.Operation]int{}}
	h.port = operation.New(h.imports())
	return h
}

func (h *harness) imports() operation.Imports {
	return operation.Imports{
		Start: func(
			kind string,
			label string,
			folder cm.Option[types.FolderKey],
			thread cm.Option[string],
		) startResult {
			var folderKey *string
			if held := folder.Some(); held != nil {
				key := string(*held)
				folderKey = &key
			}
			_, err := h.host.Operations.Start(kind, label, folderKey, thread.Some())
			if err != nil {
				return cm.Err[startResult](toBindingError(err))
			}
			return cm.OK[startResult](witoperations.Operation(len(h.host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.operation(handle).ID()
		},
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			h.operation(handle).SaveState(string(state))
		},
		Progress: func(
			handle witoperations.Operation,
			percent cm.Option[uint8],
			text string,
		) {
			h.operation(handle).Progress(percent.Some(), text)
		},
		Cancelled: func(handle witoperations.Operation) bool {
			return h.operation(handle).Cancelled()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) unitResult {
			err := h.operation(handle).Finish(toFakeOutcome(outcome))
			if err != nil {
				return cm.Err[unitResult](toBindingError(err))
			}
			return cm.OK[unitResult](struct{}{})
		},
		Drop: func(handle witoperations.Operation) {
			h.drops[handle]++
		},
	}
}

func (h *harness) operation(handle witoperations.Operation) *fake.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func toFakeOutcome(outcome witoperations.Outcome) fake.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return fake.Outcome{Succeeded: false, Text: *failed}
	}
	note := outcome.Succeeded().Some()
	if note == nil {
		return fake.Outcome{Succeeded: true}
	}
	return fake.Outcome{Succeeded: true, Text: *note}
}

func toBindingError(err error) types.Error {
	var failure fake.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fake.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fake.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fake.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fake.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fake.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fake.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fake.KindTimeout:
		return types.ErrorTimeout()
	case fake.KindCancelled:
		return types.ErrorCancelled()
	case fake.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func text(value string) *string {
	return &value
}

func failureOf(
	t *testing.T,
	err error,
) problem.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return problem.AsError(err)
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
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

type startCase struct {
	name   string
	folder *string
	thread *string
}

func (c startCase) run(t *testing.T) {
	h := newHarness(t)
	operation, err := h.port.Start("git.merge", "Merging", c.folder, c.thread)
	requireNoError(t, err)
	started := h.host.Operations.Started()
	if len(started) != 1 || operation.ID() != started[0].ID() {
		t.Fatalf("started = %+v", started)
	}
	got := []any{started[0].Kind(), started[0].Label(), started[0].Folder(), started[0].Thread()}
	want := []any{"git.merge", "Merging", c.folder, c.thread}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("started = %v, want %v", got, want)
	}
}

func TestStartPassesTheScope(t *testing.T) {
	cases := []startCase{
		{name: "unscoped"},
		{name: "folder", folder: text("wt:/a")},
		{name: "folder and thread", folder: text("wt:/a"), thread: text("t1")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStartReturnsHostFailures(t *testing.T) {
	h := newHarness(t)
	h.host.Faults.Inject(fake.CallOperationsStart, fake.NewError(fake.KindFull, ""), 1)
	_, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireKind(t, err, problem.KindFull)
}
