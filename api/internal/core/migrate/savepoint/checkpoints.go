package savepoint

import (
	"maps"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Checkpoints struct {
	ledger  Appender
	run     string
	step    step.ID
	now     func() time.Time
	done    tally.Marks
	notes   map[string]tally.Note
	settled map[string]bool
}

func New(
	l Appender,
	run string,
	stepID step.ID,
	now func() time.Time,
) *Checkpoints {
	v := outcome.Of(l.Records())
	return &Checkpoints{
		ledger:  l,
		run:     run,
		step:    stepID,
		now:     now,
		done:    v.Checkpoints(stepID.Number, stepID.Name),
		notes:   v.Notes(stepID.Number, stepID.Name),
		settled: v.Settled(stepID.Number, stepID.Name),
	}
}

func (c *Checkpoints) Marked(
	key string,
) (
	tally.Counts,
	bool,
) {
	n, ok := c.done[key]
	return maps.Clone(n), ok
}

func (c *Checkpoints) Settled(
	key string,
) bool {
	return c.settled[key]
}

func (c *Checkpoints) Note(
	key string,
	n tally.Note,
) error {
	err := c.ledger.Append(ledger.Record{
		Kind:   ledger.KindNote,
		At:     c.now(),
		Run:    c.run,
		Step:   c.step.Number,
		Name:   c.step.Name,
		Key:    key,
		Counts: n.Counts,
		Detail: n.Detail,
	})
	if err != nil {
		return err
	}
	c.notes[key] = tally.Note{Detail: n.Detail, Counts: maps.Clone(n.Counts)}
	return nil
}

func (c *Checkpoints) Noted(
	key string,
) (
	tally.Note,
	bool,
) {
	n, ok := c.notes[key]
	return n, ok
}

func (c *Checkpoints) Done(
	key string,
) bool {
	return c.done.Done(key)
}

func (c *Checkpoints) Mark(
	key string,
	n tally.Counts,
) error {
	err := c.ledger.Append(ledger.Record{
		Kind:   ledger.KindCheckpoint,
		At:     c.now(),
		Run:    c.run,
		Step:   c.step.Number,
		Name:   c.step.Name,
		Key:    key,
		Counts: n,
	})
	if err != nil {
		return err
	}
	if c.done[key] == nil {
		c.done[key] = tally.Counts{}
	}
	c.done[key].Add(n)
	return nil
}

func (c *Checkpoints) Total() (
	sum tally.Counts,
) {
	sum = tally.Counts{}
	for _, n := range c.done {
		sum.Add(n)
	}
	return sum
}
