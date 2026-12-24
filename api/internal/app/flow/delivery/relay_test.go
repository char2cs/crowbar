package delivery_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	enginebus "github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	burstChanges  = 2000
	burstLimit    = 30 * time.Second
	ownedFolderID = "repo"
	otherFolderID = "other"
)

type emptyRoster struct{}

func (emptyRoster) Subscribing() []extension.ID {
	return nil
}

func (emptyRoster) Subscribes(
	context.Context,
	extension.ID,
	event.Name,
) (
	bool,
	error,
) {
	return false, nil
}

func TestNewRelay(t *testing.T) {
	followed := &fakeBus{}

	require.NoError(t, delivery.NewRelay(followed, emptyRoster{}, nil, nil, nil, nil, nil).Start(t.Context()))

	assert.NotNil(t, followed.handler)
}

type watchingRoster struct{}

func (watchingRoster) Subscribing() []extension.ID {
	return []extension.ID{gitOwner}
}

func (watchingRoster) Subscribes(
	_ context.Context,
	_ extension.ID,
	name event.Name,
) (
	bool,
	error,
) {
	return name == event.FsChanged, nil
}

type oneSpace struct{}

func (oneSpace) Get(
	context.Context,
	string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: spaceID}, nil
}

func (oneSpace) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: spaceID}}, nil
}

type anyFolder struct{}

func (anyFolder) Folder(
	_ context.Context,
	_ string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	return domainfolder.Folder{ID: id}, true, nil
}

func (anyFolder) FolderByPath(
	context.Context,
	string,
	string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	return domainfolder.Folder{}, false, nil
}

type noThreads struct{}

func (noThreads) Get(
	context.Context,
	thread.ID,
) (
	threadview.Info,
	error,
) {
	return threadview.Info{}, problem.ErrNotFound
}

type lookAgain struct {
	target   string
	revision int
}

type stuckExtension struct {
	calls   chan lookAgain
	release chan struct{}
}

func (stuckExtension) Event(
	context.Context,
	extension.ID,
	string,
	string,
	string,
	shape.CallContext,
) error {
	return nil
}

func (stuckExtension) Announce(
	context.Context,
	extension.ID,
	string,
	string,
	string,
) error {
	return nil
}

func (stuckExtension) Admits(
	context.Context,
	extension.ID,
	string,
) (
	admitted bool,
	err error,
) {
	return true, nil
}

func (e stuckExtension) Signal(
	ctx context.Context,
	_ extension.ID,
	_ string,
	target string,
	payload string,
	_ shape.CallContext,
) error {
	var record struct {
		Revision int `json:"revision"`
	}
	if err := json.Unmarshal([]byte(payload), &record); err != nil {
		return err
	}
	e.calls <- lookAgain{target: target, revision: record.Revision}
	if target != ownedFolderID {
		return nil
	}
	select {
	case <-e.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func nextCall(
	t *testing.T,
	calls <-chan lookAgain,
) lookAgain {
	t.Helper()
	select {
	case call := <-calls:
		return call
	case <-time.After(burstLimit):
		require.FailNow(t, "no call arrived")
		return lookAgain{}
	}
}

func changed(
	b *enginebus.Bus,
	folderID string,
	revision uint64,
) {
	b.Signal(event.Signal{Name: event.FsChanged, Target: folderID, Revision: revision})
}

func TestRelayAsksAStuckExtensionToLookAgainOnce(t *testing.T) {
	live := openBus(t)
	ext := stuckExtension{calls: make(chan lookAgain, burstChanges+1), release: make(chan struct{})}
	relayed := delivery.NewRelay(live, watchingRoster{}, ext, oneSpace{}, anyFolder{}, noThreads{}, anyPath{})
	require.NoError(t, relayed.Start(t.Context()))

	changed(live, ownedFolderID, 1)
	require.Equal(t, lookAgain{target: ownedFolderID, revision: 1}, nextCall(t, ext.calls))
	for revision := 2; revision <= burstChanges; revision++ {
		changed(live, ownedFolderID, uint64(revision))
	}
	changed(live, otherFolderID, 1)
	require.Equal(t, otherFolderID, nextCall(t, ext.calls).target)
	close(ext.release)

	calls, last := 1, 1
	for last < burstChanges {
		last = nextCall(t, ext.calls).revision
		calls++
	}
	assert.LessOrEqual(t, calls, 3)
}

type anyPath struct{}

func (anyPath) Exists(
	string,
) (
	bool,
	error,
) {
	return true, nil
}
