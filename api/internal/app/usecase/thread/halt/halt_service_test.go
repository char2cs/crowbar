package halt_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
)

func TestHalts(t *testing.T) {
	t.Parallel()

	runErrCases(t, []errCase{
		{
			Name:  "stop",
			Run:   func(u halt.Halt) error { return u.Stop(t.Context(), "t1") },
			Calls: []string{"stop t1"},
		},
		{
			Name: "stop without thread",
			Run:  func(u halt.Halt) error { return u.Stop(t.Context(), "") },
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name:  "kill",
			Run:   func(u halt.Halt) error { return u.Kill(t.Context(), "t1") },
			Calls: []string{"kill t1"},
		},
		{
			Name: "kill without thread",
			Run:  func(u halt.Halt) error { return u.Kill(t.Context(), "") },
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name:  "stop shell",
			Run:   func(u halt.Halt) error { return u.StopShell(t.Context(), "t1", "sh1") },
			Calls: []string{"stop-shell t1 sh1"},
		},
		{
			Name: "stop shell without thread",
			Run:  func(u halt.Halt) error { return u.StopShell(t.Context(), "", "sh1") },
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name: "stop shell without shell",
			Run:  func(u halt.Halt) error { return u.StopShell(t.Context(), "t1", "") },
			Fail: halt.ErrShellRequired,
		},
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

func (f *fakeEngine) Stop(
	_ context.Context,
	threadID string,
) error {
	return f.record("stop %s", threadID)
}

func (f *fakeEngine) Kill(
	_ context.Context,
	threadID string,
) error {
	return f.record("kill %s", threadID)
}

func (f *fakeEngine) StopShell(
	_ context.Context,
	threadID string,
	shellID string,
) error {
	return f.record("stop-shell %s %s", threadID, shellID)
}

func newService(
	fake *fakeEngine,
) halt.Halt {
	return halt.New(fake)
}

type errCase struct {
	Name  string
	Run   func(halt.Halt) error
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
