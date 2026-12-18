package argument_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
)

func TestSwitchChecksTheSurface(t *testing.T) {
	t.Parallel()

	switching := func(surface string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Sessions.Switch(t.Context(), session.SwitchRequest{Thread: "t1", Surface: surface})
			return err
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "tty", Run: switching("tty"), Fail: argument.ErrUnknownSurface},
		{Name: "chat", Run: switching("chat"), Calls: []string{"switch t1  chat"}},
		{Name: "terminal", Run: switching("terminal"), Calls: []string{"switch t1  terminal"}},
	})
}
