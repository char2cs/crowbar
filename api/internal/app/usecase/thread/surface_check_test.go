package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestSwitchChecksTheSurface(t *testing.T) {
	t.Parallel()

	switching := func(surface string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Sessions.Switch(t.Context(), thread.SwitchRequest{Thread: "t1", Surface: surface})
			return err
		}
	}
	runErrCases(t, []errCase{
		{name: "tty", run: switching("tty"), fail: thread.ErrUnknownSurface},
		{name: "chat", run: switching("chat"), calls: []string{"switch t1  chat"}},
		{name: "terminal", run: switching("terminal"), calls: []string{"switch t1  terminal"}},
	})
}
