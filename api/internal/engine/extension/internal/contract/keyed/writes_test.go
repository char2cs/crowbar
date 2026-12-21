package keyed_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type remembered struct {
	args   []byte
	result []byte
}

type memoryLedger struct {
	entries map[keyed.Key]remembered
}

func newMemoryLedger() *memoryLedger {
	return &memoryLedger{entries: map[keyed.Key]remembered{}}
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, ok := l.entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.entries[key] = remembered{args: args, result: result}
	return nil
}

type step struct {
	name     string
	args     string
	made     string
	want     string
	ran      bool
	diverges bool
	fail     error
}

type probe struct{ ran bool }

func (s step) run(
	p *probe,
) keyed.Run {
	return func(context.Context) (
		result []byte,
		err error,
	) {
		p.ran = true
		return []byte(s.made), s.fail
	}
}

func play(
	t *testing.T,
	writes *keyed.Writes,
	s step,
) {
	t.Helper()
	p := &probe{}
	got, err := writes.Create(context.Background(), s.name, []byte(s.args), s.run(p))

	require.Equal(t, s.ran || s.fail != nil, p.ran)
	switch {
	case s.fail != nil:
		require.ErrorIs(t, err, s.fail)
	case s.diverges:
		require.ErrorIs(t, err, fault.ErrInvalid)
	default:
		require.NoError(t, err)
		require.Equal(t, s.want, string(got))
	}
}

func playAll(
	t *testing.T,
	writes *keyed.Writes,
	steps []step,
) {
	t.Helper()
	for _, s := range steps {
		play(t, writes, s)
	}
}

func TestWritesCreate(t *testing.T) {
	boom := errors.New("boom")
	first := []step{
		{name: "threads.create", args: "a", made: "r0", want: "r0", ran: true},
		{name: "threads.create", args: "b", made: "r1", want: "r1", ran: true},
	}
	tests := []struct {
		name  string
		key   string
		runs  []step
		again []step
	}{
		{
			name: "two creates in one call keep both",
			key:  "k",
			runs: first,
		},
		{
			name:  "a re-run gets both results back in order",
			key:   "k",
			runs:  first,
			again: []step{{name: "threads.create", args: "a", made: "x", want: "r0"}, {name: "threads.create", args: "b", made: "x", want: "r1"}},
		},
		{
			name:  "ordinals count per import",
			key:   "k",
			runs:  []step{{name: "threads.create", args: "a", made: "r0", want: "r0", ran: true}, {name: "operations.start", args: "a", made: "o0", want: "o0", ran: true}},
			again: []step{{name: "operations.start", args: "a", made: "x", want: "o0"}},
		},
		{
			name:  "same key with other arguments diverges",
			key:   "k",
			runs:  first[:1],
			again: []step{{name: "threads.create", args: "other", made: "x", diverges: true}},
		},
		{
			name:  "a failed run stores nothing",
			key:   "k",
			runs:  []step{{name: "threads.create", args: "a", fail: boom}},
			again: []step{{name: "threads.create", args: "a", made: "r0", want: "r0", ran: true}},
		},
		{
			name:  "no call key runs unkeyed",
			runs:  first[:1],
			again: []step{{name: "threads.create", args: "a", made: "r1", want: "r1", ran: true}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newContract()
			playAll(t, c.KeyedWrites(idempotency.Key(tt.key)), tt.runs)

			playAll(t, c.KeyedWrites(idempotency.Key(tt.key)), tt.again)
		})
	}
}

func newContract() *contract.Contract {
	return contract.New(fixedClock{now: epoch()}, newMemoryLedger())
}
