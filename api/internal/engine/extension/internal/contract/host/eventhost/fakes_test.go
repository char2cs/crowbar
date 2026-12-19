package eventhost_test

import (
	"context"
	"encoding/json"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type fakeSchemas map[string]string

func (f fakeSchemas) Schema(
	_ domain.ExtensionID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	raw, declared := f[name]
	return json.RawMessage(raw), declared
}

func NewHostAtomic() hostAtomic {
	return hostAtomic{}
}

type hostAtomic struct{}

func (hostAtomic) Atomically(
	_ context.Context,
	fn func(native any) error,
) error {
	return fn("host-tx")
}

func NewEvents(
	emitted *recordedFacts,
	clock scope.Clock,
) eventhost.Events {
	return eventhost.New(Owner, fakeSchemas{"git.review-changed": ReviewSchema}, emitted, NewHostAtomic(), clock)
}

type recordedFacts struct {
	Facts   []event.Fact
	Txs     []any
	Failure error
}

func (r *recordedFacts) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	r.Facts = append(r.Facts, fact)
	r.Txs = append(r.Txs, tx)
	return r.Failure
}

const ReviewSchema = `{"type":"object","required":["thread"],"properties":{"thread":{"type":"string"}},"additionalProperties":false}`

type steppingClock struct{ Current time.Time }

func (c *steppingClock) Now() time.Time { return c.Current }

func CallContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

const Owner domain.ExtensionID = "git"

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}
