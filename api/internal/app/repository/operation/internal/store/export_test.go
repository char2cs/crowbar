package store

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func newOperations(
	t *testing.T,
) (
	ops Operations,
	db *gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	ops, err = New(context.Background(), db)
	require.NoError(t, err)
	return ops, db
}

func operationAt(
	id string,
	state domainoperation.State,
	at time.Time,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:        id,
		Kind:      "git.worktree-add",
		State:     state,
		Items:     []domainoperation.Item{},
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func fullOperation(
	t *testing.T,
) domainoperation.Operation {
	t.Helper()
	agentOrigin, err := event.NewOrigin(event.OriginKindAgent, "claude")
	require.NoError(t, err)
	at := time.Date(2026, 12, 7, 9, 30, 0, 0, time.UTC)
	failure := problem.Problem{Code: problem.Timeout, Message: "timed out"}
	percent := uint8(40)
	return domainoperation.Operation{
		ID:            "op-1",
		Kind:          "git.merge",
		Label:         "Merging",
		Space:         "space-1",
		Folder:        "folder-1",
		Thread:        "thread-1",
		State:         domainoperation.Lapsed,
		Items:         []domainoperation.Item{{ID: "a", Label: "A", State: domainoperation.Failed, Error: &failure}},
		Error:         &failure,
		Progress:      domainoperation.Progress{Percent: &percent, Text: "cloning"},
		Lease:         domainoperation.Lease{Until: at.Add(time.Minute), Reason: "timed out"},
		Dismissed:     true,
		Version:       7,
		Origin:        agentOrigin,
		Action:        &call.Action{ID: "git.discard", Target: "folder-1", Values: []byte(`{"x":1}`)},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
		RetryState:    []byte(`{"sha":"abc"}`),
		Attempt:       3,
		CreatedAt:     at,
		UpdatedAt:     at.Add(time.Hour),
	}
}

func factCount(
	t *testing.T,
	db *gorm.DB,
) int {
	t.Helper()
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(context.Background(), 0, 1000)
	require.NoError(t, err)
	return len(entries)
}
