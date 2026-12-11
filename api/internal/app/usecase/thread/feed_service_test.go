package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestFeeds(t *testing.T) {
	t.Parallel()

	subscribe := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Feeds.Subscribe(t.Context(), id, -50, 4096)
			return err
		}
	}
	rows := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Feeds.Rows(t.Context(), id, 30, 2048)
			return err
		}
	}
	row := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Feeds.Row(t.Context(), id, 7)
			return err
		}
	}
	runErrCases(t, []errCase{
		{name: "subscribe", run: subscribe("t1"), calls: []string{"subscribe t1 -50 4096"}},
		{name: "subscribe without thread", run: subscribe(""), fail: thread.ErrThreadRequired},
		{name: "rows", run: rows("t1"), calls: []string{"rows t1 30 2048"}},
		{name: "rows without thread", run: rows(""), fail: thread.ErrThreadRequired},
		{name: "row", run: row("t1"), calls: []string{"row t1 7"}},
		{name: "row without thread", run: row(""), fail: thread.ErrThreadRequired},
	})
}
