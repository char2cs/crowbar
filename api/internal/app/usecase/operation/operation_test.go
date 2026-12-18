package operation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	operation.Reader,
	operation.Controller,
	operation.Dismisser,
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
