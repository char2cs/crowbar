package loghost_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
)

func TestLogQuotaWindowRenewsEachMinute(t *testing.T) {
	tests := []struct {
		name    string
		advance time.Duration
		dropped uint64
		written int
	}{
		{name: "within the minute the excess is dropped", advance: 59 * time.Second, dropped: 1, written: 2},
		{name: "a new minute admits again", advance: time.Minute, dropped: 0, written: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			clock := &steppingClock{now: epoch()}
			log := newLog(&out, clock, &recordedStatus{})
			chunk := strings.Repeat("x", 1<<19)

			require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))
			require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))
			clock.now = clock.now.Add(tt.advance)
			require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))

			require.Equal(t, tt.dropped, log.Dropped())
			require.Equal(t, tt.written, strings.Count(out.String(), `"msg"`))
		})
	}
}

type steppingClock struct{ now time.Time }

func (c *steppingClock) Now() time.Time { return c.now }

func newEvents(
	emitted *recordedFacts,
	clock scope.ContextClock,
) *eventhost.Events {
	return eventhost.NewEvents(owner, fakeSchemas{"git.review-changed": reviewSchema}, emitted, hostAtomic{}, clock)
}

type recordedFacts struct {
	facts   []event.Fact
	txs     []any
	failure error
}

func (r *recordedFacts) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	r.facts = append(r.facts, fact)
	r.txs = append(r.txs, tx)
	return r.failure
}

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func callContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

const owner extension.ID = "git"

type fakeSchemas map[string]string

func (f fakeSchemas) Schema(
	_ extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	raw, declared := f[name]
	return json.RawMessage(raw), declared
}

const reviewSchema = `{"type":"object","required":["thread"],"properties":{"thread":{"type":"string"}},"additionalProperties":false}`

type hostAtomic struct{}

func (hostAtomic) Atomically(
	_ context.Context,
	fn func(native any) error,
) error {
	return fn("host-tx")
}
