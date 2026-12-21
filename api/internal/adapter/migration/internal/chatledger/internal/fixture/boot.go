package fixture

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	runpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/run"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const StepNumber = 6

func Boot(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	require.NoError(t, BootLogging(t, h, slog.Default()))
}

func BootLogging(
	t *testing.T,
	h home.Home,
	log *slog.Logger,
) error {
	t.Helper()
	cat, err := migrate.NewCatalog(step.Step{Number: StepNumber, Name: "chat-ledger", Phase: step.PreOpen, Plan: plan.Plan, Recurs: true})
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, setting.Options{Version: "v-test", Log: log})
	require.NoError(t, err)
	err = sess.RunPreOpen(context.Background(), apply.Impls{StepNumber: runpkg.Impl()})
	require.NoError(t, sess.Close())
	return err
}

func Capture(match func(slog.Record) bool) (
	*slog.Logger,
	*[]slog.Record,
) {
	var got []slog.Record
	return slog.New(recorder{match: match, got: &got}), &got
}

func Held(
	t *testing.T,
	h home.Home,
	chatID string,
) (
	rows []row.Row,
) {
	t.Helper()
	require.NoError(t, runpkg.WithStore(t.Context(), h, func(s *ledgerstore.Store) (err error) {
		rows, err = s.Read(context.Background(), chatID, 0, 0)
		return err
	}))
	return rows
}

func AppendTo(
	t *testing.T,
	h home.Home,
	chatID string,
	rows ...row.Row,
) {
	t.Helper()
	require.NoError(t, runpkg.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		_, _, err := s.Append(context.Background(), chatID, rows...)
		return err
	}))
}

type recorder struct {
	match func(slog.Record) bool
	got   *[]slog.Record
}

func (r recorder) Enabled(
	context.Context,
	slog.Level,
) bool {
	return true
}

func (r recorder) Handle(
	_ context.Context,
	rec slog.Record,
) error {
	if r.match(rec) {
		*r.got = append(*r.got, rec)
	}
	return nil
}

func (r recorder) WithAttrs([]slog.Attr) slog.Handler { return r }

func (r recorder) WithGroup(string) slog.Handler { return r }
