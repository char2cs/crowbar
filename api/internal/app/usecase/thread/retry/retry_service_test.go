package retry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
)

func TestRetries(t *testing.T) {
	t.Parallel()

	retry := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Retries.Retry(t.Context(), id)
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "retry", Run: retry("t1"), Calls: []string{"retry t1"}},
		{Name: "retry without thread", Run: retry(""), Fail: argument.ErrThreadRequired},
	})
}
