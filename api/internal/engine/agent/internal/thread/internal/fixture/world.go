package fixture

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/create"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture/fake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture/stub"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
)

const (
	FolderDir = "/space/wt"
	FolderKey = "f1"
	OwnerID   = "git"
)

type World struct {
	H          Harness
	Threads    *thread.Thread
	Placement  *fake.Placement
	Ledger     *fake.Ledger
	Footers    fake.Footers
	Prompts    *stub.Prompts
	Subtree    stub.Subtree
	Stopper    *stub.Stopper
	Running    *running.Running
	Operations *stub.Operations
	Runners    stub.Runners
}

func NewWorld(
	t *testing.T,
) (
	w World,
) {
	t.Helper()
	h := Open(t)
	active := running.NewRunning()
	w = World{
		H:          h,
		Placement:  &fake.Placement{Paths: map[string]string{FolderKey: FolderDir}, States: map[string]folder.State{}, Owners: map[string]string{FolderKey: OwnerID}},
		Ledger:     &fake.Ledger{States: map[string]ledger.State{}},
		Footers:    fake.Footers{},
		Prompts:    &stub.Prompts{Delivered: map[string]string{}},
		Subtree:    stub.Subtree{},
		Stopper:    &stub.Stopper{Running: active},
		Running:    active,
		Operations: &stub.Operations{},
		Runners:    stub.Runners{},
	}
	w.Threads = thread.New(thread.Deps{
		Records:     h.Records,
		Running:     active,
		Placement:   w.Placement,
		Owners:      w.Placement,
		Ledger:      w.Ledger,
		Footers:     w.Footers,
		Roots:       fake.Roots{},
		Permissions: fake.Permissions{FallbackLevel: "default", KnownLevels: []string{"default", "plan"}},
		Providers:   stub.Providers{},
		Prompts:     w.Prompts,
		Subtree:     w.Subtree,
		Stopper:     w.Stopper,
		Operations:  w.Operations,
		Runners:     w.Runners,
		Now:         CreatedAt,
	})
	return w
}

func (w World) Spec(
	id string,
) create.Spec {
	return create.Spec{ID: id, SpaceID: SpaceID, Folder: FolderKey, Prompt: "hello", ProviderID: "claude", Surface: record.SurfaceChat}
}

func (w World) Pending(
	t *testing.T,
	id string,
) (
	created record.Record,
) {
	t.Helper()
	created, err := w.Threads.Create(t.Context(), w.Spec(id))
	require.NoError(t, err)
	return created
}
