package controlling_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/controlling"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errBoom = errors.New("boom")

type fake struct {
	err       error
	cancelled []string
	retried   []string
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

func (f *fake) Reject(
	context.Context,
	string,
	error,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{}, nil
}

func (f *fake) Run(
	_ context.Context,
	_ string,
	id string,
) error {
	f.retried = append(f.retried, id)
	return f.err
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
			controller := controlling.New(tc.fake, tc.fake)
			op, err := controller.Cancel(context.Background(), tc.id)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantIDs, tc.fake.cancelled)
			assert.Equal(t, tc.wantState, op.State)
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
			controller := controlling.New(tc.fake, tc.fake)
			err := controller.Retry(context.Background(), tc.space, tc.folder)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantRetried, tc.fake.retried)
		})
	}
}
