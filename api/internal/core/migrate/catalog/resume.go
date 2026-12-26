package catalog

import (
	"context"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

const danglingDetail = "the process stopped before the run ended"

func Numbers(
	steps []step.Step,
) (
	out []int,
) {
	out = make([]int, 0, len(steps))
	for _, s := range steps {
		out = append(out, s.Number)
	}
	return out
}

func (c *Catalog) Pending(
	layout int,
	v outcome.View,
	again Rerun,
) []step.Step {
	_, ran := v.LastRun()
	stampedNew := layout > 0 && layout == c.known && !ran
	if stampedNew {
		return nil
	}
	return c.Order(layout, func(s step.Step) bool {
		return !s.Bumps() && v.Applied(s.Number, s.Name) && !again[s.Number]
	})
}

func (c *Catalog) Recurring(
	ctx context.Context,
	env step.Env,
	layout int,
	v outcome.View,
) (
	again Rerun,
) {
	again = Rerun{}
	for _, s := range c.steps {
		skipped := !s.Recurs || s.From < layout
		if skipped || !v.Applied(s.Number, s.Name) {
			continue
		}
		env.Earlier, env.Notes = v.Checkpoints(s.Number, s.Name), v.Notes(s.Number, s.Name)
		plan, err := s.Plan(ctx, env)
		if err != nil {
			env.Log.WarnContext(ctx, "migrate: a step that runs again could not be planned; it is skipped this boot",
				"step", s.Number, "name", s.Name, "err", err)
			continue
		}
		if !plan.Empty() {
			again[s.Number] = true
		}
	}
	return again
}

func (c *Catalog) EndOfDangling(
	layout int,
	v outcome.View,
) (
	outcome.End,
	bool,
) {
	start, ok := v.DanglingRun()
	if !ok {
		return outcome.End{}, false
	}
	left := Numbers(c.Pending(layout, v, nil))
	undone := slices.ContainsFunc(start.Pending, func(n int) bool {
		s, known := c.Step(n)
		return !known || slices.Contains(left, n) || s.Recurs && !v.DoneIn(start.Run, n)
	})
	if undone {
		return outcome.End{Run: start.Run, Outcome: ledger.OutcomeInterrupted, Detail: danglingDetail}, true
	}
	return outcome.End{Run: start.Run, Outcome: ledger.OutcomeCompleted}, true
}

func (c *Catalog) Settled(
	layout int,
	v outcome.View,
) outcome.View {
	if end, ok := c.EndOfDangling(layout, v); ok {
		return v.Ended(end.Record(time.Time{}, layout, nil))
	}
	return v
}
