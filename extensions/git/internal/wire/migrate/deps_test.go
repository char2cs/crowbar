package migrate_test

import (
	"errors"
	"testing"

	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	hostthreadturn "github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	fakethread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/migrate"
)

const (
	spaceID     = "space-1"
	threadID    = "thread-1"
	turnID      = "turn-1"
	repoKey     = "repo:/work/app"
	worktreeKey = "repo:/work/app/wt:/work/wt/old"
)

type hostHandoff struct {
	host *fake.Host
}

func (h hostHandoff) Handoff() (
	entries []record.Entry,
	err error,
) {
	provided, err := h.host.Migration.Handoff()
	if err != nil {
		return nil, err
	}
	for _, entry := range provided {
		entries = append(entries, record.Entry{Key: entry.Name, Value: entry.Data})
	}
	return entries, nil
}

type hostStore struct {
	host *fake.Host
}

func (s hostStore) Set(
	key string,
	value []byte,
) error {
	_, err := s.host.Storage.Set(key, value, nil)
	return err
}

type hostAllocator struct {
	host *fake.Host
}

func (a hostAllocator) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return a.host.Folders.AllocatePath(space, hint)
}

type recordedNotices struct {
	byThread map[string]report.Notice
}

func (n recordedNotices) Set(
	id string,
	notice report.Notice,
) error {
	n.byThread[id] = notice
	return nil
}

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) Get(id string) (
	found state.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	var failure fault.Error
	if errors.As(err, &failure) && failure.Kind == fault.KindNotFound {
		return state.Thread{}, problem.Error{Kind: problem.KindNotFound, Message: failure.Message}
	}
	if err != nil {
		return state.Thread{}, err
	}
	found = state.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove}
	if info.LastTurn != nil {
		found.LastTurn = &hostthreadturn.Turn{ID: info.LastTurn.ID}
	}
	return found, nil
}

func (h hostThreads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	return h.host.Threads.Move(id, folder, prepare, prepareValues)
}

func runMigration(
	t *testing.T,
	entries ...migration.HandoffEntry,
) (
	host *fake.Host,
	notices map[string]report.Notice,
) {
	t.Helper()
	host = fake.NewHost(t.TempDir())
	lastTurn := turn.Info{ID: turnID}
	host.Threads.Seed(fakethread.Info{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &lastTurn}, "")
	host.Migration.Provide(entries...)
	notices = map[string]report.Notice{}
	deps := wire.NewDeps(wire.Ports{
		Handoff:   hostHandoff{host: host},
		Store:     hostStore{host: host},
		Threads:   hostThreads{host: host},
		Allocator: hostAllocator{host: host},
		Notices:   recordedNotices{byThread: notices},
	})
	if err := migrate.New(deps).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return host, notices
}

func entry(
	key string,
	value string,
) migration.HandoffEntry {
	return migration.HandoffEntry{Name: key, Data: []byte(value)}
}

func TestRunCarriesLocksToStorage(t *testing.T) {
	host, _ := runMigration(t, entry("locks/"+worktreeKey, `{"lockOverride":true}`))
	stored, found, err := host.Storage.Get("locks/" + worktreeKey)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !found || string(stored.Value) != `{"lockOverride":true}` {
		t.Fatalf("stored lock = %q found=%v", stored.Value, found)
	}
}

func TestRunReissuesPendingBranchOutAsAMove(t *testing.T) {
	host, notices := runMigration(t, entry("move/"+repoKey+"/"+threadID, `{"threadId":"`+threadID+`","branch":"feat"}`))
	moves := host.Threads.Moves()
	if len(moves) != 1 {
		t.Fatalf("moves = %+v", moves)
	}
	if moves[0].ID != threadID || *moves[0].Prepare != "git.branch-out-cut" {
		t.Fatalf("move = %+v", moves[0])
	}
	if len(host.Folders.Allocations()) != 1 {
		t.Fatalf("allocations = %+v", host.Folders.Allocations())
	}
	got := notices[threadID]
	if got.Text != "Becoming a branch after this turn" {
		t.Fatalf("notice = %+v", got)
	}
	if got.TurnID != turnID {
		t.Fatalf("notice turn = %q", got.TurnID)
	}
}

func TestRunSkipsMovesOfUnknownThreads(t *testing.T) {
	host, notices := runMigration(t, entry("move/"+repoKey+"/ghost", `{"threadId":"ghost","branch":"feat"}`))
	if len(host.Threads.Moves()) != 0 {
		t.Fatalf("moves = %+v", host.Threads.Moves())
	}
	if len(notices) != 0 {
		t.Fatalf("notices = %+v", notices)
	}
}
