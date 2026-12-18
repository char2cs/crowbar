package operation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/control"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/read"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errBoom = errors.New("boom")

type fake struct {
	ops       []domainoperation.Operation
	err       error
	cancelled []string
	dismissed []string
	failed    []repooperation.Subject
	retried   []string
}

func (f *fake) Get(
	_ context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	if f.err != nil {
		return nil, f.err
	}
	for i := range f.ops {
		if f.ops[i].ID == id {
			return &f.ops[i], nil
		}
	}
	return nil, nil
}

func (f *fake) Snapshot(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return append([]domainoperation.Operation(nil), f.ops...), f.err
}

func (f *fake) Open(
	_ context.Context,
	_ domainoperation.Kind,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, f.err
}

func (f *fake) OpenOfThread(
	_ context.Context,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, f.err
}

func (f *fake) CountExpired(
	_ context.Context,
	_ time.Time,
) (
	int,
	error,
) {
	return 0, f.err
}

func (f *fake) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.cancelled = append(f.cancelled, id)
	return domainoperation.Operation{ID: id, State: domainoperation.Cancelled}, f.err
}

func (f *fake) Finish(
	_ context.Context,
	_ string,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{}, nil
}

func (f *fake) Fail(
	_ context.Context,
	_ string,
	_ error,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{}, nil
}

func (f *fake) Dismiss(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.dismissed = append(f.dismissed, id)
	return domainoperation.Operation{ID: id, Dismissed: true}, f.err
}

func (f *fake) DismissFailed(
	_ context.Context,
	_ domainoperation.Kind,
	subject repooperation.Subject,
) error {
	f.failed = append(f.failed, subject)
	return f.err
}

func (f *fake) Run(
	_ context.Context,
	_ string,
	id string,
) error {
	f.retried = append(f.retried, id)
	return f.err
}

func newUsecase(
	f *fake,
) (
	read.Reader,
	control.Controller,
	dismiss.Dismisser,
) {
	return operation.New(f, f, f, f)
}

func assertOutcome(
	t *testing.T,
	err error,
	wantErr error,
	wantCode problem.Code,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	if wantCode != "" {
		assert.Equal(t, wantCode, problem.CodeOf(err))
		return
	}
	require.NoError(t, err)
}

func TestCancel(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		fake      *fake
		wantCode  problem.Code
		wantErr   error
		wantIDs   []string
		wantState domainoperation.State
	}{
		{name: "cancels", id: "op-1", fake: &fake{}, wantIDs: []string{"op-1"}, wantState: domainoperation.Cancelled},
		{name: "empty id", id: "", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "repository error", id: "op-1", fake: &fake{err: errBoom}, wantErr: errBoom, wantIDs: []string{"op-1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, controller, _ := newUsecase(tc.fake)
			op, err := controller.Cancel(context.Background(), tc.id)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantIDs, tc.fake.cancelled)
			assert.Equal(t, tc.wantState, op.State)
		})
	}
}

func TestDismiss(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		fake     *fake
		wantCode problem.Code
		wantErr  error
		wantIDs  []string
	}{
		{name: "dismisses", id: "op-1", fake: &fake{}, wantIDs: []string{"op-1"}},
		{name: "empty id", id: "", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "repository error", id: "op-1", fake: &fake{err: errBoom}, wantErr: errBoom, wantIDs: []string{"op-1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, dismisser := newUsecase(tc.fake)
			_, err := dismisser.Dismiss(context.Background(), tc.id)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantIDs, tc.fake.dismissed)
		})
	}
}

func TestDismissFailed(t *testing.T) {
	subject := repooperation.Subject{Space: "s", Folder: "f"}
	tests := []struct {
		name     string
		kind     domainoperation.Kind
		fake     *fake
		wantCode problem.Code
		wantErr  error
		wantSubj []repooperation.Subject
	}{
		{name: "dismisses", kind: domainoperation.ThreadCreate, fake: &fake{}, wantSubj: []repooperation.Subject{subject}},
		{name: "empty kind", fake: &fake{}, wantCode: problem.InvalidArgument},
		{
			name: "repository error", kind: domainoperation.ThreadCreate, fake: &fake{err: errBoom},
			wantErr: errBoom, wantSubj: []repooperation.Subject{subject},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, dismisser := newUsecase(tc.fake)
			err := dismisser.DismissFailed(context.Background(), tc.kind, subject)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantSubj, tc.fake.failed)
		})
	}
}

func TestList(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		fake    *fake
		want    []string
		wantErr error
	}{
		{
			name: "oldest update first",
			fake: &fake{ops: []domainoperation.Operation{
				{ID: "b", UpdatedAt: base.Add(time.Minute)},
				{ID: "a", UpdatedAt: base},
				{ID: "c", UpdatedAt: base.Add(2 * time.Minute)},
			}},
			want: []string{"a", "b", "c"},
		},
		{name: "empty", fake: &fake{}},
		{name: "repository error", fake: &fake{err: errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader, _, _ := newUsecase(tc.fake)
			got, err := reader.List(context.Background())
			assertOutcome(t, err, tc.wantErr, "")
			assert.Equal(t, tc.want, idsOf(got))
		})
	}
}

func idsOf(
	ops []domainoperation.Operation,
) (
	ids []string,
) {
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	return ids
}

const replayKey = "0b6f3f0e-5f5e-4a3e-9a4e-1d1e6f1a2b3c"

func TestReplay(t *testing.T) {
	subject := repooperation.Subject{Space: "s", Folder: "f"}
	stored := domainoperation.Operation{ID: replayKey, Kind: domainoperation.ThreadCreate, Space: "s", Folder: "f"}
	tests := []struct {
		name      string
		key       string
		subject   repooperation.Subject
		fake      *fake
		wantFound bool
		wantCode  problem.Code
		wantErr   error
	}{
		{name: "no key", fake: &fake{}},
		{name: "unknown key", key: replayKey, subject: subject, fake: &fake{}},
		{name: "known key", key: replayKey, subject: subject, fake: &fake{ops: []domainoperation.Operation{stored}}, wantFound: true},
		{name: "not a uuid", key: "nope", subject: subject, fake: &fake{}, wantCode: problem.InvalidArgument},
		{
			name: "other subject", key: replayKey, subject: repooperation.Subject{Space: "s", Folder: "g"},
			fake: &fake{ops: []domainoperation.Operation{stored}}, wantCode: problem.OperationIDConflict,
		},
		{name: "repository error", key: replayKey, subject: subject, fake: &fake{err: errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader, _, _ := newUsecase(tc.fake)
			op, found, err := reader.Replay(context.Background(), tc.key, domainoperation.ThreadCreate, tc.subject)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantFound, op.ID == replayKey)
		})
	}
}

func TestRetry(t *testing.T) {
	tests := []struct {
		name        string
		space       string
		folder      string
		fake        *fake
		wantCode    problem.Code
		wantErr     error
		wantRetried []string
	}{
		{name: "runs the retry", space: "s", folder: "f", fake: &fake{}, wantRetried: []string{"f"}},
		{name: "empty space", folder: "f", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "empty folder", space: "s", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "flow error", space: "s", folder: "f", fake: &fake{err: errBoom}, wantErr: errBoom, wantRetried: []string{"f"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, controller, _ := newUsecase(tc.fake)
			err := controller.Retry(context.Background(), tc.space, tc.folder)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantRetried, tc.fake.retried)
		})
	}
}
