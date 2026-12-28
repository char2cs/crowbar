package operation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type fake struct {
	calls []string
}

func (f *fake) Get(
	context.Context,
	string,
) (
	*domainoperation.Operation,
	error,
) {
	return nil, nil
}

func (f *fake) Snapshot(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	f.calls = append(f.calls, "list")
	return nil, nil
}

func (f *fake) Open(
	context.Context,
	domainoperation.Kind,
	string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, nil
}

func (f *fake) OpenOfThread(
	context.Context,
	string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, nil
}

func (f *fake) CountExpired(
	context.Context,
	time.Time,
) (
	int,
	error,
) {
	return 0, nil
}

func (f *fake) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.calls = append(f.calls, "cancel "+id)
	return domainoperation.Operation{ID: id}, nil
}

func (f *fake) Finish(
	context.Context,
	string,
) (
	domainoperation.Operation,
	error,
) {
	return domainoperation.Operation{}, nil
}

func (f *fake) Fail(
	context.Context,
	string,
	error,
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

func (f *fake) Dismiss(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.calls = append(f.calls, "dismiss "+id)
	return domainoperation.Operation{ID: id}, nil
}

func (f *fake) DismissFailed(
	_ context.Context,
	_ domainoperation.Kind,
	subject fact.Subject,
) error {
	f.calls = append(f.calls, "dismiss-failed "+subject.Folder)
	return nil
}

func (f *fake) Run(
	_ context.Context,
	_ string,
	id string,
) error {
	f.calls = append(f.calls, "retry "+id)
	return nil
}

func TestNewEveryRoleReachesItsPort(t *testing.T) {
	t.Parallel()
	f := &fake{}
	roles := operation.New(f, f, f, f)

	_, listErr := roles.Reader.List(context.Background())
	_, cancelErr := roles.Controller.Cancel(context.Background(), "op-1")
	_, dismissErr := roles.Dismisser.Dismiss(context.Background(), "op-2")
	retryErr := roles.Controller.Retry(context.Background(), "s", "f")

	require.NoError(t, listErr)
	require.NoError(t, cancelErr)
	require.NoError(t, dismissErr)
	require.NoError(t, retryErr)
	assert.Equal(t, []string{"list", "cancel op-1", "dismiss op-2", "retry f"}, f.calls)
}
