package operation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const Kind = domainoperation.Kind("git.worktree-add")

const FirstID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d101"

const SecondID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d102"

const Space = "space-1"

const ThreadID = domainthread.ID("thread-1")

func LeaseEpoch() time.Time {
	return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
}

type Repository struct {
	operation.Reader
	operation.Starter
	operation.Progressor
	operation.Settler
	operation.Dismisser
	Roles *operation.Repository
}

func openRepo(
	t *testing.T,
	db *gorm.DB,
	clock TickerClock,
) *Repository {
	t.Helper()
	roles, err := operation.New(t.Context(), db, clock, noAnswers{}, func(error) {})
	require.NoError(t, err)
	return &Repository{
		Reader:     roles.Reader,
		Starter:    roles.Starter,
		Progressor: roles.Progressor,
		Settler:    roles.Settler,
		Dismisser:  roles.Dismisser,
		Roles:      roles,
	}
}

type TickerClock interface {
	fact.Clock
	After(
		d time.Duration,
	) <-chan time.Time
}

func Spec(
	id string,
	folder string,
) fact.Spec {
	return fact.Spec{
		ID:      id,
		Kind:    Kind,
		Label:   "Adding worktree",
		Subject: fact.Subject{Space: Space, Folder: folder},
		Items:   []domainoperation.Item{{ID: "a", Label: "A", State: domainoperation.Running}},
	}
}

func StartedLease(
	t *testing.T,
) (
	repo *Repository,
	started *lease.Keeper,
	db *gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	repo = openRepo(t, db, TickClock{At: LeaseEpoch()})
	spec := fact.Spec{ID: FirstID, Kind: Kind, Subject: fact.Subject{Space: Space}}
	_, err = repo.Start(context.Background(), spec)
	require.NoError(t, err)
	return repo, repo.Roles.Lease, db
}

type TickClock struct {
	At    time.Time
	Ticks chan time.Time
}

func (c TickClock) Now() time.Time {
	return c.At
}

func (c TickClock) After(
	_ time.Duration,
) <-chan time.Time {
	return c.Ticks
}

type noAnswers struct{}

func (noAnswers) Expire(
	context.Context,
) (
	int64,
	error,
) {
	return 0, nil
}
