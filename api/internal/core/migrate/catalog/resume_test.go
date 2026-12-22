package catalog

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type planned struct {
	plan change.Plan
	err  error
}

func (p planned) Plan(
	context.Context,
	step.Env,
) (
	change.Plan,
	error,
) {
	return p.plan, p.err
}

func doneRecord(
	number int,
	name string,
) ledger.Record {
	return ledger.Record{Kind: ledger.KindStepDone, Outcome: ledger.OutcomeApplied, Step: number, Name: name, Run: "r1"}
}

func startRecord(
	pending ...int,
) ledger.Record {
	return ledger.Record{Kind: ledger.KindRunStart, Run: "r1", Pending: pending}
}

func TestCatalog_PendingSkipsAppliedStepsUnlessTheyRunAgain(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)
	started := outcome.Of([]ledger.Record{startRecord(3, 4)})
	applied := outcome.Of([]ledger.Record{startRecord(3, 4), doneRecord(3, "c")})
	cases := []struct {
		name  string
		v     outcome.View
		again Rerun
		want  []int
	}{
		{name: "nothing applied", v: started, want: []int{3, 4}},
		{name: "a new home stamped at the known layout", v: outcome.Of(nil), want: []int{}},
		{name: "an applied step is left out", v: applied, want: []int{4}},
		{name: "an applied step that runs again stays", v: applied, again: Rerun{3: true}, want: []int{3, 4}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Numbers(c.Pending(1, tc.v, tc.again)))
		})
	}
}

func TestCatalog_RecurringNamesTheAppliedStepsWithWorkToDo(t *testing.T) {
	boom := errors.New("boom")
	applied := []ledger.Record{doneRecord(3, "c")}
	cases := []struct {
		name    string
		planned planned
		records []ledger.Record
		want    Rerun
	}{
		{name: "work to do", planned: planned{plan: change.Plan{Actions: []change.Action{{}}}}, records: applied, want: Rerun{3: true}},
		{name: "nothing to do", planned: planned{}, records: applied, want: Rerun{}},
		{name: "not applied yet", planned: planned{plan: change.Plan{Actions: []change.Action{{}}}}, want: Rerun{}},
		{name: "a plan that fails is skipped", planned: planned{err: boom}, records: applied, want: Rerun{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := New(
				newStep(1, "a", step.PreOpen, 0, 1),
				step.Step{Number: 3, Name: "c", Phase: step.PreOpen, From: 1, To: 1, Recurs: true, Plan: tc.planned.Plan},
			)
			require.NoError(t, err)

			got := c.Recurring(context.Background(), step.Env{Log: slog.Default()}, 1, outcome.Of(tc.records))

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCatalog_EndOfDanglingSettlesAnInterruptedRun(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)
	cases := []struct {
		name        string
		records     []ledger.Record
		wantOutcome string
		wantFound   bool
	}{
		{name: "no run at all"},
		{name: "a run that ended", records: []ledger.Record{startRecord(4), {Kind: ledger.KindRunEnd, Run: "r1"}}},
		{name: "every step of the run was applied", records: []ledger.Record{startRecord(3, 4), doneRecord(3, "c"), doneRecord(4, "d")}, wantOutcome: ledger.OutcomeCompleted, wantFound: true},
		{name: "a step is still pending", records: []ledger.Record{startRecord(3, 4), doneRecord(3, "c")}, wantOutcome: ledger.OutcomeInterrupted, wantFound: true},
		{name: "a step the catalog no longer knows", records: []ledger.Record{startRecord(9)}, wantOutcome: ledger.OutcomeInterrupted, wantFound: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			end, found := c.EndOfDangling(1, outcome.Of(tc.records))

			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantOutcome, end.Outcome)
		})
	}
}

func TestCatalog_SettledEndsTheDanglingRun(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)
	v := outcome.Of([]ledger.Record{startRecord(3), doneRecord(3, "c")})

	_, dangling := v.DanglingRun()
	_, settledDangling := c.Settled(1, v).DanglingRun()

	assert.True(t, dangling)
	assert.False(t, settledDangling)
}
