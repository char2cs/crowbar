package operation_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainoperation "github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
)

type (
	startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	unitResult  = cm.Result[types.Error, struct{}, types.Error]
)

type harness struct {
	host  *fake.Host
	drops map[witoperations.Operation]int
	port  operation.Port
}

func newHarness(t *testing.T) (h *harness) {
	t.Helper()
	h = &harness{host: fake.NewHost(t.TempDir()), drops: map[witoperations.Operation]int{}}
	h.port = operation.New(h.imports())
	return h
}

func (h *harness) imports() operation.Imports {
	return operation.Imports{
		Release: handover.Free,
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

func (h *harness) operation(handle witoperations.Operation) *domainoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func toFakeOutcome(outcome witoperations.Outcome) domainoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return domainoperation.Outcome{Succeeded: false, Text: *failed}
	}
	note := outcome.Succeeded().Some()
	if note == nil {
		return domainoperation.Outcome{Succeeded: true}
	}
	return domainoperation.Outcome{Succeeded: true, Text: *note}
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
	case fault.KindFailed:
		return types.ErrorFailed(failure.Message)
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
	started, err := h.port.Start("git.merge", "Merging", c.folder, c.thread)
	requireNoError(t, err)
	recorded := h.host.Operations.Started()
	if len(recorded) != 1 || started.Identifier() != recorded[0].ID() {
		t.Fatalf("started = %+v", recorded)
	}
	got := []any{recorded[0].Kind(), recorded[0].Label(), recorded[0].Folder(), recorded[0].Thread()}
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
	h.host.Faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindFull, ""), 1)
	_, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireKind(t, err, problem.KindFull)
}
