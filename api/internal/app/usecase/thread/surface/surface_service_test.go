package surface_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/surface"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

func TestSurface(t *testing.T) {
	t.Parallel()

	runErrCases(t, []errCase{
		{
			Name: "to terminal",
			Run: func(u surface.Surface) error {
				_, err := u.SwitchToTerminal(t.Context(), "t1")
				return err
			},
			Calls: []string{"surface t1 terminal"},
		},
		{
			Name:  "to native",
			Run:   func(u surface.Surface) error { return u.SwitchToNative(t.Context(), "t1") },
			Calls: []string{"surface t1 chat"},
		},
		{
			Name: "terminal without id",
			Run: func(u surface.Surface) error {
				_, err := u.SwitchToTerminal(t.Context(), "")
				return err
			},
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name: "native without id",
			Run:  func(u surface.Surface) error { return u.SwitchToNative(t.Context(), "") },
			Fail: threadargument.ErrThreadRequired,
		},
	})
}

func TestSwitchToTerminalAnswersTheSessionID(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{Terminal: "term1"}
	usecase := newService(fake)

	session, err := usecase.SwitchToTerminal(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "term1", session)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err      error
	Calls    []string
	Terminal string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) SetSurface(
	_ context.Context,
	id string,
	mode string,
) (
	string,
	error,
) {
	return f.Terminal, f.record("surface %s %s", id, mode)
}

func newService(
	fake *fakeEngine,
) surface.Surface {
	return surface.New(fake)
}

type errCase struct {
	Name  string
	Run   func(surface.Surface) error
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
