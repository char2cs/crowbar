package probe

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	operationfact "github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	operationlease "github.com/char2cs/crowbar/api/internal/app/repository/operation/lease"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type Repository struct {
	operation.Reader
	operation.Starter
	operation.Progressor
	operation.Settler
	operation.Dismisser
}

func NewRepo(
	t *testing.T,
) (
	repo *Repository,
	db *gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	repo = &Repository{}
	repo.Reader, repo.Starter, repo.Progressor, repo.Settler, repo.Dismisser, err = operation.New(
		context.Background(),
		db,
		StepClock{at: &at},
	)
	require.NoError(t, err)
	return repo, db
}

func Spec(
	id string,
	folder string,
) operationfact.Spec {
	return operationfact.Spec{
		ID:      id,
		Kind:    Kind,
		Label:   "Adding worktree",
		Subject: operationfact.Subject{Space: Space, Folder: folder},
		Items:   []domainoperation.Item{{ID: "a", Label: "A", State: domainoperation.Running}},
	}
}

func StartedLease(
	t *testing.T,
) (
	repo *Repository,
	lease operationlease.Lease,
	db *gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	clock := TickClock{At: LeaseEpoch()}
	reader, starter, progressor, settler, dismisser, err := operation.New(context.Background(), db, clock)
	require.NoError(t, err)
	lease, err = operationlease.New(context.Background(), db, clock)
	require.NoError(t, err)
	repo = &Repository{Reader: reader, Starter: starter, Progressor: progressor, Settler: settler, Dismisser: dismisser}
	spec := fact.Spec{ID: FirstID, Kind: Kind, Subject: fact.Subject{Space: Space}}
	_, err = repo.Start(context.Background(), spec)
	require.NoError(t, err)
	return repo, lease, db
}
