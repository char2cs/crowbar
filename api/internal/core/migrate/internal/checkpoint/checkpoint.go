package checkpoint

import (
	"maps"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

type Checkpoints struct {
	ledger  Appender
	run     string
	step    ident.ID
	now     func() time.Time
	done    count.Marks
	notes   map[string]count.Note
	settled map[string]bool
}

func New(
	l Appender,
	run string,
	step ident.ID,
	now func() time.Time,
) *Checkpoints {
	v := view.Of(l.Records())
	return &Checkpoints{
		ledger:  l,
		run:     run,
		step:    step,
		now:     now,
		done:    v.Checkpoints(step.Number, step.Name),
		notes:   v.Notes(step.Number, step.Name),
		settled: v.Settled(step.Number, step.Name),
	}
}

func (c *Checkpoints) Marked(
	key string,
) (
	count.Counts,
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
	n count.Note,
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
	c.notes[key] = count.Note{Detail: n.Detail, Counts: maps.Clone(n.Counts)}
	return nil
}

func (c *Checkpoints) Noted(
	key string,
) (
	count.Note,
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
	n count.Counts,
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
		c.done[key] = count.Counts{}
	}
	c.done[key].Add(n)
	return nil
}

func (c *Checkpoints) Total() (
	sum count.Counts,
) {
	sum = count.Counts{}
	for _, n := range c.done {
		sum.Add(n)
	}
	return sum
}
