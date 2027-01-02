package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

type shown struct {
	threads map[string]notice.Notice
	gone    string
}

func (s *shown) Find(thread string) error {
	if thread == s.gone {
		return problem.Error{Kind: problem.KindNotFound, Message: "no thread"}
	}
	return nil
}

func (s *shown) Set(
	thread string,
	value notice.Notice,
) error {
	s.threads[thread] = value
	return nil
}

func rig() (
	notices notice.Store,
	screen *shown,
	backing *domainstorage.Storage,
) {
	backing = domainstorage.NewStorage(domainfault.NewFaults())
	screen = &shown{threads: map[string]notice.Notice{}}
	return storage.NewNotices(domainstorage.Table(backing), screen.Set, screen.Find), screen, backing
}

func TestANoticeSurvivesTheScreenBeingCleared(t *testing.T) {
	notices, screen, _ := rig()
	arrived := notice.Arrived("feat", "/wt", "turn-1").In("s1")
	assertion.RequireEqual(t, notices.Set("t1", notice.Failed(notice.Wanted{Branch: "feat", Repository: "repo:/work/app"}, "no", "turn-1").In("s1")), nil)
	assertion.RequireEqual(t, notices.Set("t2", arrived), nil)
	clear(screen.threads)
	assertion.RequireEqual(t, notices.Replay("s1"), nil)
	assertion.RequireEqual(t, screen.threads["t2"], arrived)
	assertion.RequireEqual(t, screen.threads["t1"], notice.Failed(notice.Wanted{Branch: "feat", Repository: "repo:/work/app"}, "no", "turn-1").In("s1"))
	kept, found, err := notices.Get("t2")
	assertion.RequireEqual(t, err, nil)
	assertion.RequireEqual(t, found, true)
	assertion.RequireEqual(t, kept, arrived)
}

func TestReplayForgetsTheNoticeOfAThreadThatIsGone(t *testing.T) {
	notices, screen, backing := rig()
	assertion.RequireEqual(t, notices.Set("t1", notice.Cancelled("turn-1").In("s1")), nil)
	screen.gone = "t1"
	assertion.RequireEqual(t, notices.Replay("s1"), nil)
	_, found, err := backing.Get("notices/t1")
	assertion.RequireEqual(t, err, nil)
	assertion.RequireEqual(t, found, false)
}

func TestReplayDrawsOnlyTheNoticesOfTheSpace(t *testing.T) {
	notices, screen, _ := rig()
	assertion.RequireEqual(t, notices.Set("t1", notice.Cancelled("turn-1").In("s1")), nil)
	clear(screen.threads)
	assertion.RequireEqual(t, notices.Replay("s2"), nil)
	assertion.RequireEqual(t, len(screen.threads), 0)
}
