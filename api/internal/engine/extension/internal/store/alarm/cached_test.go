package alarm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const demoID = extension.ID("demo")

var errBroken = errors.New("broken")

type counted struct {
	*memory.Backend[alarm.Record, string]
	listed int
	err    error
}

func newCounted() *counted {
	return &counted{Backend: memory.NewBackend(func(held alarm.Record) string { return held.ID })}
}

func (c *counted) FindAll(
	ctx context.Context,
) (
	[]alarm.Record,
	error,
) {
	c.listed++
	if c.err != nil {
		return nil, c.err
	}
	return c.Backend.FindAll(ctx)
}

func record(
	key string,
	receipt string,
) alarm.Record {
	return alarm.Record{ID: "demo/" + key, Owner: "demo", Key: key, Receipt: receipt}
}

func keys(
	t *testing.T,
	reader alarm.Reader,
) (
	held []string,
) {
	t.Helper()
	records, err := reader.Of(t.Context(), demoID)
	require.NoError(t, err)
	for _, one := range records {
		held = append(held, one.Key+" "+one.Receipt)
	}
	return held
}

type bookCase struct {
	name string
	act  func(t *testing.T, writer alarm.Writer)
	want []string
}

func (tt bookCase) check(t *testing.T) {
	stored := newCounted()
	writer, reader := alarm.New(stored)

	tt.act(t, writer)

	assert.Equal(t, tt.want, keys(t, reader))
	_, reopened := alarm.New(stored)
	assert.Equal(t, tt.want, keys(t, reopened))
}

func put(
	t *testing.T,
	writer alarm.Writer,
	records ...alarm.Record,
) {
	t.Helper()
	for _, one := range records {
		require.NoError(t, writer.Put(t.Context(), one))
	}
}

func setTwice(
	t *testing.T,
	writer alarm.Writer,
) {
	t.Helper()
	put(t, writer, record("a", "1"), record("a", "2"))
}

func dropped(
	t *testing.T,
	writer alarm.Writer,
) {
	t.Helper()
	put(t, writer, record("a", "1"), record("b", "2"))
	require.NoError(t, writer.Drop(t.Context(), record("a", "1")))
}

func droppedAfterASet(
	t *testing.T,
	writer alarm.Writer,
) {
	t.Helper()
	put(t, writer, record("a", "1"), record("a", "2"))
	require.NoError(t, writer.Drop(t.Context(), record("a", "1")))
}

func TestCached(t *testing.T) {
	tests := []bookCase{
		{name: "a set replaces what had the key", act: setTwice, want: []string{"a 2"}},
		{name: "a dropped one is gone", act: dropped, want: []string{"b 2"}},
		{name: "one set again meanwhile stays", act: droppedAfterASet, want: []string{"a 2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestCached_ReadsTheStoreOnce(t *testing.T) {
	stored := newCounted()
	writer, reader := alarm.New(stored)
	put(t, writer, record("a", "1"))

	for range 1000 {
		keys(t, reader)
	}

	assert.Equal(t, 1, stored.listed)
}

func TestCached_AStoreThatCannotBeReadIsAskedAgain(t *testing.T) {
	stored := newCounted()
	stored.err = errBroken
	_, reader := alarm.New(stored)
	_, err := reader.All(t.Context())
	require.ErrorIs(t, err, errBroken)
	stored.err = nil

	held, err := reader.All(t.Context())

	require.NoError(t, err)
	assert.Empty(t, held)
}
