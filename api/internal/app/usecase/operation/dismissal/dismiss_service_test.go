package dismissal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismissal"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errBoom = errors.New("boom")

type fake struct {
	err       error
	dismissed []string
	failed    []fact.Subject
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
	subject fact.Subject,
) error {
	f.failed = append(f.failed, subject)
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
			dismisser := dismissal.New(tc.fake)
			_, err := dismisser.Dismiss(context.Background(), tc.id)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantIDs, tc.fake.dismissed)
		})
	}
}

func TestDismissFailed(t *testing.T) {
	subject := fact.Subject{Space: "s", Folder: "f"}
	tests := []struct {
		name     string
		kind     domainoperation.Kind
		fake     *fake
		wantCode problem.Code
		wantErr  error
		wantSubj []fact.Subject
	}{
		{name: "dismisses", kind: domainoperation.ThreadCreate, fake: &fake{}, wantSubj: []fact.Subject{subject}},
		{name: "empty kind", fake: &fake{}, wantCode: problem.InvalidArgument},
		{
			name: "repository error", kind: domainoperation.ThreadCreate, fake: &fake{err: errBoom},
			wantErr: errBoom, wantSubj: []fact.Subject{subject},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dismisser := dismissal.New(tc.fake)
			err := dismisser.DismissFailed(context.Background(), tc.kind, subject)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantSubj, tc.fake.failed)
		})
	}
}
