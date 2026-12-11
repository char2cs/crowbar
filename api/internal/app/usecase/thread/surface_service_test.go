package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestSurface(t *testing.T) {
	t.Parallel()

	runErrCases(t, []errCase{
		{
			name: "to terminal",
			run: func(u thread.Usecase) error {
				_, err := u.Surface.SwitchToTerminal(t.Context(), "t1")
				return err
			},
			calls: []string{"surface t1 terminal"},
		},
		{
			name:  "to native",
			run:   func(u thread.Usecase) error { return u.Surface.SwitchToNative(t.Context(), "t1") },
			calls: []string{"surface t1 chat"},
		},
		{
			name: "terminal without id",
			run: func(u thread.Usecase) error {
				_, err := u.Surface.SwitchToTerminal(t.Context(), "")
				return err
			},
			fail: thread.ErrThreadRequired,
		},
		{
			name: "native without id",
			run:  func(u thread.Usecase) error { return u.Surface.SwitchToNative(t.Context(), "") },
			fail: thread.ErrThreadRequired,
		},
	})
}

func TestSwitchToTerminalAnswersTheSessionID(t *testing.T) {
	t.Parallel()

	fake := &fakeAgent{terminal: "term1"}
	usecase := newUsecase(fake, &fakeFiles{})

	session, err := usecase.Surface.SwitchToTerminal(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "term1", session)
}
