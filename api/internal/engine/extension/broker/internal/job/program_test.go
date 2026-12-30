package job_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

const holds = `exec 3>"$1"; echo ready >&3; read line < "$2"`

func TestProgram_SaysHowAProgramFailed(t *testing.T) {
	tests := []struct {
		name   string
		change func(*work.Program)
		code   *int
		says   string
	}{
		{"an exit code", func(p *work.Program) { p.Args = []string{"-c", "exit 4"} }, code(4), "exited with code 4"},
		{"a signal", func(p *work.Program) { p.Args = []string{"-c", "kill -KILL $$"} }, nil, "ended by signal killed"},
		{"no such program", func(p *work.Program) { p.Name = "no-such-program" }, nil, "no-such-program"},
		{"a directory outside its roots", func(p *work.Program) { p.Dir = "/" }, nil, "working directory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := ready(t)
			order := f.script("k", "true")
			tt.change(order.Program)

			got := f.run(t, order)

			assert.Equal(t, work.Failed, got.Outcome)
			assert.Equal(t, tt.code, got.Code)
			assert.Contains(t, got.Reason, tt.says)
		})
	}
}

func TestProgram_EndsAProgramThatPrintsTooMuch(t *testing.T) {
	f := ready(t)
	hold := fifo(t, "hold")

	got := f.run(t, f.script("k", `while echo more; do :; done; read line < "$1"`, hold))

	assert.Equal(t, work.Failed, got.Outcome)
	assert.Contains(t, got.Reason, "more than the 32 MiB")
	assert.Equal(t, int64(limit), got.OutputBytes)
}

func TestProgram_Cancel(t *testing.T) {
	f := ready(t)
	alive, hold := fifo(t, "alive"), fifo(t, "hold")
	ctx, cancel := context.WithCancel(t.Context())
	result := f.start(ctx, f.script("k", holds, alive, hold), make(chan string, 1))
	reader := holding(t, alive)

	cancel()
	got := <-result

	assert.Equal(t, work.Result{Outcome: work.Cancelled, Reason: "cancelled"}, got)
	gone(t, reader)
}

func TestProgram_TheTimeLimitIsItsOwnEnd(t *testing.T) {
	f := ready(t)
	alive, hold := fifo(t, "alive"), fifo(t, "hold")
	order := f.script("k", holds, alive, hold)
	order.Limit = time.Hour
	result := f.start(t.Context(), order, make(chan string, 1))
	armed := <-f.clock.armed
	reader := holding(t, alive)

	armed.fire()
	got := <-result

	assert.Equal(t, time.Hour, armed.delay)
	assert.Equal(t, work.Result{Outcome: work.TimedOut, Reason: "ran longer than its time limit of 1h0m0s"}, got)
	gone(t, reader)
}

func TestProgram_EightRunAtOnceForAnOwnerAndTheRestWait(t *testing.T) {
	f := ready(t)
	ctx, cancel := context.WithCancel(t.Context())
	started := make(chan string, 16)
	alive, hold := fifo(t, "alive"), fifo(t, "hold")
	var results []<-chan work.Result
	for range 8 {
		results = append(results, f.start(ctx, f.script("k", `read line < "$1"`, hold), started))
		<-started
	}
	waiting, giveUp := context.WithCancel(t.Context())
	ninth := f.start(waiting, f.script("ninth", holds, alive, hold), started)

	giveUp()

	assert.Equal(t, work.Cancelled, (<-ninth).Outcome)
	other := f.script("other", "true")
	other.Owner = "ext-b"
	require.Equal(t, work.Done, f.run(t, other).Outcome, "another owner has places of its own")
	cancel()
	for _, result := range results {
		assert.Equal(t, work.Cancelled, (<-result).Outcome)
	}
	assert.Empty(t, started)
}
