package dropfix

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyoperation"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var (
	ErrDropRefused = errors.New("destination refused the operation")
	ErrDropUnread  = errors.New("operations unreadable")
	ErrDropOpen    = errors.New("destination unavailable")
	ErrDropLegacy  = errors.New("legacy state is locked")
)

func DropMoment() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

func DropFailure() *problem.Problem {
	return &problem.Problem{Code: problem.Internal, Message: "push rejected"}
}

func NewRecordedDrop() *RecordedDrop {
	return &RecordedDrop{Operations: map[string]operation.Operation{}}
}

func LegacyOperations() []legacyoperation.Operation {
	return []legacyoperation.Operation{
		{
			ID: "failed-push", Kind: "git.push", Label: "Push feat", ProjectID: "p1",
			Subject: legacyoperation.EntityRef{Kind: legacyoperation.EntityChat, ID: "c1"},
			State:   legacyoperation.Failed, Error: DropFailure(), Version: 3, CreatedAt: DropMoment(), UpdatedAt: DropMoment().Add(time.Minute),
			Items: []legacyoperation.Item{{
				Ref: legacyoperation.EntityRef{Kind: "workspace", ID: "w1"}, Label: "feat", State: legacyoperation.Failed, Error: DropFailure(),
			}},
		},
		{ID: "failed-future-kind", Kind: "forge.merge", Label: "Merge", ProjectID: "p2", State: legacyoperation.Failed, Error: DropFailure()},
		{ID: "dismissed", Kind: "git.fetch", ProjectID: "p1", State: legacyoperation.Failed, Dismissed: true},
		{ID: "succeeded", Kind: "git.pull", ProjectID: "p1", State: "succeeded"},
		{ID: "running", Kind: "git.merge", ProjectID: "p1", State: "running"},
	}
}

func RunDrop(
	t *testing.T,
	h home.Home,
	source drop.Source,
	destination drop.Destination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Impl{Apply: spacefix.SkipStep}
	}
	impls[step.SplitViewDB] = movefix.SplitAway(t, h)
	impls[step.Drop] = drop.Impl(source, destination)
	return fixture.RunAll(context.Background(), sess, impls)
}

func CarriedBy(
	written *RecordedDrop,
	label string,
) (
	op operation.Operation,
	found bool,
) {
	for _, candidate := range written.Operations {
		if candidate.Label == label {
			return candidate, true
		}
	}
	return operation.Operation{}, false
}
