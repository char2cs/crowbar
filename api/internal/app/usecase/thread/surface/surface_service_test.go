package surface_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
)

func TestSurface(t *testing.T) {
	t.Parallel()

	spy.RunErrCases(t, []spy.ErrCase{
		{
			Name: "to terminal",
			Run: func(u thread.Usecase) error {
				_, err := u.Surface.SwitchToTerminal(t.Context(), "t1")
				return err
			},
			Calls: []string{"surface t1 terminal"},
		},
		{
			Name:  "to native",
			Run:   func(u thread.Usecase) error { return u.Surface.SwitchToNative(t.Context(), "t1") },
			Calls: []string{"surface t1 chat"},
		},
		{
			Name: "terminal without id",
			Run: func(u thread.Usecase) error {
				_, err := u.Surface.SwitchToTerminal(t.Context(), "")
				return err
			},
			Fail: threadargument.ErrThreadRequired,
		},
		{
			Name: "native without id",
			Run:  func(u thread.Usecase) error { return u.Surface.SwitchToNative(t.Context(), "") },
			Fail: threadargument.ErrThreadRequired,
		},
	})
}

func TestSwitchToTerminalAnswersTheSessionID(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{Terminal: "term1"}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	session, err := usecase.Surface.SwitchToTerminal(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "term1", session)
}
