package feed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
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
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "subscribe", Run: subscribe("t1"), Calls: []string{"subscribe t1 -50 4096"}},
		{Name: "subscribe without thread", Run: subscribe(""), Fail: threadargument.ErrThreadRequired},
		{Name: "rows", Run: rows("t1"), Calls: []string{"rows t1 30 2048"}},
		{Name: "rows without thread", Run: rows(""), Fail: threadargument.ErrThreadRequired},
		{Name: "row", Run: row("t1"), Calls: []string{"row t1 7"}},
		{Name: "row without thread", Run: row(""), Fail: threadargument.ErrThreadRequired},
	})
}
