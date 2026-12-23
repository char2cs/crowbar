package tree_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
	asynxstore "github.com/char2cs/asynx/store"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const TestSpace = "space-1"

const EndOfLevel = 1 << 20

const NoParent = ""

type WorkingSet map[domainthread.ID]bool

func (w WorkingSet) IsWorking(
	id domainthread.ID,
) bool {
	return w[id]
}

func Fixture(
	t *testing.T,
	space string,
) domaintree.Tree {
	t.Helper()
	tree := domaintree.Empty(space)
	tree = WithFolder(t, tree, "u-a", NoParent, UserOwner)
	tree = WithFolder(t, tree, "u-b", NoParent, UserOwner)
	tree = WithFolder(t, tree, "repo", NoParent, GitOwner)
	tree = WithFolder(t, tree, "u-in", "repo", UserOwner)
	tree = WithFolder(t, tree, "u-deep", "u-a", UserOwner)
	tree = WithFolder(t, tree, "u-deep2", "u-a", UserOwner)
	tree = WithThread(t, tree, "t-a", folder.Placement{Folder: "u-a"})
	return tree
}

func Ordered(
	t *testing.T,
	tree domaintree.Tree,
) {
	t.Helper()
	parents := map[string]bool{"": true}
	for _, stored := range tree.Folders() {
		parents[stored.ID] = true
	}
	for _, placed := range tree.Placements() {
		parents[placed.Parent()] = true
	}
	for parent := range parents {
		rows := tree.Children(parent)
		for at := 1; at < len(rows); at++ {
			assert.Less(t, rows[at-1].Order, rows[at].Order, "level %q", parent)
		}
	}
}

func Numbered(
	t *testing.T,
	tree domaintree.Tree,
	parent string,
) {
	t.Helper()
	for want, row := range tree.Children(parent) {
		assert.Equal(t, want, row.Order, "level %q", parent)
	}
}

func NewAsynx(
	t *testing.T,
) asynx.Asynx[ledger.Aggregate] {
	t.Helper()
	ax, err := asynx.New[ledger.Aggregate]().
		WithEventStore(asynxstore.New()).
		WithSnapshotStore(asynxstore.NewSnapshots()).
		WithShardingOpts(asynx.ShardingOpts{Shards: Shards, QueueDepth: QueueDepth}).
		Build()
	require.NoError(t, err)
	t.Cleanup(func() { _ = ax.Shutdown(context.Background()) })
	return ax
}

func NewFolder(
	t *testing.T,
	space string,
	id string,
	parent string,
	ownerName string,
) folder.Folder {
	t.Helper()
	owner, err := folder.ParseOwner(ownerName)
	require.NoError(t, err)
	key := ""
	if ownerName != UserOwner {
		key = "key:" + id
	}
	created, err := folder.New(id, space, owner, key)
	require.NoError(t, err)
	created.Parent = parent
	created.Style.Label = id
	return created
}

func Orders(
	tree domaintree.Tree,
	parent string,
) (
	ids []string,
) {
	for _, row := range tree.Children(parent) {
		ids = append(ids, row.ID)
	}
	return ids
}

func Seed(
	t *testing.T,
	ax asynx.Asynx[ledger.Aggregate],
	tree domaintree.Tree,
) {
	t.Helper()
	_, err := Send(t, ax, Seeding{tree: tree})
	require.NoError(t, err)
}

func SeededTree(
	t *testing.T,
) asynx.Asynx[ledger.Aggregate] {
	t.Helper()
	ax := NewAsynx(t)
	Seed(t, ax, Fixture(t, TestSpace))
	return ax
}

func Send(
	t *testing.T,
	ax asynx.Asynx[ledger.Aggregate],
	cmd asynxModels.Command[ledger.Aggregate],
) (
	domaintree.Tree,
	error,
) {
	t.Helper()
	evt, err := ax.SendWait(context.Background(), cmd)
	if err != nil {
		return domaintree.Tree{}, err
	}
	tree, err := evt.Aggregate.Tree()
	require.NoError(t, err)
	return tree, nil
}

const OtherSpace = "space-2"

const UserOwner = "user"

const GitOwner = "git"

const Shards = 8

const QueueDepth = 1000

func WithThread(
	t *testing.T,
	tree domaintree.Tree,
	id string,
	at folder.Placement,
) domaintree.Tree {
	t.Helper()
	next, err := tree.InsertThread(domainthread.ID(id), at, EndOfLevel)
	require.NoError(t, err)
	return next
}

type Seeding struct {
	tree domaintree.Tree
}

func (s Seeding) AggregateID() string {
	return s.tree.Space()
}

func (s Seeding) EventName() string {
	return "folder.seeded." + s.tree.Space()
}

func (s Seeding) ShouldSnapshot() bool {
	return true
}

func (s Seeding) Validate(
	_ *ledger.Aggregate,
) error {
	return nil
}

func (s Seeding) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	base := ledger.NewAggregate(s.tree.Space())
	if current != nil {
		base = *current
	}
	return base.WithTree(s.tree)
}

func WithFolder(
	t *testing.T,
	tree domaintree.Tree,
	id string,
	parent string,
	ownerName string,
) domaintree.Tree {
	t.Helper()
	next, err := tree.InsertFolder(NewFolder(t, tree.Space(), id, parent, ownerName), EndOfLevel)
	require.NoError(t, err)
	return next
}
