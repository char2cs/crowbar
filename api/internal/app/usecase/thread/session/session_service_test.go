package session_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
)

func TestSessions(t *testing.T) {
	t.Parallel()

	resume := func(id string) func(session.Session) error {
		return func(usecase session.Session) error {
			_, err := usecase.Resume(t.Context(), id)
			return err
		}
	}
	switching := func(req session.SwitchRequest) func(session.Session) error {
		return func(usecase session.Session) error {
			_, err := usecase.Switch(t.Context(), req)
			return err
		}
	}
	compact := func(id string) func(session.Session) error {
		return func(usecase session.Session) error {
			return usecase.Compact(t.Context(), id)
		}
	}
	runErrCases(t, []errCase{
		{Name: "resume", Run: resume("t1"), Calls: []string{"resume t1"}},
		{Name: "resume without thread", Run: resume(""), Fail: threadargument.ErrThreadRequired},
		{
			Name:  "switch",
			Run:   switching(session.SwitchRequest{Thread: "t1", Provider: "codex", Surface: "terminal"}),
			Calls: []string{"switch t1 codex terminal"},
		},
		{
			Name:  "switch with default surface",
			Run:   switching(session.SwitchRequest{Thread: "t1", Provider: "codex"}),
			Calls: []string{"switch t1 codex "},
		},
		{Name: "switch without thread", Run: switching(session.SwitchRequest{Provider: "codex"}), Fail: threadargument.ErrThreadRequired},
		{Name: "compact", Run: compact("t1"), Calls: []string{"compact t1"}},
		{Name: "compact without thread", Run: compact(""), Fail: threadargument.ErrThreadRequired},
	})
}

func TestSessionsReturnTheRunner(t *testing.T) {
	t.Parallel()

	usecase := newService(&fakeEngine{Runner: "seg1"})

	resumed, resumeErr := usecase.Resume(t.Context(), "t1")
	switched, switchErr := usecase.Switch(t.Context(), session.SwitchRequest{Thread: "t1"})

	require.NoError(t, resumeErr)
	require.NoError(t, switchErr)
	assert.Equal(t, "seg1", resumed)
	assert.Equal(t, "seg1", switched)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err    error
	Calls  []string
	Runner string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Resume(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.Runner, f.record("resume %s", threadID)
}

func (f *fakeEngine) Switch(
	_ context.Context,
	threadID string,
	providerID string,
	surface string,
) (
	string,
	error,
) {
	return f.Runner, f.record("switch %s %s %s", threadID, providerID, surface)
}

func (f *fakeEngine) Compact(
	_ context.Context,
	threadID string,
) error {
	return f.record("compact %s", threadID)
}

func newService(
	fake *fakeEngine,
) session.Session {
	return session.New(fake)
}

type errCase struct {
	Name  string
	Run   func(session.Session) error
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
