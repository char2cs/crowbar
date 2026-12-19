package spy

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	factpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	startpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	TestSpace  = "space-1"
	TestFolder = "folder-1"
	TestKind   = domainoperation.Kind("git.worktree-add")
	OtherID    = "6f9619ff-8b86-4011-b42d-00c04fc964ff"
)

type StepClock struct {
	at *time.Time
}

func (c StepClock) Now() time.Time {
	*c.at = c.at.Add(time.Second)
	return *c.at
}

func NewClock() StepClock {
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	return StepClock{at: &at}
}

func NewOps(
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

func TestSpec(
	id string,
) factpkg.Spec {
	return factpkg.Spec{
		ID:      id,
		Kind:    TestKind,
		Label:   "Adding worktree",
		Subject: factpkg.Subject{Space: TestSpace, Folder: TestFolder},
		Items: []domainoperation.Item{
			{ID: "a", Label: "A", State: domainoperation.Running},
			{ID: "b", Label: "B", State: domainoperation.Running},
		},
	}
}

func MustStart(
	t *testing.T,
	ops store.Operations,
	clock factpkg.Clock,
	spec factpkg.Spec,
) domainoperation.Operation {
	t.Helper()
	op, err := startpkg.Start(context.Background(), ops, clock, spec)
	require.NoError(t, err)
	return op
}

func MustFind(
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

func CodeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

func FactsOf(
	t *testing.T,
	db *gorm.DB,
) (
	facts []tx.ChangedFact,
) {
	t.Helper()
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(context.Background(), 0, 1000)
	require.NoError(t, err)
	for _, entry := range entries {
		var fact tx.ChangedFact
		require.NoError(t, json.Unmarshal(entry.Fact, &fact))
		facts = append(facts, fact)
	}
	return facts
}

func ConfirmedDelete() fact.Intent {
	return fact.Intent{
		Origin: origin.User(),
		Action: &domainoperation.Action{
			ID:     "git.remove-done",
			Target: TestFolder,
			Values: []byte(`{"force":true}`),
		},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}
}

func CountNamed(
	facts []tx.ChangedFact,
	name event.Name,
) (
	count int,
) {
	for _, fact := range facts {
		if fact.Name == name {
			count++
		}
	}
	return count
}

func Seeded(
	t *testing.T,
) (
	ops store.Operations,
	clock fact.Clock,
) {
	t.Helper()
	ctx := context.Background()
	ops, _ = NewOps(t)
	clock = NewClock()
	for i, id := range []string{RunningID, LapsedID, FailedID, DoneID, CreateID, LapsedNew} {
		spec := TestSpec(id)
		spec.Subject.Folder = "folder-" + string(rune('a'+i))
		spec.Subject.Thread = "thread-1"
		if id == CreateID || id == LapsedNew {
			spec.Kind = domainoperation.ThreadCreate
		}
		MustStart(t, ops, clock, spec)
	}
	_, err := lapse.Lapse(ctx, ops, clock, LapsedID, "Crowbar restarted")
	require.NoError(t, err)
	_, err = finish.Fail(ctx, ops, clock, FailedID, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)
	_, err = finish.Finish(ctx, ops, clock, DoneID)
	require.NoError(t, err)
	_, err = finish.Fail(ctx, ops, clock, CreateID, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)
	return ops, clock
}

func StatesOf(
	op domainoperation.Operation,
) (
	states []domainoperation.State,
) {
	for _, item := range op.Items {
		states = append(states, item.State)
	}
	return states
}

func MessageOf(
	item domainoperation.Item,
) string {
	if item.Error == nil {
		return ""
	}
	return item.Error.Message
}

func WithID(
	spec fact.Spec,
	id string,
) fact.Spec {
	spec.ID = id
	return spec
}
