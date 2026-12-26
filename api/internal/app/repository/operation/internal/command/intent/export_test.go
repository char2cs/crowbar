package intent_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	startpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const TestSpace = "space-1"

const TestFolder = "folder-1"

const TestKind = domainoperation.Kind("git.worktree-add")

const OtherID = "6f9619ff-8b86-4011-b42d-00c04fc964ff"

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

func SpecOf(
	id string,
) fact.Spec {
	return fact.Spec{
		ID:      id,
		Kind:    TestKind,
		Label:   "Adding worktree",
		Subject: fact.Subject{Space: TestSpace, Folder: TestFolder},
		Items: []domainoperation.Item{
			{ID: "a", Label: "A", State: domainoperation.Running},
			{ID: "b", Label: "B", State: domainoperation.Running},
		},
	}
}

func MustStart(
	t *testing.T,
	ops store.Operations,
	clock fact.Clock,
	spec fact.Spec,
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

func ConfirmedDelete() fact.Intent {
	return fact.Intent{
		Origin: event.UserOrigin(),
		Action: &call.Action{
			ID:     "git.remove-done",
			Target: TestFolder,
			Values: []byte(`{"force":true}`),
		},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}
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
		spec := SpecOf(id)
		spec.Subject.Folder = "folder-" + string(rune('a'+i))
		spec.Subject.Thread = "thread-1"
		if id == CreateID || id == LapsedNew {
			spec.Kind = domainoperation.ThreadCreate
		}
		MustStart(t, ops, clock, spec)
	}
	_, err := lapse.Lapse(ctx, ops, clock, LapsedID, problem.Problem{Code: problem.Timeout, Message: "Crowbar restarted"})
	require.NoError(t, err)
	_, err = finish.Fail(ctx, ops, clock, FailedID, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)
	_, err = finish.Finish(ctx, ops, clock, DoneID)
	require.NoError(t, err)
	_, err = finish.Fail(ctx, ops, clock, CreateID, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)
	return ops, clock
}

const RunningID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d210"

const LapsedID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d211"

const FailedID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d212"

const DoneID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d213"

const CreateID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d214"

const LapsedNew = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d215"
