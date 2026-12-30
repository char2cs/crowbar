package quiet

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type judging struct {
	deps Deps
}

func New(
	deps Deps,
) Judge {
	return judging{deps: deps}
}

func (j judging) Of(
	ctx context.Context,
	threadID string,
) (
	verdict Verdict,
	err error,
) {
	found, err := j.deps.Records.Get(ctx, threadID)
	if err != nil {
		return Verdict{}, fmt.Errorf("quiet: thread %s: record: %w", threadID, err)
	}
	st, err := j.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return Verdict{}, fmt.Errorf("quiet: thread %s: ledger: %w", threadID, err)
	}
	if asks, asking := j.asking(threadID, st); asking {
		return Verdict{State: background.StateWaiting, Asks: asks}, nil
	}
	if j.working(ctx, threadID, found, st) {
		return Verdict{State: background.StateWorking}, nil
	}
	verdict = ended(found, st)
	if verdict.End == background.EndLimit {
		verdict.ResetsAt = j.limitEnd(threadID)
	}
	return verdict, nil
}

func (j judging) asking(
	threadID string,
	st ledger.State,
) (
	string,
	bool,
) {
	if open := st.OpenAsks(); len(open) > 0 {
		return cmp.Or(open[0].ToolName, open[0].Question, open[0].Kind), true
	}
	wait := j.deps.Asked(threadID)
	return wait.Kind, wait.Waiting
}

func (j judging) working(
	ctx context.Context,
	threadID string,
	found record.Record,
	st ledger.State,
) bool {
	unstarted := record.StateOf(found) == record.StatePending && found.Prompt != ""
	onItsWay := unstarted || j.deps.Sending(threadID)
	busy := onItsWay || !AtRest(st)
	return busy || j.deps.Owed(ctx, threadID)
}

func (j judging) limitEnd(
	threadID string,
) (end time.Time) {
	report, _ := j.deps.Telemetry(threadID)
	fullest := 0.0
	for _, window := range report.RateLimits {
		known := window.ResetsAt != nil && window.UsedPercent != nil
		if known && *window.UsedPercent >= fullest {
			fullest, end = *window.UsedPercent, *window.ResetsAt
		}
	}
	return end
}
