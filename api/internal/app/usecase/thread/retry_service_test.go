package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestRetries(t *testing.T) {
	t.Parallel()

	retry := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Retries.Retry(t.Context(), id)
		}
	}
	runErrCases(t, []errCase{
		{name: "retry", run: retry("t1"), calls: []string{"retry t1"}},
		{name: "retry without thread", run: retry(""), fail: thread.ErrThreadRequired},
	})
}
