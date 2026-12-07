package command

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	testSpace  = "space-1"
	testFolder = "folder-1"
	testKind   = domainoperation.Kind("git.worktree-add")
	otherID    = "6f9619ff-8b86-4011-b42d-00c04fc964ff"
)

type stepClock struct {
	at *time.Time
}

func (c stepClock) Now() time.Time {
	*c.at = c.at.Add(time.Second)
	return *c.at
}

func newClock() stepClock {
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	return stepClock{at: &at}
}

func newOps(
	t *testing.T,
) (
	ops store.Operations,
	db *gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	ops, err = store.New(context.Background(), db)
	require.NoError(t, err)
	return ops, db
}

func testSpec(
	id string,
) Spec {
	return Spec{
		ID:      id,
		Kind:    testKind,
		Label:   "Adding worktree",
		Subject: Subject{Space: testSpace, Folder: testFolder},
		Items: []domainoperation.Item{
			{ID: "a", Label: "A", State: domainoperation.Running},
			{ID: "b", Label: "B", State: domainoperation.Running},
		},
	}
}

func mustStart(
	t *testing.T,
	ops store.Operations,
	clock Clock,
	spec Spec,
) domainoperation.Operation {
	t.Helper()
	op, err := Start(context.Background(), ops, clock, spec)
	require.NoError(t, err)
	return op
}

func mustFind(
	t *testing.T,
	ops store.Operations,
	id string,
) domainoperation.Operation {
	t.Helper()
	found, err := ops.ByID(context.Background(), id)
	require.NoError(t, err)
	require.NotNil(t, found)
	return *found
}

func codeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

func factsOf(
	t *testing.T,
	db *gorm.DB,
) (
	facts []changedFact,
) {
	t.Helper()
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(context.Background(), 0, 1000)
	require.NoError(t, err)
	for _, entry := range entries {
		var fact changedFact
		require.NoError(t, json.Unmarshal(entry.Fact, &fact))
		facts = append(facts, fact)
	}
	return facts
}
