package retry_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/retry"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

func TestRetries(t *testing.T) {
	t.Parallel()

	retryOf := func(id string) func(retry.Retries) error {
		return func(usecase retry.Retries) error {
			return usecase.Retry(t.Context(), id)
		}
	}
	runErrCases(t, []errCase{
		{Name: "retry", Run: retryOf("t1"), Calls: []string{"retry t1"}},
		{Name: "retry without thread", Run: retryOf(""), Fail: threadargument.ErrThreadRequired},
	})
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err   error
	Calls []string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Retry(
	_ context.Context,
	thread domainthread.ID,
) error {
	return f.record("retry %s", thread)
}

func newService(
	fake *fakeEngine,
) retry.Retries {
	return retry.New(fake)
}

type errCase struct {
	Name  string
	Run   func(retry.Retries) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}
