package migrate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/thread"
)

const (
	spaceID     = "space-1"
	threadID    = "thread-1"
	turnID      = "turn-1"
	repoKey     = "repo:/work/app"
	worktreeKey = "repo:/work/app/wt:/work/wt/old"
	cutAction   = "git.branch-out-cut"
	noticeLabel = "thread.notices"
	becoming    = "Becoming a branch after this turn"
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

type hostThreads struct {
	host    *fake.Host
	pending map[string]string
}

func (t hostThreads) Get(id string) (
	threadValue thread.Thread,
	found bool,
	err error,
) {
	info, err := t.host.Threads.Get(id)
	var hostErr fault.Error
	if errors.As(err, &hostErr) && hostErr.Kind == fault.KindNotFound {
		return thread.Thread{}, false, nil
	}
	if err != nil {
		return thread.Thread{}, false, err
	}
	threadValue = thread.Thread{SpaceID: info.SpaceID, PendingMove: t.pending[id]}
	if info.LastTurn != nil {
		threadValue.LastTurn = info.LastTurn.ID
	}
	return threadValue, true, nil
}

func (t hostThreads) Move(
	thread string,
	folder string,
	prepare string,
	values string,
) error {
	if err := t.host.Threads.Move(thread, folder, &prepare, &values); err != nil {
		return err
	}
	t.pending[thread] = folder
	return nil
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

type hostNotices struct {
	host *fake.Host
}

func (n hostNotices) Set(
	thread string,
	notice report.Notice,
) error {
	stored := view.Notice{Text: notice.Text, Tone: string(notice.Tone)}
	if notice.TurnID != "" {
		stored.TurnID = &notice.TurnID
	}
	for _, param := range notice.Params {
		stored.Params = append(stored.Params, pair.Pair{Key: param.Key, Value: param.Value})
	}
	target := view.Target{Kind: view.TargetThread, ID: thread}
	return n.host.Decorations.Set(target, noticeLabel, []decoration.Decoration{{Notice: &stored}})
}

type testKeys struct{}

func (testKeys) Root(key string) (
	root string,
	found bool,
) {
	rest, found := strings.CutPrefix(key, "repo:")
	if !found {
		return "", false
	}
	root, _, _ = strings.Cut(rest, "/wt:")
	return root, true
}

func (testKeys) Worktree(
	root string,
	path string,
) string {
	return "repo:" + root + "/wt:" + path
}

type rig struct {
	t       *testing.T
	host    *fake.Host
	threads hostThreads
	service *migrate.Service
}

func newRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	turn := domainturn.TurnInfo{ID: turnID}
	host.Threads.Seed(domainthread.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn}, "")
	threads := hostThreads{host: host, pending: map[string]string{}}
	return &rig{
		t:       t,
		host:    host,
		threads: threads,
		service: migrate.New(migrate.Deps{
			Handoff:   hostHandoff{host: host},
			Store:     hostStore{host: host},
			Threads:   threads,
			Allocator: hostAllocator{host: host},
			Keys:      testKeys{},
			Notices:   hostNotices{host: host},
		}),
	}
}

func (r *rig) provide(entries ...migration.HandoffEntry) {
	r.host.Migration.Provide(entries...)
}

func (r *rig) stored(key string) (
	value string,
	found bool,
) {
	entry, found, err := r.host.Storage.Get(key)
	if err != nil {
		r.t.Fatalf("storage get: %v", err)
	}
	return string(entry.Value), found
}

func (r *rig) keys() []string {
	keys, err := r.host.Storage.List("")
	if err != nil {
		r.t.Fatalf("storage list: %v", err)
	}
	return keys
}

func entry(
	key string,
	value string,
) migration.HandoffEntry {
	return migration.HandoffEntry{Name: key, Data: []byte(value)}
}

func TestRunIsIdempotent(t *testing.T) {
	r := newRig(t)
	r.provide(
		entry("locks/"+worktreeKey, `{"lockOverride":true}`),
		entry("move/"+repoKey+"/"+threadID, `{"threadId":"`+threadID+`","branch":"feat"}`),
	)
	for range 2 {
		if err := r.service.Run(); err != nil {
			t.Fatalf("run: %v", err)
		}
	}
	rootfix.RequireEqual(t, len(r.host.Threads.Moves()), 1)
	rootfix.RequireEqual(t, len(r.host.Folders.Allocations()), 1)
	got, _ := r.stored("locks/" + worktreeKey)
	rootfix.RequireEqual(t, got, `{"lockOverride":true}`)
}

func TestRunRejectsMalformedRecords(t *testing.T) {
	cases := []struct {
		name  string
		entry migration.HandoffEntry
	}{
		{name: "lock is not JSON", entry: entry("locks/"+repoKey, `nope`)},
		{name: "marks are not a map", entry: entry("review/"+repoKey, `[1]`)},
		{name: "move is not JSON", entry: entry("move/"+repoKey+"/"+threadID, `nope`)},
		{name: "move has no thread", entry: entry("move/"+repoKey+"/x", `{"branch":"feat"}`)},
		{name: "move has no source folder", entry: entry("move/x", `{"threadId":"`+threadID+`","branch":"feat"}`)},
		{name: "move source is not a repository", entry: entry("move/folder-1/"+threadID, `{"threadId":"`+threadID+`","branch":"feat"}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireRecordError(t, tc.entry)
		})
	}
}

func requireRecordError(
	t *testing.T,
	handed migration.HandoffEntry,
) {
	t.Helper()
	r := newRig(t)
	r.provide(handed)
	var recordErr record.Error
	err := r.service.Run()
	rootfix.RequireEqual(t, errors.As(err, &recordErr), true)
	rootfix.RequireEqual(t, recordErr.Key, handed.Name)
}

func TestRunReportsHostFailuresAndLeavesTheRecords(t *testing.T) {
	cases := []struct {
		name string
		call fault.CallName
	}{
		{name: "hand-off unreadable", call: fault.CallMigrationHandoff},
		{name: "storage refuses", call: fault.CallStorageSet},
		{name: "thread unreadable", call: fault.CallThreadsGet},
		{name: "path allocation fails", call: fault.CallFoldersAllocate},
		{name: "move refused", call: fault.CallThreadsMove},
		{name: "notice refused", call: fault.CallDecorationsSet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireRetryable(t, tc.call)
		})
	}
}

func requireRetryable(
	t *testing.T,
	call fault.CallName,
) {
	t.Helper()
	r := newRig(t)
	r.provide(
		entry("locks/"+repoKey, `{"lockOverride":true}`),
		entry("move/"+repoKey+"/"+threadID, `{"threadId":"`+threadID+`","branch":"feat"}`),
	)
	failure := fault.NewError(fault.KindUnavailable, "down")
	r.host.Faults.Inject(call, failure, 1)
	rootfix.RequireEqual(t, errors.Is(r.service.Run(), failure), true)
	rootfix.RequireEqual(t, r.service.Run(), nil)
}
