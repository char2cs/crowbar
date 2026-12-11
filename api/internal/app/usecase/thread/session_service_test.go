package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestSessions(t *testing.T) {
	t.Parallel()

	resume := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Sessions.Resume(t.Context(), id)
			return err
		}
	}
	switching := func(req thread.SwitchRequest) func(thread.Usecase) error {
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
	runErrCases(t, []errCase{
		{name: "resume", run: resume("t1"), calls: []string{"resume t1"}},
		{name: "resume without thread", run: resume(""), fail: thread.ErrThreadRequired},
		{
			name:  "switch",
			run:   switching(thread.SwitchRequest{Thread: "t1", Provider: "codex", Surface: "terminal"}),
			calls: []string{"switch t1 codex terminal"},
		},
		{
			name:  "switch with default surface",
			run:   switching(thread.SwitchRequest{Thread: "t1", Provider: "codex"}),
			calls: []string{"switch t1 codex "},
		},
		{name: "switch without thread", run: switching(thread.SwitchRequest{Provider: "codex"}), fail: thread.ErrThreadRequired},
		{name: "compact", run: compact("t1"), calls: []string{"compact t1"}},
		{name: "compact without thread", run: compact(""), fail: thread.ErrThreadRequired},
	})
}

func TestSessionsReturnTheRunner(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(&fakeAgent{runner: "seg1"}, &fakeFiles{})

	resumed, resumeErr := usecase.Sessions.Resume(t.Context(), "t1")
	switched, switchErr := usecase.Sessions.Switch(t.Context(), thread.SwitchRequest{Thread: "t1"})

	require.NoError(t, resumeErr)
	require.NoError(t, switchErr)
	assert.Equal(t, "seg1", resumed)
	assert.Equal(t, "seg1", switched)
}
