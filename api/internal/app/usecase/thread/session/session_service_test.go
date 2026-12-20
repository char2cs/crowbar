package session_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
)

func TestSessions(t *testing.T) {
	t.Parallel()

	resume := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Sessions.Resume(t.Context(), id)
			return err
		}
	}
	switching := func(req session.SwitchRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Sessions.Switch(t.Context(), req)
			return err
		}
	}
	compact := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Sessions.Compact(t.Context(), id)
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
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

	usecase := spy.NewUsecase(&spy.Agent{Runner: "seg1"}, &spy.Files{})

	resumed, resumeErr := usecase.Sessions.Resume(t.Context(), "t1")
	switched, switchErr := usecase.Sessions.Switch(t.Context(), session.SwitchRequest{Thread: "t1"})

	require.NoError(t, resumeErr)
	require.NoError(t, switchErr)
	assert.Equal(t, "seg1", resumed)
	assert.Equal(t, "seg1", switched)
}
